# Language Report

## What I needed

At minimum, one interpreted language and one compiled language working end-to-end through the API.

## What I shipped

Six languages — three interpreted, three compiled — all defined in `languages.yaml`.

## The languages

### Interpreted (write → run)

| Language | Config key | What runs it | File created |
|----------|-----------|-------------|--------------|
| Python | `python` | `python3` | `code.py` |
| Bash | `bash` | `bash` | `code.sh` |
| Node.js | `node` | `node` | `code.js` |

### Compiled (write → compile → run)

| Language | Config key | Compiler | File created | Gotchas |
|----------|-----------|---------|--------------|---------|
| C | `c` | `gcc` | `code.c` | Needs `libc6-dev` for headers |
| C++ | `cpp` | `g++` | `code.cpp` | — |
| Java | `java` | `javac` | `Main.java` | Class must be named `Main` |

## What I did

- **Tested all 6 languages end-to-end** — ran curl against the Docker container, verified output.
- **Made it config-driven** — each language is just a few lines in `languages.yaml`. I moved them out of Go code so I wouldn't need to recompile to add a language.
- **Compile errors bubble up** — if `gcc` fails, the compiler's error output shows up in `stderr`. This was important for usability.
- **Timeout handling works** — I tested with an infinite Python loop. It gets killed after the deadline, returns exit code 124.

## What I didn't do

- **No stdin** — can't pass input to programs yet.
- **No multi-file** — each request is one source file.
- **No package management** — no `pip install`, no `npm install`. Just standard libraries.
- **Java class name** — I could parse the source to find the class name, but I kept it simple. You just have to use `class Main`.

## How to add a new language

1. Edit `languages.yaml`:
   ```yaml
   ruby:
     extension: ".rb"
     run: ["ruby", "{file}"]
   ```

2. Install the runtime in `Dockerfile` (both `builder` and `runtime` stages)

3. Rebuild: `make build`

That's it.

## Runtime versions

All from Debian Bookworm defaults:

| Language | Version |
|----------|---------|
| Python | 3.11.x |
| Bash | 5.2.x |
| Node.js | 18.x |
| GCC/G++ | 12.x |
| Java | OpenJDK 17 |
