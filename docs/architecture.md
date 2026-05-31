# System Architecture

`goboxd` is a scalable, isolated, asynchronous code execution platform designed to evaluate untrusted code against test cases securely.

## Core Components

1. **API Router (`internal/api`)**
   The entrypoint for all incoming requests. Accepts code submissions, validates request payloads, and enqueues jobs. Exposes a REST interface for clients to submit jobs and poll for results.

2. **Job Queue (`internal/queue`)**
   A buffered channel-backed queue that connects the API layer to the worker pool. Submissions are pushed here to detach long-running executions from HTTP request threads.

3. **Worker Pool (`internal/queue/worker.go`)**
   A pool of concurrent goroutines that consume jobs from the queue. Each worker handles the complete lifecycle of a job:
   - Creating a temporary, isolated workspace on disk.
   - Writing the user's source code.
   - Dispatching a compile container (if applicable).
   - Dispatching run containers for each test case.
   - Evaluating output and determining the final `JobStatus`.
   - Cleaning up the workspace immediately after completion.

4. **Result Store (`internal/store`)**
   A thread-safe, concurrent map implementation used to persist job states. Workers update job states, and the API queries this store to serve results back to clients.

5. **Sandbox Runtime (`internal/sandbox`)**
   The execution engine that interfaces with the host's Docker daemon. Constructs secure execution boundaries by spawning tightly constrained, ephemeral Docker containers (and nested `nsjail` limits) for both compilation and runtime execution.