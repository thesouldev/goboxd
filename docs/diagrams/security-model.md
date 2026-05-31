# Security Model

`goboxd` leverages a defense-in-depth security approach. The sandbox wraps untrusted code in a highly restricted `nsjail` environment, which is itself running inside a heavily restricted Docker container.

```mermaid
graph TD
    Host["💻 Host System"]
    
    subgraph Docker Container ["🐳 Docker Sandbox Layer"]
        ReadOnly["🔒 Readonly Filesystem"]
        NoNet["🚫 Network None"]
        Pids["👥 PID Limit 64"]
        Mem["🧠 Memory 128MB"]
        Cap["🚫 Capability Drop ALL"]
        CapAdd["🔑 Selective Caps SETUID/SETGID/SETPCAP"]
        Tmpfs["💽 Ephemeral tmpfs 16MB"]
        
        subgraph nsjail Layer ["🛡️ nsjail Supervisor Layer"]
            RlimitAS["📉 Virtual Memory Limit 512MB"]
            RlimitCPU["⏳ CPU Time Limit 5s"]
            RlimitProc["👥 Max Processes Limit 64"]
            Chroot["🔒 Chroot Isolation"]
        end
    end
    
    Host ---> Docker Container
```

## Layers of Security

1. **Docker Container Layer**: Provides baseline cgroups isolation, drops capabilities, limits network egress, and presents a read-only filesystem except for explicit tmpfs points.
2. **nsjail Layer**: Ensures fine-grained resource constraints (`rlimit`), isolated namespaces for processes and files, preventing internal forks or memory bloat from compromising the sandbox environment.
