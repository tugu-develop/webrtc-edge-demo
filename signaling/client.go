package main

import (
	"encoding/json"
	"log"
	"sync"

	"github.com/gorilla/websocket"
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

type Client struct {
	hub  *Hub
	conn *websocket.Conn
	mu   sync.Mutex
}

func NewClient(hub *Hub, conn *websocket.Conn) *Client {
	return &Client{hub: hub, conn: conn}
}

func (c *Client) Send(msg []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.conn.WriteMessage(websocket.TextMessage, msg)
}

func (c *Client) ReadLoop() {
	defer func() {
		c.hub.Unregister(c)
		c.conn.Close()
	}()

	for {
		_, raw, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err,
				websocket.CloseGoingAway,
				websocket.CloseAbnormalClosure,
			) {
				log.Printf("[Client] Read error: %v", err)
			}
			return
		}

		var msg SignalingMessage
		if err := json.Unmarshal(raw, &msg); err != nil {
			log.Printf("[Client] JSON parse error: %v", err)
			continue
		}

		log.Printf("[Client] Received type=%s from %s", msg.Type, c.conn.RemoteAddr())
		c.handleMessage(msg, raw)
	}
}

func (c *Client) handleMessage(msg SignalingMessage, raw []byte) {
	switch msg.Type {
	case MsgTypeJoin:
		if msg.Role == "master" {
			c.hub.RegisterMaster(c)
		} else {
			c.hub.RegisterViewer(c)
		}
	case MsgTypeOffer:
		// ViewerからのOfferをMasterへ転送
		log.Println("[Client] Forwarding Offer -> Master")
		c.hub.ForwardToMaster(raw)
	case MsgTypeAnswer:
		// MasterからのAnswerをViewerへ転送
		log.Println("[Client] Forwarding Answer -> Viewers")
		c.hub.ForwardToViewers(raw)
	case MsgTypeCandidate:
		if c.hub.IsMaster(c) {
			log.Println("[Client] Forwarding ICE Candidate: Master -> Viewers")
			c.hub.ForwardToViewers(raw)
		} else {
			log.Println("[Client] Forwarding ICE Candidate: Viewer -> Master")
			c.hub.ForwardToMaster(raw)
		}
	}
}
