package scheduler

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func reserve(t *testing.T, sched *Scheduler, runs int) *Reservation {
	t.Helper()
	reservation, err := sched.Reserve(runs)
	if err != nil {
		t.Fatal(err)
	}
	return reservation
}

func TestNeverExceedsSlotsOrMemory(t *testing.T) {
	const slots, memory = 3, 100
	sched := New(slots, memory, time.Hour)
	var running, used atomic.Int64
	var wg sync.WaitGroup
	for i := range 200 {
		wg.Go(func() {
			reservation := reserve(t, sched, 1)
			defer reservation.Close()
			need := int64(20 + i%60)
			release, err := reservation.Acquire(context.Background(), need)
			if err != nil {
				t.Error(err)
				return
			}
			if n := running.Add(1); n > slots {
				t.Errorf("%d running at once", n)
			}
			if n := used.Add(need); n > memory {
				t.Errorf("%d memory in use", n)
			}
			time.Sleep(100 * time.Microsecond)
			running.Add(-1)
			used.Add(-need)
			release()
		})
	}
	wg.Wait()
	if s := sched.Stats(); s.Running != 0 || s.Pending != 0 || sched.slots != slots || sched.memory != memory {
		t.Errorf("resources were not released: %+v", s)
	}
}

func TestRejectsWhenOverloaded(t *testing.T) {
	sched := New(1, 100, time.Second)
	reservation := reserve(t, sched, 20)
	_, err := sched.Reserve(1)
	var busy *BusyError
	if !errors.As(err, &busy) || busy.RetryAfter != 4*time.Second {
		t.Fatalf("err = %v, want a 4s retry", err)
	}
	reservation.Close()
	reserve(t, sched, 1).Close()
}

func TestRequestCannotOccupyAllSlots(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		sched := New(4, 100, time.Hour)
		large, small := reserve(t, sched, 10), reserve(t, sched, 1)
		for range 10 {
			go func() {
				release, err := large.Acquire(t.Context(), 1)
				if err != nil {
					t.Error(err)
					return
				}
				time.Sleep(time.Minute)
				release()
			}()
		}
		synctest.Wait()
		if running := sched.Stats().Running; running != 2 {
			t.Errorf("one request runs %d commands, want 2 of 4", running)
		}
		start := time.Now()
		release, err := small.Acquire(t.Context(), 1)
		if err != nil {
			t.Fatal(err)
		}
		if waited := time.Since(start); waited != 0 {
			t.Errorf("the second request waited %s", waited)
		}
		release()
		time.Sleep(10 * time.Minute)
		if s := sched.Stats(); s.Running != 0 || s.Pending != 0 {
			t.Errorf("stats = %+v", s)
		}
	})
}

func TestCancelledRunIsDequeued(t *testing.T) {
	sched := New(1, 100, time.Hour)
	reservation := reserve(t, sched, 3)
	release, err := reservation.Acquire(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := reservation.Acquire(ctx, 1); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v", err)
	}
	release()
	release, err = reservation.Acquire(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	release()
	reservation.Close()
	if s := sched.Stats(); s.Pending != 0 || s.Running != 0 {
		t.Errorf("stats = %+v", s)
	}
}
