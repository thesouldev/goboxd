package main

import (
	"fmt"
	"maps"
	"net/http"
	"slices"
	"sync"

	"github.com/thesouldev/goboxd/internal/engine"
	"github.com/thesouldev/goboxd/internal/scheduler"
)

// metrics serves counters in the Prometheus text format.
type metrics struct {
	scheduler *scheduler.Scheduler

	mu       sync.Mutex
	commands map[string]int
}

func newMetrics(s *scheduler.Scheduler) *metrics {
	return &metrics{scheduler: s, commands: map[string]int{}}
}

func (m *metrics) observe(kind string, status engine.Status) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.commands[fmt.Sprintf("kind=%q,status=%q", kind, status)]++
}

func (m *metrics) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	stats := m.scheduler.Stats()
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	write := func(name, kind, help string, value any) {
		_, _ = fmt.Fprintf(w, "# HELP %s %s\n# TYPE %s %s\n%s %v\n", name, help, name, kind, name, value)
	}
	write("goboxd_running", "gauge", "Commands running now.", stats.Running)
	write("goboxd_pending", "gauge", "Commands waiting to run.", stats.Pending)
	write("goboxd_capacity", "gauge", "Commands that can run at once.", stats.Capacity)
	write("goboxd_wait_seconds", "gauge", "Expected wait for a new request.", stats.EstimatedWait.Seconds())
	write("goboxd_rejected_total", "counter", "Requests turned away because the queue was full.", stats.Rejected)

	m.mu.Lock()
	defer m.mu.Unlock()
	_, _ = fmt.Fprint(w, "# HELP goboxd_commands_total Finished commands.\n# TYPE goboxd_commands_total counter\n")
	for _, labels := range slices.Sorted(maps.Keys(m.commands)) {
		_, _ = fmt.Fprintf(w, "goboxd_commands_total{%s} %d\n", labels, m.commands[labels])
	}
}
