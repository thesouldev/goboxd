// Package worker provides a bounded concurrency pool. Callers that submit
// when the pool is full block until a slot is available; no requests are
// dropped due to concurrency pressure.
package worker

import (
	"context"
)

// Pool is a bounded concurrency pool backed by a semaphore channel.
type Pool struct {
	sem chan struct{}
}

// New creates a Pool that allows at most concurrency simultaneous jobs.
func New(concurrency int) *Pool {
	if concurrency <= 0 {
		concurrency = 1
	}
	return &Pool{sem: make(chan struct{}, concurrency)}
}

// Submit acquires a slot from the pool (blocking if the pool is full),
// runs fn in a new goroutine, and releases the slot when fn returns.
// If ctx is cancelled before a slot is available, Submit returns ctx.Err()
// immediately without running fn.
func (p *Pool) Submit(ctx context.Context, fn func()) error {
	select {
	case p.sem <- struct{}{}: // acquired a slot
	case <-ctx.Done():
		return ctx.Err()
	}
	go func() {
		defer func() { <-p.sem }()
		fn()
	}()
	return nil
}

// Cap returns the maximum concurrency of the pool.
func (p *Pool) Cap() int { return cap(p.sem) }

// InFlight returns the number of currently running jobs.
func (p *Pool) InFlight() int { return len(p.sem) }
