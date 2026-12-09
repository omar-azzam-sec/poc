package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestDDoSLoadSimulation(t *testing.T) {
	srv := setupTestServer()
	ts := httptest.NewServer(srv)
	defer ts.Close()

	concurrency := 50
	requestsPerGoroutine := 20
	totalRequests := concurrency * requestsPerGoroutine

	var successCount int64
	var errorCount int64
	var wg sync.WaitGroup

	start := time.Now()

	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			client := &http.Client{
				Timeout: 5 * time.Second,
			}

			for j := 0; j < requestsPerGoroutine; j++ {
				body, _ := json.Marshal(map[string]string{
					"simulation_type": "ddos_flood",
					"client_id":       "ddos-attacker-node",
				})

				resp, err := client.Post(ts.URL+"/api/v1/simulation/events", "application/json", bytes.NewBuffer(body))
				if err != nil {
					atomic.AddInt64(&errorCount, 1)
					continue
				}
				resp.Body.Close()

				if resp.StatusCode == http.StatusCreated {
					atomic.AddInt64(&successCount, 1)
				} else {
					atomic.AddInt64(&errorCount, 1)
				}
			}
		}(i)
	}

	wg.Wait()
	duration := time.Since(start)

	t.Logf("--- DDoS Load Simulation Report ---")
	t.Logf("Total Requests Sent: %d", totalRequests)
	t.Logf("Successful Responses: %d", successCount)
	t.Logf("Failed/Blocked Responses: %d", errorCount)
	t.Logf("Duration: %v", duration)
	t.Logf("Throughput: %.2f req/sec", float64(totalRequests)/duration.Seconds())

	if successCount == 0 {
		t.Errorf("expected some successful simulation requests, got 0")
	}
}
