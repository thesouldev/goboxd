# Evaluator scripts

`POST /v1/evaluate` runs a trusted script next to a submission, for exercises that output comparison cannot grade. Typical cases are database queries and web applications.

The script runs as root in a dedicated sandbox with `/evaluator` as the working directory and `/root` as the home directory. It can modify the file system and start servers on `127.0.0.1`. No other network is available. All changes are discarded when the script exits.

| Directory | Contents | Readable by the submission |
|---|---|---|
| `/evaluator` | Script and `evaluator_files` | No |
| `/work` | `files`; working directory of the submission | Yes, writable |
