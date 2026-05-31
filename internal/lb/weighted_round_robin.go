package lb

import "sync/atomic"

type WeightedRoundRobin struct {
	counter uint64
}

func NewWeightedRoundRobin() *WeightedRoundRobin { return &WeightedRoundRobin{} }

func (wrr *WeightedRoundRobin) Select(servers []*Server) *Server {
	healthy := filterHealthy(servers)
	if len(healthy) == 0 {
		return nil
	}

	totalWeight := 0
	for _, s := range healthy {
		totalWeight += s.Weight
	}
	if totalWeight <= 0 {
		return healthy[0]
	}

	pos := int(atomic.AddUint64(&wrr.counter, 1)-1) % totalWeight
	weightSum := 0
	for _, s := range healthy {
		weightSum += s.Weight
		if pos < weightSum {
			return s
		}
	}
	return healthy[0]
}

func (wrr *WeightedRoundRobin) Name() string { return "Weighted Round-Robin" }
