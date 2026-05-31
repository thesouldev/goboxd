# Execution Flow

The following diagram illustrates the complete lifecycle of a code execution job within the `goboxd` platform.

```mermaid
sequenceDiagram
    autonumber
    actor Client as 💻 Client
    participant API as ⚙️ API Server
    participant Queue as ⏳ Job Queue
    participant Worker as 🤖 Async Worker
    participant Store as 💾 Result Store
    participant Docker as 📦 Docker Sandbox

    Client->>API: POST /run (Code, Tests, Limits)
    API->>Store: Initialize Job (status = "queued")
    API->>Queue: Push Job
    API-->>Client: HTTP 200 (job_id, status = "queued")
    
    Queue->>Worker: Consume Job
    Worker->>Store: Update Job (status = "running")
    Worker->>Worker: Create Temp Workspace Directory
    Worker->>Worker: Write source file to language.Filename
    
    Note over Worker, Docker: If compile command is defined in YAML registry
    Worker->>Docker: Compile inside Docker (g++ solution.cpp)
    Docker-->>Worker: Return CompileResult
    
    alt Compile Fails
        Worker->>Store: Update Job (status = "build_failed", error)
    else Compile Succeeds
        loop For Each Test Case
            Worker->>Docker: Execute Program inside Sandbox
            Docker-->>Worker: Capture outputs, exitCode, timeMS
            Worker->>Worker: Judge output (Expected vs Actual)
        end
        Worker->>Store: Update Job (status = "accepted" or failure, result)
    end
    
    Worker->>Worker: Purge temp workspace directory
    
    Client->>API: GET /jobs/{id}
    API->>Store: Retrieve Job Result
    API-->>Client: HTTP 200 (JobResult JSON)
```
