package lb

import "sync/atomic"

type RoundRobin struct {
	counter uint64
}

func NewRoundRobin() *RoundRobin { return &RoundRobin{} }

func (rr *RoundRobin) Select(servers []*Server) *Server {
	healthy := filterHealthy(servers)
	if len(healthy) == 0 {
		return nil
	}
	idx := atomic.AddUint64(&rr.counter, 1) - 1
	return healthy[idx%uint64(len(healthy))]
}

func (rr *RoundRobin) Name() string { return "Round-Robin" }
