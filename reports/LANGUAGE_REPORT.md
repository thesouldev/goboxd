# Language Report

## What we asked for

Support for at least one interpreted language and one compiled language, running end-to-end.

## What we got

Six languages — three interpreted, three compiled — all defined in `languages.yaml`.

## The languages

### Interpreted (write → run)

| Language | Config key | What runs it | File it creates |
|----------|-----------|-------------|-----------------|
| Python | `python` | `python3` | `code.py` |
| Bash | `bash` | `bash` | `code.sh` |
| Node.js | `node` | `node` | `code.js` |

### Compiled (write → compile → run)

| Language | Config key | Compiler | File it creates | Gotchas |
|----------|-----------|---------|-----------------|---------|
| C | `c` | `gcc` | `code.c` | Needs `libc6-dev` for headers |
| C++ | `cpp` | `g++` | `code.cpp` | — |
| Java | `java` | `javac` | `Main.java` | Class **must** be named `Main` |

## What we did

- **All 6 languages work end-to-end** — tested with curl against the running Docker container.
- **Config-driven** — each language is 3-5 lines in `languages.yaml`. No Go code changes to add one.
- **Compile errors are returned** — if `gcc` fails, you get the compiler's error output in `stderr`.
- **Timeouts work** — an infinite loop gets killed after 10 seconds (exit code 124).

## What we didn't do

- **No stdin support** — you can't pass input to programs yet.
- **No multi-file support** — each request is a single source file.
- **No package management** — no `pip install`, no `npm install`. Just the language's standard library.
- **Java's `Main` class constraint** — we could parse the source to find the class name, but we didn't. You have to use `class Main`.

## How to add a new language

1. Add it to `languages.yaml`:
   ```yaml
   ruby:
     extension: ".rb"
     run: ["ruby", "{file}"]
   ```

2. Install the runtime in `Dockerfile` (both `builder` and `runtime` stages):
   ```dockerfile
   RUN apt-get install -y ruby
   ```

3. Rebuild: `make build`

That's it. The server picks it up from the YAML file.

## Runtime versions

Everything comes from Debian Bookworm's default packages:

| Language | Version |
|----------|---------|
| Python | 3.11.x |
| Bash | 5.2.x |
| Node.js | 18.x |
| GCC/G++ | 12.x |
| Java | OpenJDK 17 |
