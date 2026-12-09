package signaling

import (
	"sync"
)

type SignalingHub struct {
	mu      sync.Mutex
	clients map[string]bool
}

func NewSignalingHub() *SignalingHub {
	return &SignalingHub{
		clients: make(map[string]bool),
	}
}

func (h *SignalingHub) Register(clientID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.clients[clientID] = true
}

func (h *SignalingHub) Unregister(clientID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.clients, clientID)
}
