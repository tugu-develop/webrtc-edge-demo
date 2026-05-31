package main

import (
	"encoding/json"
	"log"
	"net/url"
	"os"
	"os/signal"
	"syscall"

	"github.com/gorilla/websocket"
)

func signalingURL() string {
	if u := os.Getenv("SIGNALING_URL"); u != "" {
		return u
	}
	return "ws://localhost:8080/ws"
}

func main() {
	deviceID := os.Getenv("CAMERA_DEVICE") // 空文字 = テストパターン、"/dev/video0" = 実カメラ

	log.Printf("[Main] Initializing camera (device=%q)...", deviceID)
	stream, codecSelector, err := NewCameraStream(deviceID)
	if err != nil {
		log.Fatalf("[Main] Camera init error: %v", err)
	}

	videoTracks := stream.GetVideoTracks()
	if len(videoTracks) == 0 {
		log.Fatal("[Main] No video tracks available")
	}
	track := videoTracks[0]
	track.OnEnded(func(err error) {
		log.Printf("[Main] Camera track ended: %v", err)
	})

	rawURL := signalingURL()
	log.Printf("[Main] Connecting to signaling server: %s", rawURL)
	u, err := url.Parse(rawURL)
	if err != nil {
		log.Fatalf("[Main] Invalid signaling URL: %v", err)
	}
	ws, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		log.Fatalf("[Main] WebSocket dial error: %v", err)
	}
	defer ws.Close()

	// masterとして登録
	joinMsg, _ := json.Marshal(SignalingMessage{Type: MsgTypeJoin, Role: "master"})
	if err := ws.WriteMessage(websocket.TextMessage, joinMsg); err != nil {
		log.Fatalf("[Main] Join error: %v", err)
	}
	log.Println("[Main] Joined signaling server as master")
	log.Println("[Main] Waiting for Viewer's Offer...")

	var currentPeer *MasterPeer

	// Ctrl+C でクリーンシャットダウン
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		log.Println("[Main] Shutting down...")
		if currentPeer != nil {
			currentPeer.Close()
		}
		ws.Close()
		os.Exit(0)
	}()

	for {
		_, raw, err := ws.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("[Main] WebSocket error: %v", err)
			}
			break
		}

		var msg SignalingMessage
		if err := json.Unmarshal(raw, &msg); err != nil {
			log.Printf("[Main] JSON parse error: %v", err)
			continue
		}

		switch msg.Type {
		case MsgTypeOffer:
			if currentPeer != nil {
				log.Println("[Main] Closing previous peer connection")
				currentPeer.Close()
			}
			peer, err := NewMasterPeer(ws, track, codecSelector)
			if err != nil {
				log.Printf("[Main] NewMasterPeer error: %v", err)
				continue
			}
			peer.SetupCallbacks()
			if err := peer.HandleOffer(msg.Payload); err != nil {
				log.Printf("[Main] HandleOffer error: %v", err)
				peer.Close()
				continue
			}
			currentPeer = peer

		case MsgTypeCandidate:
			if currentPeer == nil {
				log.Println("[Main] Received candidate but no active peer, dropping")
				continue
			}
			if err := currentPeer.HandleCandidate(msg.Payload); err != nil {
				log.Printf("[Main] HandleCandidate error: %v", err)
			}
		}
	}
}
