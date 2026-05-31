package lb

import (
	"crypto/md5"
	"encoding/binary"
	"fmt"
	"sort"
	"sync"
)
const virtualNodes = 150
type ConsistentHash struct {
	ring   map[uint32]*Server
	sorted []uint32
	mu     sync.RWMutex
}

func NewConsistentHash() *ConsistentHash {
	return &ConsistentHash{ring: make(map[uint32]*Server)}
}

func (ch *ConsistentHash) hash(key string) uint32 {
	h := md5.Sum([]byte(key))
	return binary.BigEndian.Uint32(h[:4])
}

func (ch *ConsistentHash) Rebuild(servers []*Server) {
	ch.mu.Lock()
	defer ch.mu.Unlock()

	ch.ring = make(map[uint32]*Server)
	ch.sorted = nil

	for _, s := range servers {
		if s == nil || !s.IsHealthy() {
			continue
		}
		for i := 0; i < virtualNodes; i++ {
			key := fmt.Sprintf("%s#%d", s.Name, i)
			h := ch.hash(key)
			ch.ring[h] = s
			ch.sorted = append(ch.sorted, h)
		}
	}

	sort.Slice(ch.sorted, func(i, j int) bool {
		return ch.sorted[i] < ch.sorted[j]
	})
}

func (ch *ConsistentHash) Select(userID string) *Server {
	ch.mu.RLock()
	defer ch.mu.RUnlock()

	if len(ch.sorted) == 0 {
		return nil
	}

	h := ch.hash(userID)
	idx := sort.Search(len(ch.sorted), func(i int) bool {
		return ch.sorted[i] >= h
	})
	if idx == len(ch.sorted) {
		idx = 0
	}
	return ch.ring[ch.sorted[idx]]
}

func (ch *ConsistentHash) Name() string { return "Consistent-Hashing" }
