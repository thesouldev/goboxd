// Package stats provides atomic counters for the /info endpoint.
package stats

import (
	"sync/atomic"
	"syscall"
	"time"
)

// Stats holds all runtime counters for the daemon.
type Stats struct {
	inFlight           atomic.Int64
	jobsTotal          atomic.Int64
	jobsFailedInternal atomic.Int64
	lastInternalError  atomic.Value // stores time.Time, or nil
}

// IncInFlight increments the in-flight counter. Call before starting a job.
func (s *Stats) IncInFlight() { s.inFlight.Add(1) }

// DecInFlight decrements the in-flight counter. Call after a job finishes.
func (s *Stats) DecInFlight() { s.inFlight.Add(-1) }

// IncTotal increments the total jobs counter.
func (s *Stats) IncTotal() { s.jobsTotal.Add(1) }

// IncFailedInternal increments the internal failure counter and records the time.
func (s *Stats) IncFailedInternal() {
	s.jobsFailedInternal.Add(1)
	s.lastInternalError.Store(time.Now().UTC())
}

// InFlight returns the current in-flight count.
func (s *Stats) InFlight() int64 { return s.inFlight.Load() }

// JobsTotal returns the total jobs processed.
func (s *Stats) JobsTotal() int64 { return s.jobsTotal.Load() }

// JobsFailedInternal returns the count of internal failures.
func (s *Stats) JobsFailedInternal() int64 { return s.jobsFailedInternal.Load() }

// LastInternalErrorAt returns the time of the last internal error, or zero.
func (s *Stats) LastInternalErrorAt() time.Time {
	v := s.lastInternalError.Load()
	if v == nil {
		return time.Time{}
	}
	return v.(time.Time)
}

// DiskFreeBytes returns free bytes at the given path via statfs.
// Returns 0 on error.
func DiskFreeBytes(path string) uint64 {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(path, &stat); err != nil {
		return 0
	}
	return stat.Bavail * uint64(stat.Bsize)
}
