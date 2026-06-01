package concurrency

import (
	"context"
	"sync"
	"testing"
	"time"
)

func TestSemaphore_Basic(t *testing.T) {
	sem := NewSemaphore(2)

	if err := sem.Acquire(context.Background()); err != nil {
		t.Fatal(err)
	}
	if sem.InFlight() != 1 {
		t.Errorf("InFlight = %d, want 1", sem.InFlight())
	}

	if err := sem.Acquire(context.Background()); err != nil {
		t.Fatal(err)
	}
	if sem.InFlight() != 2 {
		t.Errorf("InFlight = %d, want 2", sem.InFlight())
	}

	sem.Release()
	if sem.InFlight() != 1 {
		t.Errorf("InFlight = %d, want 1", sem.InFlight())
	}

	sem.Release()
	if sem.InFlight() != 0 {
		t.Errorf("InFlight = %d, want 0", sem.InFlight())
	}
}

func TestSemaphore_Blocking(t *testing.T) {
	sem := NewSemaphore(1)
	sem.Acquire(context.Background())

	done := make(chan struct{})
	go func() {
		sem.Acquire(context.Background())
		close(done)
	}()

	// Should not complete immediately
	select {
	case <-done:
		t.Fatal("second acquire should block")
	case <-time.After(50 * time.Millisecond):
		// expected
	}

	sem.Release()

	select {
	case <-done:
		// expected
	case <-time.After(time.Second):
		t.Fatal("second acquire should complete after release")
	}
	sem.Release()
}

func TestSemaphore_ContextCancel(t *testing.T) {
	sem := NewSemaphore(1)
	sem.Acquire(context.Background())

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	err := sem.Acquire(ctx)
	if err == nil {
		t.Fatal("expected context error")
	}

	sem.Release()
}

func TestSemaphore_Concurrent(t *testing.T) {
	sem := NewSemaphore(4)
	var wg sync.WaitGroup
	var maxConcurrent int64
	var mu sync.Mutex

	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem.Acquire(context.Background())
			current := sem.InFlight()
			mu.Lock()
			if current > maxConcurrent {
				maxConcurrent = current
			}
			mu.Unlock()
			time.Sleep(10 * time.Millisecond)
			sem.Release()
		}()
	}
	wg.Wait()

	if maxConcurrent > 4 {
		t.Errorf("max concurrent = %d, want <= 4", maxConcurrent)
	}
}

func TestSemaphore_MaxSlots(t *testing.T) {
	sem := NewSemaphore(8)
	if sem.MaxSlots() != 8 {
		t.Errorf("MaxSlots = %d, want 8", sem.MaxSlots())
	}
}
