package lb

import (
	"net/url"
	"sync"
	"sync/atomic"
	"time"
)

type Server struct {
	URL            *url.URL
	Name           string
	Weight         int
	ActiveConns    int64
	TotalRequests  int64
	FailedRequests int64
	ResponseTimeMs int64
	CPUPct         float64
	MemoryPct      float64
	ErrorRate      float64

	healthy bool
	mu      sync.RWMutex
}

type Metrics struct {
	ResponseTimeMs int64
	CPUPct         float64
	MemoryPct      float64
	ErrorRate      float64
}

func NewServer(name, rawURL string, weight int) *Server {
	u, err := url.Parse(rawURL)
	if err != nil {
		u = &url.URL{}
	}
	if weight < 0 {
		weight = 0
	}
	return &Server{URL: u, Name: name, Weight: weight, healthy: true}
}

func (s *Server) IncrementConns() {
	atomic.AddInt64(&s.ActiveConns, 1)
	atomic.AddInt64(&s.TotalRequests, 1)
}

func (s *Server) DecrementConns() {
	for {
		current := atomic.LoadInt64(&s.ActiveConns)
		if current <= 0 {
			return
		}
		if atomic.CompareAndSwapInt64(&s.ActiveConns, current, current-1) {
			return
		}
	}
}

func (s *Server) RecordResponse(duration time.Duration, failed bool) {
	ms := duration.Milliseconds()

	s.mu.Lock()
	if s.ResponseTimeMs == 0 {
		s.ResponseTimeMs = ms
	} else {
		s.ResponseTimeMs = (s.ResponseTimeMs*7 + ms*3) / 10
	}
	s.mu.Unlock()

	if failed {
		atomic.AddInt64(&s.FailedRequests, 1)
	}
	s.recalculateErrorRate()
}

func (s *Server) UpdateResourceMetrics(cpuPct, memoryPct, errorRate float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.CPUPct = cpuPct
	s.MemoryPct = memoryPct
	s.ErrorRate = errorRate
}

func (s *Server) Metrics() Metrics {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return Metrics{
		ResponseTimeMs: s.ResponseTimeMs,
		CPUPct:         s.CPUPct,
		MemoryPct:      s.MemoryPct,
		ErrorRate:      s.ErrorRate,
	}
}

func (s *Server) IsHealthy() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.healthy
}

func (s *Server) SetHealthy(h bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.healthy = h
}

func (s *Server) recalculateErrorRate() {
	total := atomic.LoadInt64(&s.TotalRequests)
	fails := atomic.LoadInt64(&s.FailedRequests)
	if total == 0 {
		return
	}

	s.mu.Lock()
	s.ErrorRate = float64(fails) / float64(total) * 100
	s.mu.Unlock()
}

// filterHealthy يرجع فقط السيرفرات السليمة.
func filterHealthy(servers []*Server) []*Server {
	out := make([]*Server, 0, len(servers))
	for _, s := range servers {
		if s != nil && s.IsHealthy() {
			out = append(out, s)
		}
	}
	return out
}
