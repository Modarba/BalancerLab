package lb

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestRoundRobinSkipsUnhealthyServers(t *testing.T) {
	servers := []*Server{
		NewServer("s1", "http://s1", 1),
		NewServer("s2", "http://s2", 1),
		NewServer("s3", "http://s3", 1),
	}
	servers[1].SetHealthy(false)

	rr := NewRoundRobin()
	got := []string{
		rr.Select(servers).Name,
		rr.Select(servers).Name,
		rr.Select(servers).Name,
	}
	want := []string{"s1", "s3", "s1"}

	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("round robin[%d] = %s, want %s", i, got[i], want[i])
		}
	}
}

func TestWeightedRoundRobinHonorsWeights(t *testing.T) {
	servers := []*Server{
		NewServer("heavy", "http://heavy", 2),
		NewServer("light", "http://light", 1),
	}

	wrr := NewWeightedRoundRobin()
	got := []string{
		wrr.Select(servers).Name,
		wrr.Select(servers).Name,
		wrr.Select(servers).Name,
	}
	want := []string{"heavy", "heavy", "light"}

	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("weighted round robin[%d] = %s, want %s", i, got[i], want[i])
		}
	}
}

func TestLeastConnectionsSelectsMinimum(t *testing.T) {
	busy := NewServer("busy", "http://busy", 1)
	lessBusy := NewServer("less-busy", "http://less-busy", 1)
	idle := NewServer("idle", "http://idle", 1)
	busy.IncrementConns()
	busy.IncrementConns()
	lessBusy.IncrementConns()

	got := NewLeastConnections().Select([]*Server{busy, lessBusy, idle})
	if got != idle {
		t.Fatalf("least connections selected %s, want idle", got.Name)
	}
}

func TestP2CReturnsOnlyHealthyServer(t *testing.T) {
	healthy := NewServer("healthy", "http://healthy", 1)
	down := NewServer("down", "http://down", 1)
	down.SetHealthy(false)

	got := NewP2C().Select([]*Server{down, healthy})
	if got != healthy {
		t.Fatalf("p2c selected %v, want healthy", got)
	}
}

func TestConsistentHashIsStableAndSkipsUnhealthy(t *testing.T) {
	s1 := NewServer("s1", "http://s1", 1)
	s2 := NewServer("s2", "http://s2", 1)

	ch := NewConsistentHash()
	ch.Rebuild([]*Server{s1, s2})
	first := ch.Select("user-42")
	second := ch.Select("user-42")
	if first == nil || first != second {
		t.Fatalf("consistent hash should return a stable server, got %v then %v", first, second)
	}

	s2.SetHealthy(false)
	ch.Rebuild([]*Server{s1, s2})
	got := ch.Select("user-42")
	if got != s1 {
		t.Fatalf("consistent hash selected %v after rebuild, want s1", got)
	}
}

func TestJIQSkipsUnhealthyServers(t *testing.T) {
	down := NewServer("down", "http://down", 1)
	healthy := NewServer("healthy", "http://healthy", 1)
	down.SetHealthy(false)

	jiq := NewJIQ(2)
	jiq.RegisterIdle(down)
	jiq.RegisterIdle(healthy)

	got := jiq.Select()
	if got != healthy {
		t.Fatalf("jiq selected %v, want healthy", got)
	}
}

func TestAdaptiveAvoidsPoorMetricsAfterEnoughRequests(t *testing.T) {
	good := NewServer("good", "http://good", 1)
	bad := NewServer("bad", "http://bad", 1)

	for i := 0; i < 10; i++ {
		good.IncrementConns()
		good.DecrementConns()
		good.RecordResponse(50*time.Millisecond, false)

		bad.IncrementConns()
		bad.DecrementConns()
		bad.RecordResponse(3*time.Second, true)
	}

	got := NewAdaptiveLB().Select([]*Server{bad, good})
	if got != good {
		t.Fatalf("adaptive selected %v, want good", got)
	}
}

func TestServerCountersAndMetrics(t *testing.T) {
	s := NewServer("s", "http://s", 1)
	s.DecrementConns()
	if got := atomic.LoadInt64(&s.ActiveConns); got != 0 {
		t.Fatalf("active connections = %d, want 0", got)
	}

	s.IncrementConns()
	s.RecordResponse(100*time.Millisecond, true)
	s.DecrementConns()

	if got := atomic.LoadInt64(&s.ActiveConns); got != 0 {
		t.Fatalf("active connections after decrement = %d, want 0", got)
	}
	if got := atomic.LoadInt64(&s.TotalRequests); got != 1 {
		t.Fatalf("total requests = %d, want 1", got)
	}
	if got := atomic.LoadInt64(&s.FailedRequests); got != 1 {
		t.Fatalf("failed requests = %d, want 1", got)
	}
	if got := s.Metrics().ErrorRate; got != 100 {
		t.Fatalf("error rate = %.1f, want 100.0", got)
	}
}
