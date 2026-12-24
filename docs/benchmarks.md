# Benchmarks

`make bench` measures gVisor against native execution and verifies limit enforcement. `ARGS="-checks speed"` selects one group.

Environment: arm64 laptop, 4 CPUs, 4 concurrent runs. Not measured on amd64.

| Task | No sandbox, median | gVisor, median | gVisor, 95th percentile |
|---|---|---|---|
| Start and exit | under 1 ms | 18 ms | 54 ms |
| Compile C | 18 ms | 85 ms | 150 ms |
| Calculate in C | 430 ms | 461 ms | 466 ms |
| Python script | 32 ms | 82 ms | 94 ms |
| Compile Java | 582 ms | 1109 ms | 1153 ms |
| Run Java source | 577 ms | 1112 ms | 1187 ms |

- An idle sandbox uses about 11 MB, including helper processes.
- All 100 programs that went over a 256 MB limit were killed and detected.
- A fork bomb is stopped at the process limit, and `fork` returns an error as on Linux.
- 1,000 runs, a third of them cancelled, left no processes, cgroups, mounts or folders.
- PostgreSQL and Flask both work on loopback with no outside network.

Compilers create processes and open files frequently, and gVisor handles each of these system calls in user space. An EROFS image instead of a directory as the root file system reduced C compile and Python run times by about 15%.
