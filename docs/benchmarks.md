# Benchmarks

`make bench` compares gVisor with no sandbox and checks that its limits hold. Pass `ARGS="-checks speed"` to run one group.

The numbers below come from an Apple laptop (arm64) with 4 CPUs given to the test and 4 runs at a time. They have not been repeated on amd64.

| Task | No sandbox, median | gVisor, median | gVisor, 95th percentile |
|---|---|---|---|
| Start and exit | under 1 ms | 18 ms | 54 ms |
| Compile C | 18 ms | 85 ms | 150 ms |
| Calculate in C | 430 ms | 461 ms | 466 ms |
| Python script | 32 ms | 82 ms | 94 ms |
| Compile Java | 582 ms | 1109 ms | 1153 ms |
| Run Java source | 577 ms | 1112 ms | 1187 ms |

- A waiting sandbox adds about 11 MB, including its helper processes.
- All 100 programs that went over a 256 MB limit were killed and detected.
- A fork bomb stops at the process limit and fails like it would on Linux.
- 1,000 runs, a third of them cancelled, left no processes, cgroups, mounts or folders.
- PostgreSQL and Flask both work on loopback with no outside network.

Compiling is slow because compilers start many processes and open many files, and gVisor handles each of those calls itself. Reading the toolchains from one EROFS image instead of a folder made compiling C and running Python about 15% faster.
