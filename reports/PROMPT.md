# Prompts I Used

These are the things I asked AI to help me with while building goboxd. Everything else — the architecture, project structure, testing strategy, Docker setup, docs — I did myself.

---

### Getting the exit code from a killed process

I knew I needed to extract the actual exit code when a subprocess fails, but Go's `exec.Run()` just gives you an `error`. I asked:

> "How do I get the real exit code from a failed exec.Command in Go? I need to handle both normal failures and timeouts differently."

Got back the `errors.As` + `syscall.WaitStatus` pattern. Used exit code 124 for timeouts (same as the Unix `timeout` command).

---

### Graceful shutdown

I had the basic server running but it would just die on Ctrl+C. I needed it to finish in-flight requests first for Docker. I asked:

> "What's the cleanest way to do graceful shutdown in a Go HTTP server? I need it to handle SIGINT and SIGTERM."

Got the `signal.Notify` + `srv.Shutdown(ctx)` pattern with a 10-second drain timeout.

---

### Structuring the YAML config loader

I decided to move languages from hardcoded Go to a YAML file. I had the YAML structure figured out but needed help with the loader:

> "I have a languages.yaml with compile/run commands. Help me write a LoadConfig function that validates the YAML — check for missing fields, empty languages, bad YAML — and returns clear errors."

---

### Readiness probe logic

I wanted `/readyz` to actually check if all the runtimes are installed, not just return 200. I asked:

> "I need a readiness endpoint that checks if every language's compiler/interpreter is on PATH and returns per-language status as JSON. 200 if all ready, 503 if any missing."

---

### Table-driven test pattern

My handler tests were repetitive — same setup, different inputs. I asked:

> "How do I convert these handler tests to table-driven subtests in Go?"

Way cleaner. Adding a new test case is now just adding a row to the table.

---

That's it. Five prompts total. The rest — deciding on the package layout, choosing which languages to support, writing the Dockerfile, the executor logic, the handler validation, the README, the reports — was all me.
