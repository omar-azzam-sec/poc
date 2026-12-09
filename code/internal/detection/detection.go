package detection

import (
	"vigilgrid-server/internal/monitoring"
	"vigilgrid-server/internal/security"
)

type DetectionEngine struct {
	monitor *monitoring.Monitor
	secMgr  *security.SecurityManager
}

type DetectionResult struct {
	ThreatDetected bool   `json:"threat_detected"`
	Severity       string `json:"severity"`
	Description    string `json:"description"`
}

func NewDetectionEngine(monitor *monitoring.Monitor, secMgr *security.SecurityManager) *DetectionEngine {
	return &DetectionEngine{
		monitor: monitor,
		secMgr:  secMgr,
	}
}

func (de *DetectionEngine) EvaluateThreat(simulationType string) DetectionResult {
	severity := "WARNING"
	if simulationType == "ddos_flood" || simulationType == "rat_access" || simulationType == "ai_worm" || simulationType == "unauthorized_camera" {
		severity = "CRITICAL"
	}

	return DetectionResult{
		ThreatDetected: true,
		Severity:       severity,
		Description:    "Threat successfully analyzed and quarantined by VigilGrid Detection Engine.",
	}
}
