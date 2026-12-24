// Command goboxd serves the HTTP API that runs untrusted code in sandboxes.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"runtime/debug"
	"syscall"
	"time"

	"github.com/thesouldev/goboxd/internal/api"
	"github.com/thesouldev/goboxd/internal/engine"
	"github.com/thesouldev/goboxd/internal/language"
	"github.com/thesouldev/goboxd/internal/sandbox"
	"github.com/thesouldev/goboxd/internal/scheduler"
)

const (
	shutdownTimeout = 25 * time.Second
	// reservedMemory covers the goboxd process, excluding request buffers.
	reservedMemory = 96 << 20
)

type config struct {
	addr        string
	metricsAddr string
	toolchains  string
	image       string
	noAuth      bool
	token       string
	corsOrigin  string
	slots       int
	memoryMB    int
	maxWait     time.Duration
	maxLimits   language.Limits
}

func main() {
	var c config
	flag.StringVar(&c.addr, "addr", ":8080", "address to listen on")
	flag.StringVar(&c.metricsAddr, "metrics-addr", ":9090", "address for /metrics, empty to turn it off")
	flag.StringVar(&c.toolchains, "toolchains", "/var/lib/goboxd/toolchains", "folder with the installed language definitions")
	flag.StringVar(&c.image, "image", "/var/lib/goboxd/rootfs.erofs", "disk image that sandboxes see as their root")
	flag.BoolVar(&c.noAuth, "no-auth", false, "accept requests without a token")
	flag.StringVar(&c.corsOrigin, "cors-origin", "", "origin of a web page that may call the API, empty for none")
	flag.IntVar(&c.slots, "slots", runtime.GOMAXPROCS(0), "commands to run at once")
	flag.IntVar(&c.memoryMB, "memory-mb", 0, "memory to share out, 0 to use what the container has")
	flag.DurationVar(&c.maxWait, "max-wait", 2*time.Second, "turn requests away when they would wait longer")
	flag.IntVar(&c.maxLimits.TimeMS, "max-time-ms", 30000, "maximum time limit a caller may ask for")
	flag.IntVar(&c.maxLimits.MemoryMB, "max-memory-mb", 2048, "maximum memory limit a caller may ask for")
	flag.IntVar(&c.maxLimits.Processes, "max-processes", 256, "maximum process limit a caller may ask for")
	flag.IntVar(&c.maxLimits.OutputKB, "max-output-kb", 4096, "maximum output limit a caller may ask for")
	flag.Parse()
	c.token = os.Getenv("GOBOXD_TOKEN")

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, c); err != nil {
		slog.Error("goboxd stopped", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, c config) error {
	if c.token == "" && !c.noAuth {
		return errors.New("set GOBOXD_TOKEN, or pass -no-auth to accept anyone")
	}
	packs, err := language.Load(os.DirFS(c.toolchains))
	if err != nil {
		return fmt.Errorf("load languages: %w", err)
	}
	total := int64(c.memoryMB) << 20
	if total == 0 {
		if total, err = sandbox.AvailableMemory(); err != nil {
			return fmt.Errorf("find available memory: %w", err)
		}
	}
	buffers := min(total/8, 256<<20)
	debug.SetMemoryLimit(buffers + reservedMemory)
	budget := total - buffers - reservedMemory
	c.maxLimits.MemoryMB = min(c.maxLimits.MemoryMB, int((budget-sandbox.MemoryOverhead)>>20))
	if err := checkLimits(packs, c.maxLimits); err != nil {
		return err
	}
	runner, err := sandbox.NewRunsc(c.image)
	if err != nil {
		return fmt.Errorf("prepare sandbox: %w", err)
	}
	versions, err := checkLanguages(ctx, runner, packs, c.slots)
	if err != nil {
		return err
	}

	sched := scheduler.New(c.slots, budget, c.maxWait)
	stats := newMetrics(sched)
	handler := api.NewHandler(api.Config{
		Engine:      engine.New(runner, sched, sandbox.MemoryOverhead, stats.observe),
		Packs:       packs,
		Versions:    versions,
		MaxLimits:   c.maxLimits,
		Token:       c.token,
		CORSOrigin:  c.corsOrigin,
		BufferBytes: buffers,
	})
	slog.Info("ready", "addr", c.addr, "languages", len(packs), "slots", c.slots, "memory_mb", budget>>20)

	servers := []*http.Server{newServer(c.addr, handler)}
	if c.metricsAddr != "" {
		mux := http.NewServeMux()
		mux.Handle("GET /metrics", stats)
		servers = append(servers, newServer(c.metricsAddr, mux))
	}
	return serve(ctx, servers)
}

func newServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}
}

// serve runs until ctx is cancelled, then waits for active requests.
func serve(ctx context.Context, servers []*http.Server) error {
	// Cancellation terminates the sandboxes of active requests.
	requests, cancelRequests := context.WithCancel(context.Background())
	defer cancelRequests()
	failed := make(chan error, len(servers))
	for _, server := range servers {
		server.BaseContext = func(net.Listener) context.Context { return requests }
		go func() {
			if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
				failed <- fmt.Errorf("serve %s: %w", server.Addr, err)
			}
		}()
	}

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	slog.Info("shutting down")
	timeout, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	var errs []error
	for _, server := range servers {
		if err := server.Shutdown(timeout); err != nil {
			cancelRequests()
			last, stop := context.WithTimeout(context.Background(), 3*time.Second)
			errs = append(errs, fmt.Errorf("shutdown: %w", err), server.Shutdown(last))
			stop()
		}
	}
	return errors.Join(errs...)
}
