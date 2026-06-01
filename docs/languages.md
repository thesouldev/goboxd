# Language Registry

All language definitions live in `config/languages.yaml`. Adding a new language requires zero Go code changes.

## In-scope languages (7)

| ID | Name | Type | Build | Run |
|----|------|------|-------|-----|
| py3 | Python 3 | Interpreted | — | python3 solution.py |
| bash | Bash | Interpreted | — | bash solution.sh |
| node | JavaScript (Node) | Interpreted | — | node solution.js |
| cpp | C++ | Compiled | g++ | ./solution |
| c | C | Compiled | gcc | ./solution |
| java | Java | Compiled | javac | java Main |
| verilog | Verilog | Compiled | iverilog | vvp solution |

## Bonus languages (4)

| ID | Name | Type | Build | Run |
|----|------|------|-------|-----|
| rust | Rust | Compiled | rustc | ./solution |
| go | Go | Interpreted | — | go run solution.go |
| kotlin | Kotlin | Compiled | kotlinc | java -jar solution.jar |
| ruby | Ruby | Interpreted | — | ruby solution.rb |

## Adding a new language

1. Add a YAML block to `config/languages.yaml`:

```yaml
  - id: swift
    name: Swift
    source_filename: solution.swift
    run:
      cmd: /usr/bin/swift
      args: ["{{source}}"]
      limits:
        wall_time_s: 9
        memory_kb: 102400
        max_processes: 100
```

2. Add the install line to the Dockerfile runtime stage:

```dockerfile
RUN apt-get install -y swift
```

3. Restart the container. No Go recompilation needed.

## Template variables

- `{{source}}` — resolved source filename
- `{{artifact}}` — resolved artifact filename
- `{{flags}}` — expanded to user-provided flags (build step only)

## Filename strategies

- Default: uses `source_filename` from YAML
- `from_request`: requires client to provide `source_filename` in the request body (e.g., Java)
