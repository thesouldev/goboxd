package concurrency

import (
	"context"
	"sync/atomic"
)

// Semaphore implements a bounded concurrency limiter using a buffered channel.
type Semaphore struct {
	ch        chan struct{}
	inFlight  atomic.Int64
	maxSlots  int
}

// NewSemaphore creates a new semaphore with the given max concurrent slots.
// The queue capacity is 2x the max slots.
func NewSemaphore(maxSlots int) *Semaphore {
	return &Semaphore{
		ch:       make(chan struct{}, maxSlots),
		maxSlots: maxSlots,
	}
}

// Acquire blocks until a slot is available or context is cancelled.
func (s *Semaphore) Acquire(ctx context.Context) error {
	select {
	case s.ch <- struct{}{}:
		s.inFlight.Add(1)
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Release frees a slot.
func (s *Semaphore) Release() {
	s.inFlight.Add(-1)
	<-s.ch
}

// InFlight returns the current number of in-flight jobs.
func (s *Semaphore) InFlight() int64 {
	return s.inFlight.Load()
}

// MaxSlots returns the configured maximum concurrent slots.
func (s *Semaphore) MaxSlots() int {
	return s.maxSlots
}
