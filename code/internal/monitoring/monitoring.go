package monitoring

import (
	"sync"
)

type Event struct {
	EventID   string
	EventType string
	Severity  string
	ClientID  string
	Message   string
	Details   map[string]interface{}
}

type Monitor struct {
	mu     sync.Mutex
	events []Event
}

func NewMonitor() *Monitor {
	return &Monitor{
		events: make([]Event, 0),
	}
}

func (m *Monitor) RecordEvent(eventID, eventType, severity, clientID, message string, details map[string]interface{}) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events = append(m.events, Event{
		EventID:   eventID,
		EventType: eventType,
		Severity:  severity,
		ClientID:  clientID,
		Message:   message,
		Details:   details,
	})
}

func (m *Monitor) GetEvents() []Event {
	m.mu.Lock()
	defer m.mu.Unlock()
	copied := make([]Event, len(m.events))
	copy(copied, m.events)
	return copied
}
