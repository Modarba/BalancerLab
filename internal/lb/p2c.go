package lb

import (
	"math/rand"
	"sync/atomic"
)

type PowerOfTwoChoices struct{}

func NewP2C() *PowerOfTwoChoices { return &PowerOfTwoChoices{} }

func (p2c *PowerOfTwoChoices) Select(servers []*Server) *Server {
	healthy := filterHealthy(servers)
	n := len(healthy)
	if n == 0 {
		return nil
	}
	if n == 1 {
		return healthy[0]
	}

	i := rand.Intn(n)
	j := rand.Intn(n - 1)
	if j >= i {
		j++
	}

	a, b := healthy[i], healthy[j]
	if atomic.LoadInt64(&a.ActiveConns) <= atomic.LoadInt64(&b.ActiveConns) {
		return a
	}
	return b
}

func (p2c *PowerOfTwoChoices) Name() string { return "P2C (Power-of-Two-Choices)" }
