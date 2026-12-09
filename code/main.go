package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"vigilgrid-server/internal/detection"
	"vigilgrid-server/internal/logging"
	"vigilgrid-server/internal/monitoring"
	"vigilgrid-server/internal/security"
	"vigilgrid-server/internal/sessions"
	"vigilgrid-server/internal/signaling"
	"vigilgrid-server/internal/server"
	"vigilgrid-server/internal/simulation"
)

func main() {
	logger := logging.NewLogger()
	logger.Info("Starting VigilGrid Server...")

	sessMgr := sessions.NewSessionManager()
	sigHub := signaling.NewSignalingHub()
	monitor := monitoring.NewMonitor()
	secMgr := security.NewSecurityManager()
	detector := detection.NewDetectionEngine(monitor, secMgr)
	simulator := simulation.NewSimulator(monitor, secMgr)

	srv := server.NewServer(logger, sessMgr, sigHub, monitor, secMgr, detector, simulator)

	httpServer := &http.Server{
		Addr:    ":8080",
		Handler: srv,
	}

	go func() {
		logger.Info("VigilGrid Server listening on :8080")
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("HTTP server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down VigilGrid Server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		logger.Error("Server forced to shutdown: %v", err)
	}

	logger.Info("VigilGrid Server stopped gracefully.")
}
