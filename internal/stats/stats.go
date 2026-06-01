package stats

import "sync/atomic"

type Stats struct {
	inFlight atomic.Int64
	total    atomic.Int64
	failed   atomic.Int64
}

func (s *Stats) IncInFlight() {
	s.inFlight.Add(1)
}

func (s *Stats) DecInFlight() {
	s.inFlight.Add(-1)
}

func (s *Stats) IncTotal() {
	s.total.Add(1)
}

func (s *Stats) IncFailed() {
	s.failed.Add(1)
}

func (s *Stats) Snapshot() (inFlight, total, failed int64) {
	return s.inFlight.Load(), s.total.Load(), s.failed.Load()
}
