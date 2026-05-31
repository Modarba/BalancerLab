package lb

import (
	"math"
	"math/rand"
	"sync/atomic"
)

type LeastConnections struct{}

func NewLeastConnections() *LeastConnections { return &LeastConnections{} }

func (lc *LeastConnections) Select(servers []*Server) *Server {
	healthy := filterHealthy(servers)
	if len(healthy) == 0 {
		return nil
	}

	var selected *Server
	minConns := int64(math.MaxInt64)

	for _, s := range healthy {
		conns := atomic.LoadInt64(&s.ActiveConns)
		if conns < minConns {
			minConns = conns
			selected = s
		} else if conns == minConns && rand.Float64() < 0.5 {
			selected = s
		}
	}
	return selected
}

func (lc *LeastConnections) Name() string { return "Least-Connections" }
