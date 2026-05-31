package health

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"go-app/internal/lb"
)

func TestCheckOneMarksServerHealthyAndStoresMetrics(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/health" {
			t.Fatalf("path = %s, want /health", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(HealthData{
			Server:    "backend",
			Status:    "ok",
			CPUPct:    12.5,
			MemoryPct: 33.3,
			ErrorRate: 1.2,
		})
	}))
	defer backend.Close()

	server := lb.NewServer("backend", backend.URL, 1)
	checker := NewChecker([]*lb.Server{server}, time.Second)
	checker.checkOne(server)

	if !server.IsHealthy() {
		t.Fatal("server should be healthy")
	}
	metrics := server.Metrics()
	if metrics.CPUPct != 12.5 || metrics.MemoryPct != 33.3 || metrics.ErrorRate != 1.2 {
		t.Fatalf("metrics = %#v, want health response metrics", metrics)
	}
}

func TestCheckOneMarksCriticalServerUnhealthy(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(HealthData{
			Server:    "backend",
			Status:    "ok",
			CPUPct:    96,
			ErrorRate: 1,
		})
	}))
	defer backend.Close()

	server := lb.NewServer("backend", backend.URL, 1)
	checker := NewChecker([]*lb.Server{server}, time.Second)
	changed := false
	checker.OnChange = func(server *lb.Server, wasHealthy, isHealthy bool) {
		changed = wasHealthy && !isHealthy
	}

	checker.checkOne(server)

	if server.IsHealthy() {
		t.Fatal("server should be unhealthy when CPU is critical")
	}
	if !changed {
		t.Fatal("expected OnChange callback")
	}
}
