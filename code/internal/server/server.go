package server

import (
	"encoding/json"
	"net/http"
	"vigilgrid-server/internal/detection"
	"vigilgrid-server/internal/logging"
	"vigilgrid-server/internal/monitoring"
	"vigilgrid-server/internal/security"
	"vigilgrid-server/internal/sessions"
	"vigilgrid-server/internal/signaling"
	"vigilgrid-server/internal/simulation"
)

type Server struct {
	logger    *logging.Logger
	sessMgr   *sessions.SessionManager
	sigHub    *signaling.SignalingHub
	monitor   *monitoring.Monitor
	secMgr    *security.SecurityManager
	detector  *detection.DetectionEngine
	simulator *simulation.Simulator
	mux       *http.ServeMux
}

func NewServer(
	logger *logging.Logger,
	sessMgr *sessions.SessionManager,
	sigHub *signaling.SignalingHub,
	monitor *monitoring.Monitor,
	secMgr *security.SecurityManager,
	detector *detection.DetectionEngine,
	simulator *simulation.Simulator,
) *Server {
	s := &Server{
	logger:    logger,
	sessMgr:   sessMgr,
	sigHub:    sigHub,
	monitor:   monitor,
	secMgr:    secMgr,
	detector:  detector,
	simulator: simulator,
	mux:       http.NewServeMux(),
	}
	s.setupRoutes()
	return s
}

func (s *Server) setupRoutes() {
	s.mux.HandleFunc("/health", s.handleHealth)
	s.mux.HandleFunc("/api/v1/simulation/events", s.handleSimulationEvent)
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "healthy",
	})
}

type SimulationRequest struct {
	SimulationType string `json:"simulation_type"`
	ClientID       string `json:"client_id"`
}

func (s *Server) handleSimulationEvent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req SimulationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	simResult, _ := s.simulator.SimulateEvent(req.SimulationType, req.ClientID)
	detectionResult := s.detector.EvaluateThreat(req.SimulationType)

	response := map[string]interface{}{
		"simulation": simResult,
		"detection":  detectionResult,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}
