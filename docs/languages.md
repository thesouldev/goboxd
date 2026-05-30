# Adding a Language

A new language requires exactly one YAML block in `languages/languages.yaml` and one `apt-get install` line (or equivalent) in the `Dockerfile`. No Go code changes.

---

## The YAML block

Add an entry under the `languages:` key. The full schema:

```yaml
- id: rust                         # required: short identifier used in POST /run
  name: "Rust"                     # required: display name for /info
  source_filename: solution.rs     # filename inside the sandbox (for non-Java languages)

  # source_filename_strategy: from_request   # use this for Java-like languages where
  # artifact_filename_strategy: from_request # the filename must match the class name

  artifact: solution               # output binary name (compiled languages only)

  build:                           # omit for interpreted languages
    cmd: /usr/bin/rustc            # absolute path to compiler
    args: ["{{flags}}", "-o", "{{artifact}}", "{{source}}"]
    limits:
      wall_time_s: 30
      memory_kb: 2097152
      max_processes: 100
    flag_allowlist:                # only these flags are accepted from the client
      - "-O"
      - "--edition=*"              # * suffix = prefix match

  run:
    cmd: ./solution                # for compiled: the artifact; for interpreted: the runtime
    args: ["{{source}}"]           # {{source}}, {{artifact}}, {{flags}} are expanded
    limits:
      wall_time_s: 5
      memory_kb: 524288
      max_processes: 64

  smoke_probe: "--version"         # argument passed to cmd at startup to verify it exists
                                   # defaults to "--version" if omitted
```

### Template placeholders

| Placeholder | Expands to |
|-------------|-----------|
| `{{source}}` | The source filename (basename only) |
| `{{artifact}}` | The artifact filename (basename only) |
| `{{flags}}` | Each client-supplied flag as a separate argument |

---

## The Dockerfile line

Add the runtime to the `runtime` stage:

```dockerfile
RUN apt-get install -y --no-install-recommends <package-name>
```

For runtimes not in apt (like Rust), add a curl-based install:

```dockerfile
RUN curl --proto '=https' --tlsv1.2 -sSf https://sh.rustup.rs | \
    sh -s -- -y --default-toolchain stable --profile minimal && \
    ln -sf /root/.cargo/bin/rustc /usr/bin/rustc
```

---

## Smoke probe

After adding the language and rebuilding the image, `GET /readyz` will automatically run the smoke probe and report whether the runtime is available. `GET /info` will include the new language in its response.

---

## Example: adding Kotlin

1. Install the runtime in `Dockerfile`:
   ```dockerfile
   RUN apt-get install -y --no-install-recommends kotlin
   ```

2. Add to `languages/languages.yaml`:
   ```yaml
   - id: kotlin
     name: Kotlin
     source_filename_strategy: from_request
     artifact_filename_strategy: from_request
     build:
       cmd: /usr/bin/kotlinc
       args: ["{{source}}", "-include-runtime", "-d", "{{artifact}}.jar"]
       limits:
         wall_time_s: 30
         memory_kb: 2097152
         max_processes: 100
       flag_allowlist: []
     run:
       cmd: /usr/bin/java
       args: ["-jar", "{{artifact}}.jar"]
       limits:
         wall_time_s: 10
         memory_kb: 524288
         max_processes: 100
     smoke_probe: "-version"
   ```

3. Rebuild:
   ```bash
   make build
   ```

4. Verify:
   ```bash
   curl http://localhost:8080/readyz | jq '.languages.kotlin'
   ```

That's it. No Go code changed.
