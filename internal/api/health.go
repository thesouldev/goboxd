package api

import (
	"net/http"
	"runtime/debug"
	"time"

	"github.com/thesouldev/goboxd/internal/config"
	"github.com/thesouldev/goboxd/internal/stats"
)

// healthzHandler returns a cheap liveness response.
// GET /healthz — always 200 if the process is running.
func healthzHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}
}

// readyzHandler returns 200 only when nsjail is executable and all registered
// languages pass their smoke probes.
// GET /readyz
func readyzHandler(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		res := d.StartupProbe()

		nsjailOut := map[string]any{
			"ok":      res.Nsjail.OK,
			"version": res.Nsjail.Version,
		}
		if !res.Nsjail.OK {
			nsjailOut["error"] = res.Nsjail.Error
		}

		langsOut := map[string]any{}
		for id, lp := range res.Languages {
			entry := map[string]any{"ok": lp.OK, "version": lp.Version}
			if !lp.OK {
				entry["error"] = lp.Error
			}
			langsOut[id] = entry
		}

		status := "ok"
		code := http.StatusOK
		if !res.AllHealthy() {
			status = "degraded"
			code = http.StatusServiceUnavailable
		}

		writeJSON(w, code, map[string]any{
			"status":    status,
			"nsjail":    nsjailOut,
			"languages": langsOut,
		})
	}
}

// infoHandler returns build metadata, nsjail info, language list, limits, and stats.
// GET /info — always 200.
func infoHandler(d Deps) http.HandlerFunc {
	buildInfo := gatherBuildInfo()

	return func(w http.ResponseWriter, r *http.Request) {
		probe := d.StartupProbe()

		// Build language list.
		langs := make([]map[string]any, 0, len(d.Registry.Languages))
		for _, lang := range d.Registry.Languages {
			lp := probe.Languages[lang.ID]
			langs = append(langs, map[string]any{
				"id":      lang.ID,
				"name":    lang.Name,
				"version": lp.Version,
				"default_run_limits": map[string]any{
					"wall_time_s":   lang.Run.Limits.WallTimeS,
					"memory_kb":     lang.Run.Limits.MemoryKB,
					"max_processes": lang.Run.Limits.MaxProcesses,
				},
			})
		}

		var lastErrAt *string
		if t := d.Stats.LastInternalErrorAt(); !t.IsZero() {
			s := t.Format(time.RFC3339)
			lastErrAt = &s
		}

		diskFree := stats.DiskFreeBytes(d.Cfg.JailDir)

		writeJSON(w, http.StatusOK, map[string]any{
			"build_info": buildInfo,
			"nsjail": map[string]any{
				"path":    d.Cfg.NsjailPath,
				"version": probe.Nsjail.Version,
			},
			"languages": langs,
			"limits": map[string]any{
				"max_source_bytes":    d.Cfg.MaxSourceBytes,
				"max_tests":           d.Cfg.MaxTests,
				"max_concurrent_jobs": d.Cfg.MaxConcurrentJobs,
			},
			"stats": map[string]any{
				"in_flight_jobs":         d.Stats.InFlight(),
				"jobs_total":             d.Stats.JobsTotal(),
				"jobs_failed_internal":   d.Stats.JobsFailedInternal(),
				"last_internal_error_at": lastErrAt,
				"disk_free_bytes_jail_dir": diskFree,
			},
		})
	}
}

// gatherBuildInfo collects version, commit, and Go version from build metadata.
func gatherBuildInfo() map[string]string {
	info := map[string]string{
		"version":    "0.1.0",
		"commit":     "unknown",
		"go_version": "unknown",
	}
	if bi, ok := debug.ReadBuildInfo(); ok {
		info["go_version"] = bi.GoVersion
		for _, s := range bi.Settings {
			if s.Key == "vcs.revision" && len(s.Value) >= 7 {
				info["commit"] = s.Value[:7]
			}
		}
	}
	return info
}


