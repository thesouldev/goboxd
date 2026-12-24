// Command load sends a burst of submissions with retries and reports throughput
// and latency.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"os"
	"slices"
	"strconv"
	"sync"
	"time"
)

var sources = map[string]string{
	"py3":  "print(sum(int(x) for x in input().split()))",
	"c":    "#include <stdio.h>\nint main(void) { int a, b; scanf(\"%d %d\", &a, &b); printf(\"%d\\n\", a + b); }",
	"java": "import java.util.Scanner;\npublic class Main { public static void main(String[] a) { Scanner s = new Scanner(System.in); System.out.println(s.nextInt() + s.nextInt()); } }",
}

type outcome struct {
	latency time.Duration
	retries int
	err     error
}

func main() {
	clients := flag.Int("clients", 3000, "number of clients, one submission each")
	spread := flag.Duration("spread", 10*time.Second, "arrival period of the clients")
	tests := flag.Int("tests", 3, "tests per submission")
	language := flag.String("language", "py3", "py3, c or java")
	flag.Parse()

	body, err := submission(*language, *tests)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := waitUntilReady(time.Minute); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	outcomes := make([]outcome, *clients)
	start := time.Now()
	var wg sync.WaitGroup
	for i := range outcomes {
		wg.Go(func() {
			time.Sleep(rand.N(*spread)) //nolint:gosec
			outcomes[i] = submit(body)
		})
	}
	wg.Wait()
	if !report(outcomes, *tests, time.Since(start)) {
		os.Exit(1)
	}
}

func waitUntilReady(timeout time.Duration) error {
	for deadline := time.Now().Add(timeout); ; time.Sleep(200 * time.Millisecond) {
		resp, err := http.Get(os.Getenv("GOBOXD_URL") + "/readyz") //nolint:noctx,gosec
		if err == nil {
			_ = resp.Body.Close()
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("server not ready: %w", err)
		}
	}
}

func submission(language string, tests int) ([]byte, error) {
	source, ok := sources[language]
	if !ok {
		return nil, fmt.Errorf("no sample program for %q", language)
	}
	cases := make([]map[string]string, tests)
	for i := range cases {
		cases[i] = map[string]string{"stdin": fmt.Sprintf("%d 1\n", i), "expected": fmt.Sprintf("%d\n", i+1)}
	}
	return json.Marshal(map[string]any{"language": language, "source": source, "tests": cases})
}

func submit(body []byte) outcome {
	var result outcome
	start := time.Now()
	for {
		status, retryAfter, reply, err := send(body)
		if err == nil && status == http.StatusServiceUnavailable {
			result.retries++
			// Jitter prevents synchronised retries.
			time.Sleep(time.Duration((0.5 + rand.Float64()) * float64(retryAfter))) //nolint:gosec
			continue
		}
		result.latency = time.Since(start)
		if err == nil && (status != http.StatusOK || !bytes.HasPrefix(reply, []byte(`{"status":"ok"`))) {
			err = errors.New(strconv.Itoa(status) + " " + string(reply))
		}
		result.err = err
		return result
	}
}

func send(body []byte) (status int, retryAfter time.Duration, reply []byte, err error) {
	req, err := http.NewRequest(http.MethodPost, os.Getenv("GOBOXD_URL")+"/v1/run", bytes.NewReader(body)) //nolint:noctx,gosec
	if err != nil {
		return 0, 0, nil, err
	}
	req.Header.Set("Authorization", "Bearer "+os.Getenv("GOBOXD_TOKEN"))
	resp, err := http.DefaultClient.Do(req) //nolint:gosec
	if err != nil {
		return 0, 0, nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	seconds, _ := strconv.Atoi(resp.Header.Get("Retry-After"))
	reply, err = io.ReadAll(resp.Body)
	return resp.StatusCode, time.Duration(max(seconds, 1)) * time.Second, reply, err
}

func report(outcomes []outcome, tests int, elapsed time.Duration) bool {
	var latencies []time.Duration
	retries, failed := 0, 0
	for _, o := range outcomes {
		retries += o.retries
		if o.err != nil {
			if failed++; failed <= 5 {
				fmt.Println("failed:", o.err)
			}
			continue
		}
		latencies = append(latencies, o.latency)
	}
	fmt.Printf("%d submissions with %d tests in %.1fs, %d failed, %d retries\n", len(outcomes), tests, elapsed.Seconds(), failed, retries)
	if len(latencies) > 0 {
		slices.Sort(latencies)
		at := func(p int) float64 { return latencies[(len(latencies)-1)*p/100].Seconds() }
		fmt.Printf("%.1f submissions/s, time to result: median %.1fs, p95 %.1fs, max %.1fs\n",
			float64(len(latencies))/elapsed.Seconds(), at(50), at(95), at(100))
	}
	return failed == 0
}
