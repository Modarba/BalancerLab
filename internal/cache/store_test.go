package cache

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestGetOrFetchPreventsStampede(t *testing.T) {
	store := NewStore()
	var fetches int64
	var wg sync.WaitGroup
	errs := make(chan error, 20)

	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			value, err := store.GetOrFetch("user:42", time.Minute, func() (interface{}, error) {
				atomic.AddInt64(&fetches, 1)
				time.Sleep(10 * time.Millisecond)
				return "profile", nil
			})
			if err != nil {
				errs <- err
				return
			}
			if value != "profile" {
				t.Errorf("value = %v, want profile", value)
			}
		}()
	}

	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	if got := atomic.LoadInt64(&fetches); got != 1 {
		t.Fatalf("fetches = %d, want 1", got)
	}
}

func TestInvalidateForcesRefetch(t *testing.T) {
	store := NewStore()
	var fetches int64
	fetch := func() (interface{}, error) {
		return atomic.AddInt64(&fetches, 1), nil
	}

	first, err := store.GetOrFetch("k", time.Minute, fetch)
	if err != nil {
		t.Fatal(err)
	}
	store.Invalidate("k")
	second, err := store.GetOrFetch("k", time.Minute, fetch)
	if err != nil {
		t.Fatal(err)
	}

	if first == second {
		t.Fatalf("invalidate did not force a refetch: first=%v second=%v", first, second)
	}
}
