"""Evaluates /work/query.sql against the result of a reference query."""
import json
import os
import subprocess
import sys

if "PGPORT" not in os.environ:
    # Re-execute with a temporary PostgreSQL cluster. pg_virtualenv writes
    # status messages to stdout, so only the JSON result is forwarded.
    done = subprocess.run(["pg_virtualenv", sys.executable, __file__], stdout=subprocess.PIPE, text=True)
    print(*[line for line in done.stdout.splitlines() if line.startswith("{")], sep="\n")
    sys.exit(done.returncode)


def psql(*args):
    done = subprocess.run(["psql", "-v", "ON_ERROR_STOP=1", "-qtA", *args], capture_output=True, text=True, check=True)
    return done.stdout


psql("-f", "/evaluator/schema.sql")
psql("-c", "CREATE ROLE student LOGIN PASSWORD 'student'; GRANT SELECT ON ALL TABLES IN SCHEMA public TO student")
expected = psql("-f", "/evaluator/answer.sql")

# Query files can contain shell commands, so psql runs unprivileged.
submission = subprocess.run(
    ["run-submission", "psql", "-X", "-v", "ON_ERROR_STOP=1", "-qtA", "-f", "/work/query.sql"],
    capture_output=True, text=True, timeout=10,
    env={
        "PATH": os.environ["PATH"], "PGHOST": os.environ["PGHOST"], "PGPORT": os.environ["PGPORT"],
        "PGDATABASE": os.environ["PGDATABASE"], "PGUSER": "student", "PGPASSWORD": "student",
    },
)
passed = submission.returncode == 0 and submission.stdout == expected
print(json.dumps({"score": 100 if passed else 0, "error": submission.stderr[:500]}))
