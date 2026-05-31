package cache

import (
	"log"
	"sync"
	"time"
)

type entry struct {
	value     interface{}
	expiresAt time.Time
}
type Store struct {
	data    map[string]*entry
	dataMu  sync.RWMutex
	locks   map[string]*sync.Mutex
	locksMu sync.Mutex
}

func NewStore() *Store {
	return &Store{
		data:  make(map[string]*entry),
		locks: make(map[string]*sync.Mutex),
	}
}

func (s *Store) GetOrFetch(key string, ttl time.Duration, fetchFn func() (interface{}, error)) (interface{}, error) {
	s.dataMu.RLock()
	if e, ok := s.data[key]; ok && time.Now().Before(e.expiresAt) {
		val := e.value
		s.dataMu.RUnlock()
		return val, nil
	}
	s.dataMu.RUnlock()

	s.locksMu.Lock()
	if _, ok := s.locks[key]; !ok {
		s.locks[key] = &sync.Mutex{}
	}
	keyLock := s.locks[key]
	s.locksMu.Unlock()

	keyLock.Lock()
	defer keyLock.Unlock()

	s.dataMu.RLock()
	if e, ok := s.data[key]; ok && time.Now().Before(e.expiresAt) {
		val := e.value
		s.dataMu.RUnlock()
		return val, nil
	}
	s.dataMu.RUnlock()

	log.Printf("[Cache] MISS for %q, fetching from source", key)
	value, err := fetchFn()
	if err != nil {
		return nil, err
	}

	s.dataMu.Lock()
	s.data[key] = &entry{value: value, expiresAt: time.Now().Add(ttl)}
	s.dataMu.Unlock()

	log.Printf("[Cache] SET %q (TTL: %v)", key, ttl)
	return value, nil
}

func (s *Store) Invalidate(key string) {
	s.dataMu.Lock()
	delete(s.data, key)
	s.dataMu.Unlock()
}
