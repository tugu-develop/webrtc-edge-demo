package main

import (
	"log"
	"sync"
)

type Hub struct {
	mu      sync.RWMutex
	master  *Client
	viewers map[*Client]bool
}

func NewHub() *Hub {
	return &Hub{viewers: make(map[*Client]bool)}
}

func (h *Hub) RegisterMaster(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.master = c
	log.Println("[Hub] Master registered:", c.conn.RemoteAddr())
}

func (h *Hub) RegisterViewer(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.viewers[c] = true
	log.Printf("[Hub] Viewer registered: %s (total: %d)", c.conn.RemoteAddr(), len(h.viewers))
}

func (h *Hub) Unregister(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if c == h.master {
		h.master = nil
		log.Println("[Hub] Master disconnected")
	} else {
		delete(h.viewers, c)
		log.Printf("[Hub] Viewer disconnected (total: %d)", len(h.viewers))
	}
}

func (h *Hub) ForwardToViewers(msg []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for viewer := range h.viewers {
		if err := viewer.Send(msg); err != nil {
			log.Printf("[Hub] Send to viewer error: %v", err)
		}
	}
}

func (h *Hub) ForwardToMaster(msg []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	if h.master == nil {
		log.Println("[Hub] No master, dropping message")
		return
	}
	if err := h.master.Send(msg); err != nil {
		log.Printf("[Hub] Send to master error: %v", err)
	}
}

func (h *Hub) IsMaster(c *Client) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return c == h.master
}
