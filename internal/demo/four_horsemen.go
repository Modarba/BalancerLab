package demo

import (
	"fmt"
	"log"
	"math/rand"
	"sync"
	"time"
)

func SimulateLatency() {
	fmt.Println("\n" + repeat("=", 60))
	fmt.Println("First Horseman: LATENCY")
	fmt.Println(repeat("=", 60))

	fmt.Println("\nBAD: sequential blocking requests")
	start := time.Now()
	for i := 1; i <= 3; i++ {
		delay := time.Duration(500+rand.Intn(500)) * time.Millisecond
		log.Printf("  Calling service %d, delay %v", i, delay)
		time.Sleep(delay)
		log.Printf("  Service %d responded", i)
	}
	fmt.Printf("  Total blocking time: %v\n", time.Since(start))

	fmt.Println("\nGOOD: concurrent non-blocking requests")
	start = time.Now()
	var wg sync.WaitGroup
	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			delay := time.Duration(500+rand.Intn(500)) * time.Millisecond
			log.Printf("  Service %d launched, will take %v", id, delay)
			time.Sleep(delay)
			log.Printf("  Service %d done", id)
		}(i)
	}
	wg.Wait()
	fmt.Printf("  Total async time: %v\n", time.Since(start))
}

type RemoteError struct{ msg string }

func (e *RemoteError) Error() string { return e.msg }

type ConnectError struct{ msg string }

func (e *ConnectError) Error() string { return e.msg }

func callRemoteService(serviceURL string) error {
	r := rand.Float64()
	if r < 0.3 {
		return &ConnectError{msg: "connection refused - server is DOWN"}
	}
	if r < 0.5 {
		return &RemoteError{msg: "request dropped mid-flight - state UNKNOWN"}
	}
	time.Sleep(100 * time.Millisecond)
	return nil
}

func SimulatePartialFailure() {
	fmt.Println("\n" + repeat("=", 60))
	fmt.Println("Second Horseman: PARTIAL FAILURE")
	fmt.Println(repeat("=", 60))

	for i := 1; i <= 8; i++ {
		err := callRemoteService("http://payment-service:8080")
		if err == nil {
			log.Printf("  [%d] Payment processed successfully", i)
			continue
		}

		switch e := err.(type) {
		case *ConnectError:
			log.Printf("  [%d] ConnectError: %s", i, e)
			log.Printf("        Action: switch to offline cache; retry is safe")
		case *RemoteError:
			log.Printf("  [%d] RemoteError: %s", i, e)
			log.Printf("        Action: do not retry blindly; use idempotency key")
		}
	}
}

type TicketSystem struct {
	available int
	mu        sync.Mutex
}

func NewTicketSystem(count int) *TicketSystem {
	return &TicketSystem{available: count}
}

func (ts *TicketSystem) BookUnsafe(userID string) bool {
	if ts.available > 0 {
		time.Sleep(5 * time.Millisecond)
		ts.available--
		return true
	}
	return false
}

func (ts *TicketSystem) BookSafe(userID string) bool {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	if ts.available > 0 {
		time.Sleep(5 * time.Millisecond)
		ts.available--
		return true
	}
	return false
}

func SimulateConcurrency() {
	fmt.Println("\n" + repeat("=", 60))
	fmt.Println("Third Horseman: CONCURRENCY")
	fmt.Println(repeat("=", 60))

	fmt.Println("\nBAD: booking without synchronization")
	ts := NewTicketSystem(1)
	var wg sync.WaitGroup
	booked := 0
	var bookedMu sync.Mutex

	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			if ts.BookUnsafe(fmt.Sprintf("user-%d", id)) {
				bookedMu.Lock()
				booked++
				log.Printf("  User-%d booked, remaining: %d", id, ts.available)
				bookedMu.Unlock()
			}
		}(i)
	}
	wg.Wait()
	fmt.Printf("  Booked: %d (expected 1)\n", booked)

	fmt.Println("\nGOOD: booking with mutex")
	ts2 := NewTicketSystem(1)
	booked2 := 0

	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			if ts2.BookSafe(fmt.Sprintf("user-%d", id)) {
				bookedMu.Lock()
				booked2++
				log.Printf("  User-%d booked, remaining: %d", id, ts2.available)
				bookedMu.Unlock()
			} else {
				log.Printf("  User-%d: no tickets", id)
			}
		}(i)
	}
	wg.Wait()
	fmt.Printf("  Booked: %d\n", booked2)
}

func repeat(s string, n int) string {
	result := ""
	for i := 0; i < n; i++ {
		result += s
	}
	return result
}
