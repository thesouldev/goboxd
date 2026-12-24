//go:build integration

package integration

import (
	"bufio"
	"context"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func metric(t *testing.T, name string) float64 {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, os.Getenv("GOBOXD_METRICS_URL"), nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	for lines := bufio.NewScanner(resp.Body); lines.Scan(); {
		if value, found := strings.CutPrefix(lines.Text(), name+" "); found {
			number, err := strconv.ParseFloat(value, 64)
			if err != nil {
				t.Fatal(err)
			}
			return number
		}
	}
	t.Fatalf("no metric called %s", name)
	return 0
}

func waitForIdle(t *testing.T, limit time.Duration) {
	t.Helper()
	for deadline := time.Now().Add(limit); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if metric(t, "goboxd_running") == 0 && metric(t, "goboxd_pending") == 0 {
			return
		}
	}
	t.Errorf("not idle after %s", limit)
}

func TestDisconnectReleasesSlot(t *testing.T) {
	waitForIdle(t, 10*time.Second)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		_, _, _, _ = request(ctx, http.MethodPost, "/v1/run", object{
			"language": "py3", "source": "while True: pass", "run": object{"limits": object{"time_ms": 20000}}, "tests": []object{{}, {}},
		})
	}()
	time.Sleep(500 * time.Millisecond)
	if running := metric(t, "goboxd_running"); running != 2 {
		t.Errorf("running = %v, want 2", running)
	}
	cancel()
	<-done
	waitForIdle(t, time.Second)
}

// TestBlockedRequestDoesNotBlockOthers submits many tests that only sleep.
func TestBlockedRequestDoesNotBlockOthers(t *testing.T) {
	waitForIdle(t, 10*time.Second)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		_, _, _, _ = request(ctx, http.MethodPost, "/v1/run", object{
			"language": "py3", "source": "import time; time.sleep(1000)", "tests": []object{{}, {}, {}, {}, {}, {}, {}, {}},
		})
	}()
	time.Sleep(500 * time.Millisecond)
	start := time.Now()
	if got := runCode(t, "py3", "print(1)", "", nil); got.Status != "ok" || time.Since(start) > time.Second {
		t.Errorf("%s after %s", got.Status, time.Since(start))
	}
	cancel()
	<-done
	waitForIdle(t, time.Second)
}

func TestOverloadRejectsRequests(t *testing.T) {
	var mu sync.Mutex
	statuses := map[int]int{}
	var wg sync.WaitGroup
	for range 300 {
		wg.Go(func() {
			status, header, _, err := request(t.Context(), http.MethodPost, "/v1/run", object{
				"language": "py3", "source": "print(sum(range(3000000)))", "tests": []object{{}, {}, {}},
			})
			if err != nil {
				t.Error(err)
				return
			}
			if status == http.StatusServiceUnavailable && header.Get("Retry-After") == "" {
				t.Error("503 without Retry-After")
			}
			mu.Lock()
			defer mu.Unlock()
			statuses[status]++
		})
	}
	wg.Wait()
	t.Logf("responses: %v", statuses)
	if statuses[200] == 0 || statuses[503] == 0 || statuses[200]+statuses[503] != 300 {
		t.Errorf("responses = %v, want only 200 and 503", statuses)
	}
	waitForIdle(t, time.Second)
}
