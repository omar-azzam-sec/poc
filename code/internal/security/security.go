package security

import (
	"sync"
)

type CameraAccessRecord struct {
	RequestID string
	ClientID  string
	Allowed   bool
	Reason    string
	Blocked   bool
}

type SecurityManager struct {
	mu            sync.Mutex
	cameraRecords []CameraAccessRecord
}

func NewSecurityManager() *SecurityManager {
	return &SecurityManager{
		cameraRecords: make([]CameraAccessRecord, 0),
	}
}

func (sm *SecurityManager) RecordCameraAccess(requestID, clientID string, allowed bool, reason string, blocked bool) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	sm.cameraRecords = append(sm.cameraRecords, CameraAccessRecord{
		RequestID: requestID,
		ClientID:  clientID,
		Allowed:   allowed,
		Reason:    reason,
		Blocked:   blocked,
	})
}
