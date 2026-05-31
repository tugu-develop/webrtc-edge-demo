package main

import (
	"encoding/json"
	"fmt"
	"log"
	"sync"

	"github.com/gorilla/websocket"
	"github.com/pion/mediadevices"
	"github.com/pion/webrtc/v3"
)

const (
	MsgTypeJoin      = "join"
	MsgTypeOffer     = "offer"
	MsgTypeAnswer    = "answer"
	MsgTypeCandidate = "candidate"
)

type SignalingMessage struct {
	Type    string          `json:"type"`
	Role    string          `json:"role,omitempty"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

type MasterPeer struct {
	pc *webrtc.PeerConnection
	ws *websocket.Conn
	mu sync.Mutex
}

func NewMasterPeer(ws *websocket.Conn, track mediadevices.Track, codecSelector *mediadevices.CodecSelector) (*MasterPeer, error) {
	// pion/mediadevicesのコーデック情報をMediaEngineに登録
	mediaEngine := &webrtc.MediaEngine{}
	codecSelector.Populate(mediaEngine)

	api := webrtc.NewAPI(webrtc.WithMediaEngine(mediaEngine))

	config := webrtc.Configuration{
		ICEServers: []webrtc.ICEServer{
			{URLs: []string{"stun:stun.l.google.com:19302"}},
			// 4G/5G（CGNAT）環境ではTURNを追加:
			// {
			//   URLs:       []string{"turn:your-turn.example.com:3478"},
			//   Username:   os.Getenv("TURN_USERNAME"),
			//   Credential: os.Getenv("TURN_PASSWORD"),
			// },
		},
	}

	pc, err := api.NewPeerConnection(config)
	if err != nil {
		return nil, fmt.Errorf("new peer connection: %w", err)
	}

	rtpSender, err := pc.AddTrack(track)
	if err != nil {
		pc.Close()
		return nil, fmt.Errorf("add track: %w", err)
	}

	// RTCPパケットを読み捨てる（pion必須処理）
	go func() {
		buf := make([]byte, 1500)
		for {
			if _, _, err := rtpSender.Read(buf); err != nil {
				return
			}
		}
	}()

	return &MasterPeer{pc: pc, ws: ws}, nil
}

func (m *MasterPeer) Close() {
	m.pc.Close()
}

func (m *MasterPeer) sendWS(msg []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.ws.WriteMessage(websocket.TextMessage, msg)
}

// SetupCallbacks はICEやP2P接続状態のコールバックを設定する
func (m *MasterPeer) SetupCallbacks() {
	// ICE Candidateが見つかり次第シグナリングサーバーに送信（Trickle ICE）
	m.pc.OnICECandidate(func(candidate *webrtc.ICECandidate) {
		if candidate == nil {
			// nil = ICE収集完了のシグナル
			log.Println("[Master] ICE gathering complete")
			return
		}

		// Candidateの種類とアドレスをログで確認
		log.Printf("[Master] ICE Candidate found: type=%-5s addr=%s:%d",
			candidate.Typ,     // host / srflx / relay
			candidate.Address, // IPアドレス
			candidate.Port,    // ポート番号
		)

		candidateJSON, _ := json.Marshal(candidate.ToJSON())
		msg, _ := json.Marshal(SignalingMessage{
			Type:    MsgTypeCandidate,
			Payload: candidateJSON,
		})
		if err := m.sendWS(msg); err != nil {
			log.Printf("[Master] Send candidate error: %v", err)
		}
	})

	// ICE接続状態の変化をログ出力
	// checking -> connected の順に遷移すれば成功
	m.pc.OnICEConnectionStateChange(func(state webrtc.ICEConnectionState) {
		log.Printf("[Master] ICE state: %s", state)
	})

	m.pc.OnConnectionStateChange(func(state webrtc.PeerConnectionState) {
		log.Printf("[Master] Connection state: %s", state)
		switch state {
		case webrtc.PeerConnectionStateConnected:
			log.Println("[Master] P2P connected! Streaming started.")
		case webrtc.PeerConnectionStateFailed:
			log.Println("[Master] Connection failed.")
		}
	})
}

// HandleOffer はViewerからのOfferを受け取りAnswerを生成・送信する
func (m *MasterPeer) HandleOffer(payload json.RawMessage) error {
	var offer webrtc.SessionDescription
	if err := json.Unmarshal(payload, &offer); err != nil {
		return err
	}

	// OfferのSDPをログで確認（ice-ufragやコーデック情報が含まれている）
	log.Printf("[Master] Offer SDP received:\n%s", offer.SDP)

	if err := m.pc.SetRemoteDescription(offer); err != nil {
		return err
	}

	answer, err := m.pc.CreateAnswer(nil)
	if err != nil {
		return err
	}
	if err = m.pc.SetLocalDescription(answer); err != nil {
		return err
	}

	// AnswerのSDPをログで確認（Masterが選択したコーデックが含まれている）
	log.Printf("[Master] Answer SDP created:\n%s", answer.SDP)

	answerJSON, _ := json.Marshal(answer)
	msg, _ := json.Marshal(SignalingMessage{
		Type:    MsgTypeAnswer,
		Payload: answerJSON,
	})
	return m.sendWS(msg)
}

func (m *MasterPeer) HandleCandidate(payload json.RawMessage) error {
	var candidate webrtc.ICECandidateInit
	if err := json.Unmarshal(payload, &candidate); err != nil {
		return err
	}
	log.Printf("[Master] ICE Candidate received from viewer: %s", candidate.Candidate)
	return m.pc.AddICECandidate(candidate)
}
