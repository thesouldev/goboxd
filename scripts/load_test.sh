#!/usr/bin/env bash
# Load test script for goboxd.
# Uses 'hey' (https://github.com/rakyll/hey). Install: go install github.com/rakyll/hey@latest
# Run via: make load   (inside the tools container)
# Or directly: bash scripts/load_test.sh [base_url]

set -euo pipefail

BASE="${1:-http://goboxd:8080}"
HEY="${HEY_BIN:-hey}"

# Payload: trivial Python hello world.
PAYLOAD='{"language":"py3","source":"print(\"hello, world\")","tests":[{"stdin":"","expected_stdout":"hello, world\n"}]}'

TMPBODY=$(mktemp)
echo "$PAYLOAD" > "$TMPBODY"

run_bench() {
    local clients="$1"
    local requests="$2"
    echo ""
    echo "=== ${clients} concurrent client(s) ==="
    "$HEY" -n "$requests" -c "$clients" \
        -m POST \
        -H "Content-Type: application/json" \
        -D "$TMPBODY" \
        "${BASE}/run"
}

echo "goboxd load test — $(date)"
echo "Target: ${BASE}/run"
echo "Payload: Python 3 hello world"

run_bench 1   50
run_bench 10  200
run_bench 50  500
run_bench 100 1000

rm -f "$TMPBODY"
echo ""
echo "Done. Paste the p50/p95/p99 values into docs/benchmarks.md."
