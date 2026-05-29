# Language Report

> How each supported language is configured, executed, and tested.

## Overview

goboxd supports 6 languages across two execution models:

| Model | Languages | Steps |
|-------|-----------|-------|
| **Interpreted** | Python, Bash, Node.js | Write file → Run |
| **Compiled** | C, C++, Java | Write file → Compile → Run binary |

All languages share the same execution pipeline. The only difference is whether a compile step happens before running.

---

## Interpreted Languages

### Python

| Property | Value |
|----------|-------|
| Registry key | `python` |
| File extension | `.py` |
| Runtime | `python3` |
| Command | `python3 {file}` |

**How it works:** Source is written to `code.py` in a temp directory, then executed with `python3`.

**Test coverage:**
- ✅ Hello world — `print("hello world")` → stdout match
- ✅ Syntax error — `def f(` → non-zero exit, stderr populated
- ✅ Timeout — infinite `while True` loop → exit 124
- ✅ Case-insensitive — `"PYTHON"` works the same as `"python"`

**Notes:** Python 3 is the only version installed. Python 2 is not supported.

---

### Bash

| Property | Value |
|----------|-------|
| Registry key | `bash` |
| File extension | `.sh` |
| Runtime | `bash` |
| Command | `bash {file}` |

**How it works:** Source is written to `code.sh` and executed with `bash`. The file is not made executable — `bash` is invoked directly with the file as an argument.

**Test coverage:**
- ✅ Echo — `echo "hello bash"` → stdout match

**Notes:** Scripts have access to standard coreutils inside the container. There's no `#!/bin/bash` shebang needed since we call `bash` explicitly.

---

### Node.js

| Property | Value |
|----------|-------|
| Registry key | `node` |
| File extension | `.js` |
| Runtime | `node` |
| Command | `node {file}` |

**How it works:** Source is written to `code.js` and executed with `node`.

**Test coverage:**
- ✅ Verified via end-to-end smoke test (`console.log("hello node")`)

**Notes:** The version of Node.js comes from Debian Bookworm's default package (`nodejs`). No npm or package management — it's a single-file execution environment.

---

## Compiled Languages

### C

| Property | Value |
|----------|-------|
| Registry key | `c` |
| File extension | `.c` |
| Compiler | `gcc` |
| Compile command | `gcc -o {out} {file}` |
| Run command | `{out}` |

**How it works:**
1. Source is written to `code.c`
2. Compiled with `gcc -o a.out code.c`
3. If compilation fails → return compiler errors in stderr immediately
4. If compilation succeeds → run `./a.out` and capture output

**Test coverage:**
- ✅ Hello world — `printf("hello c")` → compile + run, stdout match

**Notes:** `libc6-dev` is installed in the runtime image to provide standard C headers (`stdio.h`, etc.). Without it, `#include <stdio.h>` would fail.

---

### C++

| Property | Value |
|----------|-------|
| Registry key | `cpp` |
| File extension | `.cpp` |
| Compiler | `g++` |
| Compile command | `g++ -o {out} {file}` |
| Run command | `{out}` |

**How it works:** Same pipeline as C, but uses `g++` instead of `gcc`. Source is written to `code.cpp`.

**Test coverage:**
- ✅ Verified via end-to-end smoke test (`std::cout << "hello c++"`)

**Notes:** C++ standard library is available via `g++`. The default standard version depends on the GCC version in Debian Bookworm.

---

### Java

| Property | Value |
|----------|-------|
| Registry key | `java` |
| File extension | `.java` |
| Compiler | `javac` |
| Compile command | `javac {file}` |
| Run command | `java -cp {dir} Main` |

**How it works:**
1. Source is written to `Main.java` (fixed filename — see note below)
2. Compiled with `javac Main.java` → produces `Main.class`
3. Run with `java -cp {dir} Main`

**Test coverage:**
- ✅ Verified via end-to-end smoke test (`System.out.println("hello java")`)

**Constraints:**
- ⚠️ The public class **must** be named `Main`. Java requires the filename to match the class name. Since we always write to `Main.java`, the class must be `public class Main { ... }`.
- Uses OpenJDK 17 (Debian Bookworm default via `default-jdk-headless`)

---

## Execution Details

### Temp Directory Lifecycle

```
1. os.MkdirTemp("", "goboxd-*")     → /tmp/goboxd-abc123/
2. Write source file                  → /tmp/goboxd-abc123/code.py
3. [Compile]                          → /tmp/goboxd-abc123/a.out
4. Run
5. defer os.RemoveAll(tmpDir)         → everything cleaned up
```

Each request gets its own temp directory. No collisions, no leftovers.

### Timeout Behavior

| Scenario | What happens | Exit code |
|----------|-------------|-----------|
| Program finishes in time | Normal output returned | 0 (or whatever the program returns) |
| Program exceeds timeout | Process killed via context cancellation | 124 |
| No timeout specified | Default 10-second timeout applied | — |

Exit code 124 matches the convention used by the Unix `timeout` command.

### Compilation Failure

If compilation fails (syntax error in C/C++/Java), the compile step's stderr is returned immediately — the run step is skipped. This means users get the actual compiler error messages (`gcc` output, `javac` output, etc.).

## Runtime Versions

All runtimes come from Debian Bookworm's default packages:

| Language | Package | Approximate Version |
|----------|---------|-------------------|
| Python | `python3` | 3.11.x |
| Bash | `bash` (preinstalled) | 5.2.x |
| Node.js | `nodejs` | 18.x |
| GCC/G++ | `gcc` / `g++` | 12.x |
| Java | `default-jdk-headless` | OpenJDK 17 |

These are pinned to Debian Bookworm's package versions. Upgrading the base image will update them.

## Adding a New Language

To add a language (e.g., Ruby):

1. **Add the config** in `internal/executor/executor.go`:
   ```go
   "ruby": {Extension: ".rb", Run: []string{"ruby", "{file}"}},
   ```

2. **Add the runtime** to `Dockerfile` (both `builder` and `runtime` stages):
   ```dockerfile
   RUN apt-get install -y ruby
   ```

3. **Write a test** in `internal/executor/executor_test.go`:
   ```go
   func TestExecute_RubyHello(t *testing.T) {
       skipIfMissing(t, "ruby")
       resp := Execute(context.Background(), "ruby", `puts "hello ruby"`)
       // ...
   }
   ```

4. **Update docs** — add the language to `README.md` and this report.
