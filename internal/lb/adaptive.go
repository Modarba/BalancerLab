package lb

import "sync/atomic"

type AdaptiveLB struct {
	p2c             *PowerOfTwoChoices
	maxErrorPct     float64
	maxResponseMs   int64
	minRequestCount int64
}

func NewAdaptiveLB() *AdaptiveLB {
	return &AdaptiveLB{
		p2c:             NewP2C(),
		maxErrorPct:     15.0,
		maxResponseMs:   2000,
		minRequestCount: 10,
	}
}
func (alb *AdaptiveLB) Select(servers []*Server) *Server {
	healthy := filterHealthy(servers)
	if len(healthy) == 0 {
		return nil
	}
	optimal := make([]*Server, 0, len(healthy))
	for _, s := range healthy {
		total := atomic.LoadInt64(&s.TotalRequests)
		if total < alb.minRequestCount {
			optimal = append(optimal, s)
			continue
		}
		metrics := s.Metrics()
		if metrics.ErrorRate > alb.maxErrorPct || metrics.ResponseTimeMs > alb.maxResponseMs {
			continue
		}
		optimal = append(optimal, s)
	}

	if len(optimal) == 0 {
		optimal = healthy
	}
	return alb.p2c.Select(optimal)
}

func (alb *AdaptiveLB) Name() string { return "Adaptive (Feedback-Controlled + P2C)" }
