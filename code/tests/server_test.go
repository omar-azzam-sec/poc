package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"vigilgrid-server/internal/detection"
	"vigilgrid-server/internal/logging"
	"vigilgrid-server/internal/monitoring"
	"vigilgrid-server/internal/security"
	"vigilgrid-server/internal/sessions"
	"vigilgrid-server/internal/signaling"
	"vigilgrid-server/internal/server"
	"vigilgrid-server/internal/simulation"
)

func setupTestServer() *server.Server {
	logger := logging.NewLogger()
	sessMgr := sessions.NewSessionManager()
	sigHub := signaling.NewSignalingHub()
	monitor := monitoring.NewMonitor()
	secMgr := security.NewSecurityManager()
	detector := detection.NewDetectionEngine(monitor, secMgr)
	simulator := simulation.NewSimulator(monitor, secMgr)

	return server.NewServer(logger, sessMgr, sigHub, monitor, secMgr, detector, simulator)
}

func TestHealthEndpoint(t *testing.T) {
	srv := setupTestServer()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var resp map[string]interface{}
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if resp["status"] != "healthy" {
		t.Errorf("expected status 'healthy', got %v", resp["status"])
	}
}

func TestAllThreatSimulations(t *testing.T) {
	threats := []string{"ddos_flood", "xss_injection", "trojan_network", "rat_access", "ai_worm", "unauthorized_camera"}

	for _, threat := range threats {
		srv := setupTestServer()
		body, _ := json.Marshal(map[string]string{
			"simulation_type": threat,
			"client_id":       "test-client-malicious",
		})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/simulation/events", bytes.NewBuffer(body))
		rec := httptest.NewRecorder()

		srv.ServeHTTP(rec, req)

		if rec.Code != http.StatusCreated {
			t.Errorf("threat %s: expected status 201, got %d", threat, rec.Code)
			continue
		}

		var resp map[string]interface{}
		json.NewDecoder(rec.Body).Decode(&resp)

		detectionRes, ok := resp["detection"].(map[string]interface{})
		if !ok {
			t.Errorf("threat %s: expected detection object in response", threat)
			continue
		}

		if detectionRes["threat_detected"] != true {
			t.Errorf("threat %s: expected threat_detected to be true", threat)
		}
	}
}
