// Package scheduler allocates CPU slots and memory to runs and rejects requests
// when the estimated queue time is too long.
package scheduler

import (
	"context"
	"fmt"
	"math"
	"slices"
	"sync"
	"time"
)

// initialRuntime is the initial value of the average run time.
const initialRuntime = 200 * time.Millisecond

// BusyError reports that the queue time exceeds the maximum.
type BusyError struct {
	RetryAfter time.Duration
}

func (e *BusyError) Error() string {
	return fmt.Sprintf("queue time exceeds the maximum, retry after %s", e.RetryAfter)
}

// Scheduler allocates CPU slots and memory in FIFO order.
type Scheduler struct {
	maxWait time.Duration

	mu       sync.Mutex
	slots    int
	memory   int64
	capacity int
	queue    []*waiter
	// pending counts accepted runs that have not started.
	pending        int
	running        int
	averageRuntime time.Duration
	rejected       int
}

type waiter struct {
	memory int64
	ready  chan struct{}
}

// Stats describes current utilisation.
type Stats struct {
	Running       int
	Pending       int
	Capacity      int
	EstimatedWait time.Duration
	Rejected      int
}

// New returns a scheduler for the given resources. Requests with
// an estimated queue time above maxWait are rejected.
func New(slots int, memory int64, maxWait time.Duration) *Scheduler {
	return &Scheduler{slots: slots, capacity: slots, memory: memory, maxWait: maxWait, averageRuntime: initialRuntime}
}

// Reservation holds queue capacity for a fixed number of runs.
type Reservation struct {
	scheduler *Scheduler
	left      int
	// share limits the slots of one request, so that a single request cannot
	// occupy the whole server.
	share chan struct{}
}

// Reserve allocates queue capacity for a number of runs, or returns a BusyError.
// The caller must close the reservation.
func (s *Scheduler) Reserve(runs int) (*Reservation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if wait := s.wait(); wait > s.maxWait {
		s.rejected++
		seconds := math.Ceil(wait.Seconds())
		return nil, &BusyError{RetryAfter: time.Duration(seconds) * time.Second}
	}
	s.pending += runs
	return &Reservation{scheduler: s, left: runs, share: make(chan struct{}, max(1, s.capacity/2))}, nil
}

func (s *Scheduler) wait() time.Duration {
	return s.averageRuntime * time.Duration(s.pending) / time.Duration(s.capacity)
}

// Stats returns current utilisation.
func (s *Scheduler) Stats() Stats {
	s.mu.Lock()
	defer s.mu.Unlock()
	return Stats{Running: s.running, Pending: s.pending, Capacity: s.capacity, EstimatedWait: s.wait(), Rejected: s.rejected}
}

// Acquire blocks until a CPU slot and the given memory are available. The
// returned function releases them. Acquire is safe for concurrent use.
func (r *Reservation) Acquire(ctx context.Context, memory int64) (release func(), err error) {
	select {
	case r.share <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	s := r.scheduler
	w := &waiter{memory: memory, ready: make(chan struct{})}
	s.mu.Lock()
	s.queue = append(s.queue, w)
	s.dispatch()
	s.mu.Unlock()

	select {
	case <-w.ready:
	case <-ctx.Done():
		s.mu.Lock()
		defer s.mu.Unlock()
		<-r.share
		if i := slices.Index(s.queue, w); i >= 0 {
			s.queue = slices.Delete(s.queue, i, i+1)
			s.dispatch()
		} else {
			s.release(w.memory)
		}
		return nil, ctx.Err()
	}

	s.mu.Lock()
	r.left--
	s.pending--
	s.mu.Unlock()
	start := time.Now()
	return func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.averageRuntime = (s.averageRuntime*9 + time.Since(start)) / 10
		s.release(memory)
		<-r.share
	}, nil
}

// Close releases the capacity of runs that did not start.
func (r *Reservation) Close() {
	r.scheduler.mu.Lock()
	defer r.scheduler.mu.Unlock()
	r.scheduler.pending -= r.left
	r.left = 0
}

// dispatch starts queued runs in strict order. Skipping a run that does not fit
// would starve runs with large memory limits.
func (s *Scheduler) dispatch() {
	for len(s.queue) > 0 && s.slots > 0 && s.queue[0].memory <= s.memory {
		next := s.queue[0]
		s.queue = s.queue[1:]
		s.slots--
		s.memory -= next.memory
		s.running++
		close(next.ready)
	}
}

func (s *Scheduler) release(memory int64) {
	s.slots++
	s.memory += memory
	s.running--
	s.dispatch()
}
