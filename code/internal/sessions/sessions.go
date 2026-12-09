package sessions

import (
	"sync"
)

type SessionManager struct {
	mu       sync.Mutex
	sessions map[string]string
}

func NewSessionManager() *SessionManager {
	return &SessionManager{
		sessions: make(map[string]string),
	}
}

func (sm *SessionManager) CreateSession(clientID string) string {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	sm.sessions[clientID] = "active"
	return clientID
}

func (sm *SessionManager) GetSession(clientID string) (string, bool) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	status, exists := sm.sessions[clientID]
	return status, exists
}
