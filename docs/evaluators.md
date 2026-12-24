# Evaluator scripts

`POST /v1/evaluate` runs a trusted script next to a submission, for exercises that output comparison cannot grade. Typical cases are database queries and web applications.

The script runs as root in a dedicated sandbox with `/evaluator` as the working directory and `/root` as the home directory. It can modify the file system and start servers on `127.0.0.1`. No other network is available. All changes are discarded when the script exits.

| Directory | Contents | Readable by the submission |
|---|---|---|
| `/evaluator` | Script and `evaluator_files` | No |
| `/work` | `files`; working directory of the submission | Yes, writable |

## run-submission

Submitted code must be started with `run-submission`:

```python
done = subprocess.run(
    ["run-submission", "python3", "/work/answer.py"],
    capture_output=True, text=True, timeout=10,
)
```

`run-submission`:

- runs the command as UID 65534 without capabilities, with no access to `/evaluator` or to the evaluator process
- sets the working directory to `/work` and the home directory to `/tmp`
- closes all inherited file descriptors except stdin, stdout and stderr
- replaces the stdin of the request with `/dev/null`; input from the evaluator is passed through
- kills all descendants of the command when it exits
- exits with code 125 if stdout or stderr is not redirected away from the evaluator's own output

A submission started any other way can write its own score. Importing a submission into the evaluator has the same effect.

## Requirements for scripts

- Capture stdout and stderr of `run-submission`. The check covers only the output of the main script, not of nested scripts.
- Do not pass secrets in `args` or on command lines. Command lines are readable by the submission. `evaluator_files` are not.
- Do not run interpreters with `/work` or `/tmp` as the working directory or home directory. They can load code from these directories.
- Pass an explicit environment to `run-submission` if the script's environment contains credentials.
- Treat files in `/work` as untrusted after the submission has run. They can be symbolic links to `/evaluator`.
- Stop `run-submission` with SIGTERM. SIGKILL, which Python sends on `timeout=`, does not terminate detached descendants until the evaluation ends.

## Examples

[examples/evaluators](../examples/evaluators) contains evaluators for PostgreSQL queries and Flask applications. Both use the `py3-web` toolchain in [examples/toolchains](../examples/toolchains).
