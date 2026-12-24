# Toolchains

Each language is defined by one directory in `toolchains/`. No other file refers to a specific language.

```
toolchains/lua/
  install.sh      installs the toolchain at image build time
  language.yaml   compile and run commands, default limits
  testdata/       sample programs for the integration tests
```

## language.yaml

```yaml
name: C
source: main.c
version: [gcc, --version]
compile:
  command: [gcc, -O2, -o, main, "{source}", "{args}", -lm]
  limits:
    time_ms: 5000
    memory_mb: 512
run:
  command: [./main, "{args}"]
```

| Field | Meaning |
|---|---|
| `source` | Default source file name |
| `version` | Command that prints the version. Executed at startup; failure stops the server |
| `compile` | Compile step; omitted for interpreted languages |
| `limits` | Default limits of the step. Fallbacks: 5000 ms, 256 MB, 64 processes, 256 KB |
| `memory_exit_code` | Exit code of the language runtime on heap exhaustion, reported as `memory_limit` |

Commands are executed without a shell. Supported placeholders:

| Placeholder | Value |
|---|---|
| `{source}` | Source file name |
| `{name}` | Source file name without extension |
| `{args}` | Arguments from the request, one entry each |
| `{memory_mb}` | Memory limit in MB |
| `{heap_mb}` | 75% of the memory limit, for runtimes with a managed heap |

## install.sh

Executed as root on Debian during the image build.

| Function | Purpose |
|---|---|
| `apt_install PACKAGE...` | Installs Debian packages |
| `fetch URL SHA256 FILE` | Downloads a file and verifies its checksum |
| `by_arch AMD64 ARM64` | Prints the value for the build architecture |

Compiler caches must be created here, because sandboxes have no persistent storage. `toolchains/go` is an example.

## testdata

| Program | Required behaviour |
|---|---|
| `echo` | Reads a name from stdin and prints `hello <name>` |
| `broken` | Fails to compile, or fails at run time if there is no compile step |
| `loop` | Runs forever |
| `memory` | Allocates memory without limit |

`make integration` runs all four programs for every installed language.

## Selecting toolchains

```sh
make build LANGUAGES="c py3"
```

Toolchains from another directory are added with a named build context:

```sh
docker build --build-context extra-toolchains=./my-toolchains -t goboxd .
```
