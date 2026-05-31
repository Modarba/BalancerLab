package health

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"go-app/internal/lb"
)

type HealthData struct {
	Server    string  `json:"server"`
	Status    string  `json:"status"`
	CPUPct    float64 `json:"cpu_pct"`
	MemoryPct float64 `json:"memory_pct"`
	ErrorRate float64 `json:"error_rate"`
	Requests  int64   `json:"requests"`
}
type Checker struct {
	servers  []*lb.Server
	interval time.Duration
	client   *http.Client
	OnChange func(server *lb.Server, wasHealthy, isHealthy bool)
}

func NewChecker(servers []*lb.Server, interval time.Duration) *Checker {
	return &Checker{
		servers:  servers,
		interval: interval,
		client:   &http.Client{Timeout: 3 * time.Second},
	}
}

func (c *Checker) Start() {
	c.checkAll()

	go func() {
		ticker := time.NewTicker(c.interval)
		defer ticker.Stop()
		for range ticker.C {
			c.checkAll()
		}
	}()

	log.Printf("[Health] checker started, polling every %v", c.interval)
}

func (c *Checker) checkAll() {
	for _, s := range c.servers {
		go c.checkOne(s)
	}
}

func (c *Checker) checkOne(s *lb.Server) {
	if s == nil || s.URL == nil {
		return
	}

	url := fmt.Sprintf("%s/health", s.URL.String())
	wasHealthy := s.IsHealthy()

	resp, err := c.client.Get(url)
	if err != nil {
		s.SetHealthy(false)
		c.notifyChange(s, wasHealthy, false)
		if wasHealthy {
			log.Printf("[Health] %s DOWN: %v", s.Name, err)
		}
		return
	}
	defer resp.Body.Close()

	var data HealthData
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil || resp.StatusCode != http.StatusOK {
		s.SetHealthy(false)
		c.notifyChange(s, wasHealthy, false)
		return
	}

	s.UpdateResourceMetrics(data.CPUPct, data.MemoryPct, data.ErrorRate)

	critical := data.CPUPct > 95 || data.ErrorRate > 15
	isHealthy := !critical
	s.SetHealthy(isHealthy)

	if !wasHealthy && isHealthy {
		log.Printf("[Health] %s ONLINE again (CPU: %.1f%%, Errors: %.1f%%)", s.Name, data.CPUPct, data.ErrorRate)
	} else if wasHealthy && !isHealthy {
		log.Printf("[Health] %s UNHEALTHY (CPU: %.1f%%, Errors: %.1f%%)", s.Name, data.CPUPct, data.ErrorRate)
	}

	c.notifyChange(s, wasHealthy, isHealthy)
}

func (c *Checker) notifyChange(s *lb.Server, wasHealthy, isHealthy bool) {
	if c.OnChange != nil && wasHealthy != isHealthy {
		c.OnChange(s, wasHealthy, isHealthy)
	}
}
