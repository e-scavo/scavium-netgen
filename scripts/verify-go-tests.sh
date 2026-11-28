
#!/usr/bin/env bash

set -Eeuo pipefail

# ============================================================
# Generic Go Test Verification
# ============================================================
#
# Usage:
#   bash scripts/verify-go-tests.sh impl26.2404 ./...
#
# Optional environment variables:
#   TEST_TIMEOUT=300s
#   GLOBAL_TIMEOUT=1800s
#   RACE_TIMEOUT=3600s
#   LOG_ROOT=logs
#
# Exit codes:
#   0 = All validation stages passed
#   1 = One or more validation stages failed
#   2 = Configuration or environment error
# ============================================================

IMPLEMENTATION="${1:-}"
TARGET="${2:-./...}"

TEST_TIMEOUT="${TEST_TIMEOUT:-300s}"
GLOBAL_TIMEOUT="${GLOBAL_TIMEOUT:-1800s}"
RACE_TIMEOUT="${RACE_TIMEOUT:-3600s}"

LOG_ROOT="${LOG_ROOT:-logs}"

if [[ -z "$IMPLEMENTATION" ]]; then
    echo "Usage: $0 <implementation> [package-pattern]"
    exit 2
fi

if [[ ! "$IMPLEMENTATION" =~ ^[a-zA-Z0-9][a-zA-Z0-9._-]*$ ]]; then
    echo "Invalid implementation identifier"
    exit 2
fi

for cmd in go python3 zip tee; do
    if ! command -v "$cmd" >/dev/null 2>&1; then
        echo "Required command not found: $cmd"
        exit 2
    fi
done

LOG_DIR="$LOG_ROOT/$IMPLEMENTATION"
ZIP_FILE="$LOG_ROOT/$IMPLEMENTATION.zip"

# Never overwrite a previous validation.
if [[ -e "$LOG_DIR" || -e "$ZIP_FILE" ]]; then
    SUFFIX="$(date -u +%Y%m%dT%H%M%SZ)-$$"
    LOG_DIR="${LOG_DIR}-${SUFFIX}"
    ZIP_FILE="${LOG_DIR}.zip"
fi

mkdir -p "$LOG_DIR/individual"
mkdir -p "$LOG_DIR/global"

LOG_DIR="$(cd "$LOG_DIR" && pwd)"
ZIP_FILE="$(cd "$(dirname "$ZIP_FILE")" && pwd)/$(basename "$ZIP_FILE")"

START_TIME="$(date +%s)"

RESULTS="$LOG_DIR/results.jsonl"

touch "$RESULTS"

# Centralized console and execution log.
exec > >(tee -a "$LOG_DIR/execution.log") 2>&1

echo "=================================================="
echo "GO TEST VERIFICATION"
echo "Implementation : $IMPLEMENTATION"
echo "Target         : $TARGET"
echo "Started        : $(date -u)"
echo "Log directory  : $LOG_DIR"
echo "=================================================="

# ------------------------------------------------------------
# Stage 1: Environment
# ------------------------------------------------------------

{
    echo "Date: $(date -u)"
    echo "Directory: $(pwd)"
    echo
    go version
    echo
    go env -json \
        GOOS GOARCH GOVERSION GOROOT GOPATH \
        GOMOD GOMODCACHE GOTOOLCHAIN CGO_ENABLED GOFLAGS
} > "$LOG_DIR/environment.log" 2>&1

cat "$LOG_DIR/environment.log"

# ------------------------------------------------------------
# Helper: Execute and register a validation.
# ------------------------------------------------------------

run_test() {
    local stage="$1"
    local package="$2"
    local test_name="$3"
    local logfile="$4"

    shift 4

    local started
    local elapsed
    local rc

    started="$(date +%s)"

    echo
    echo "--------------------------------------------------"
    echo "Stage   : $stage"
    echo "Package : $package"
    echo "Test    : $test_name"
    printf 'Command :'
    printf ' %q' "$@"
    printf '\n'
    echo "--------------------------------------------------"

    if "$@" 2>&1 | tee "$logfile"; then
        rc=0
    else
        rc=$?
    fi

    elapsed="$(( $(date +%s) - started ))"

    python3 - \
        "$RESULTS" \
        "$stage" \
        "$package" \
        "$test_name" \
        "$logfile" \
        "$rc" \
        "$elapsed" <<'PY'
import json
import sys
from datetime import datetime, timezone

path, stage, package, test, log, rc, elapsed = sys.argv[1:]

rc = int(rc)

result = {
    "stage": stage,
    "package": package,
    "test": test,
    "status": "PASS" if rc == 0 else "FAIL",
    "exit_code": rc,
    "duration_seconds": int(elapsed),
    "log": log,
    "timestamp": datetime.now(timezone.utc).isoformat()
}

with open(path, "a", encoding="utf-8") as f:
    f.write(json.dumps(result) + "\n")
PY

    if [[ "$rc" -eq 0 ]]; then
        echo "RESULT: PASS (${elapsed}s)"
    else
        echo "RESULT: FAIL (${elapsed}s, exit=$rc)"
    fi

    # Continue even when a test fails.
    return 0
}

# ------------------------------------------------------------
# Stage 2: Discover Go packages.
# ------------------------------------------------------------

echo
echo "Discovering Go packages..."

run_test \
    "package-discovery" \
    "$TARGET" \
    "go-list" \
    "$LOG_DIR/packages.raw" \
    go list -json "$TARGET"

# Convert Go's consecutive JSON objects into a JSON array.

python3 - \
    "$LOG_DIR/packages.raw" \
    "$LOG_DIR/packages.json" <<'PY'
import json
import sys

source, destination = sys.argv[1:]

with open(source, encoding="utf-8") as f:
    data = f.read()

decoder = json.JSONDecoder()
packages = []
position = 0

while position < len(data):
    while position < len(data) and data[position].isspace():
        position += 1

    if position >= len(data):
        break

    try:
        obj, position = decoder.raw_decode(data, position)
    except json.JSONDecodeError:
        break

    if isinstance(obj, dict) and "ImportPath" in obj:
        packages.append({
            "package": obj["ImportPath"],
            "directory": obj.get("Dir", ""),
            "test_files": obj.get("TestGoFiles", []),
            "external_test_files": obj.get("XTestGoFiles", [])
        })

with open(destination, "w", encoding="utf-8") as f:
    json.dump(packages, f, indent=2)
PY

# ------------------------------------------------------------
# Stage 3: Discover executable tests.
# ------------------------------------------------------------

echo
echo "Discovering executable tests..."

python3 - \
    "$LOG_DIR/packages.json" \
    "$LOG_DIR/inventory.json" \
    "$LOG_DIR/discovery.log" \
    "$RESULTS" \
    "$TEST_TIMEOUT" <<'PY'
import json
import re
import subprocess
import sys
import time
from datetime import datetime, timezone

packages_path, inventory_path, log_path, results_path, timeout = sys.argv[1:]

with open(packages_path, encoding="utf-8") as f:
    packages = json.load(f)

inventory = []
discovery_errors = []
test_id = 0

with open(log_path, "w", encoding="utf-8") as log:

    for package in packages:

        if not (
            package["test_files"]
            or package["external_test_files"]
        ):
            continue

        name = package["package"]

        command = [
            "go", "test",
            "-count=1",
            "-timeout=" + timeout,
            "-list", "^(Test|Example|Fuzz)",
            name
        ]

        print("Discovering:", name, flush=True)

        started = time.monotonic()

        process = subprocess.run(
            command,
            stdout=subprocess.PIPE,
            stderr=subprocess.STDOUT,
            text=True,
            errors="replace"
        )

        log.write("\n" + "=" * 60 + "\n")
        log.write(name + "\n")
        log.write(process.stdout + "\n")

        result = {
            "stage": "test-discovery",
            "package": name,
            "test": "go-test-list",
            "status": "PASS" if process.returncode == 0 else "FAIL",
            "exit_code": process.returncode,
            "duration_seconds": round(time.monotonic() - started, 3),
            "log": log_path,
            "timestamp": datetime.now(timezone.utc).isoformat()
        }

        with open(results_path, "a", encoding="utf-8") as f:
            f.write(json.dumps(result) + "\n")

        if process.returncode != 0:
            discovery_errors.append(name)
            continue

        for line in process.stdout.splitlines():
            line = line.strip()

            if not re.fullmatch(
                r"(Test|Example|Fuzz)\w*", line
            ):
                continue

            test_id += 1

            inventory.append({
                "id": test_id,
                "package": name,
                "test": line,
                "type": (
                    "fuzz-seed" if line.startswith("Fuzz")
                    else "example" if line.startswith("Example")
                    else "test"
                ),
                "package_directory": package["directory"],
                "package_test_files": (
                    package["test_files"]
                    + package["external_test_files"]
                )
            })

with open(inventory_path, "w", encoding="utf-8") as f:
    json.dump({
        "total_tests": len(inventory),
        "discovery_errors": discovery_errors,
        "tests": inventory
    }, f, indent=2)

print("Discovered tests:", len(inventory))
print("Discovery errors:", len(discovery_errors))
PY

# ------------------------------------------------------------
# Stage 4: Execute each test sequentially.
# ------------------------------------------------------------

TOTAL_TESTS="$(python3 -c \
    'import json,sys; print(json.load(open(sys.argv[1]))["total_tests"])' \
    "$LOG_DIR/inventory.json")"

echo
echo "Executing $TOTAL_TESTS individual tests..."

while IFS=$'\t' read -r id package test_name; do

    printf -v file_id '%06d' "$id"

    echo
    echo "Progress: $id / $TOTAL_TESTS"

    run_test \
        "individual" \
        "$package" \
        "$test_name" \
        "$LOG_DIR/individual/${file_id}_${test_name}.log" \
        go test \
            -v \
            -count=1 \
            -timeout="$TEST_TIMEOUT" \
            -run="^${test_name}$" \
            "$package"

done < <(
    python3 - "$LOG_DIR/inventory.json" <<'PY'
import json
import sys

with open(sys.argv[1], encoding="utf-8") as f:
    inventory = json.load(f)

for test in inventory["tests"]:
    print(
        test["id"],
        test["package"],
        test["test"],
        sep="\t"
    )
PY
)

# ------------------------------------------------------------
# Stage 5: Complete test suite.
# ------------------------------------------------------------

run_test \
    "global" \
    "$TARGET" \
    "go-test" \
    "$LOG_DIR/global/go-test.log" \
    go test \
        -v \
        -count=1 \
        -timeout="$GLOBAL_TIMEOUT" \
        "$TARGET"

# ------------------------------------------------------------
# Stage 6: Race detector.
# ------------------------------------------------------------

run_test \
    "race" \
    "$TARGET" \
    "go-test-race" \
    "$LOG_DIR/global/go-test-race.log" \
    go test \
        -race \
        -v \
        -count=1 \
        -timeout="$RACE_TIMEOUT" \
        "$TARGET"

# ------------------------------------------------------------
# Stage 7: Final summary.
# ------------------------------------------------------------

ELAPSED="$(( $(date +%s) - START_TIME ))"

python3 - \
    "$RESULTS" \
    "$LOG_DIR/inventory.json" \
    "$LOG_DIR/summary.json" \
    "$IMPLEMENTATION" \
    "$TARGET" \
    "$ELAPSED" <<'PY'
import json
import sys
from collections import Counter

results_path, inventory_path, summary_path, impl, target, elapsed = sys.argv[1:]

with open(results_path, encoding="utf-8") as f:
    results = [json.loads(line) for line in f if line.strip()]

with open(inventory_path, encoding="utf-8") as f:
    inventory = json.load(f)

individual = [
    r for r in results
    if r["stage"] == "individual"
]

failed = [
    r for r in results
    if r["status"] == "FAIL"
]

counts = Counter(r["status"] for r in individual)

complete = len(individual) == inventory["total_tests"]

summary = {
    "implementation": impl,
    "target": target,
    "status": "PASS" if not failed and complete else "FAIL",
    "duration_seconds": int(elapsed),
    "individual_tests": {
        "discovered": inventory["total_tests"],
        "executed": len(individual),
        "passed": counts["PASS"],
        "failed": counts["FAIL"],
        "complete": complete
    },
    "global_tests": [
        r for r in results
        if r["stage"] in ("global", "race")
    ],
    "failed_validations": failed
}

with open(summary_path, "w", encoding="utf-8") as f:
    json.dump(summary, f, indent=2)

print(json.dumps(summary, indent=2))
PY

FINAL_STATUS="$(python3 -c \
    'import json,sys; print(json.load(open(sys.argv[1]))["status"])' \
    "$LOG_DIR/summary.json")"

echo
echo "=================================================="
echo "FINAL STATUS : $FINAL_STATUS"
echo "Duration     : ${ELAPSED}s"
echo "ZIP          : $ZIP_FILE"
echo "=================================================="

# Create the archive after the centralized log has been flushed.
# This marker allows tee to confirm receipt of the final output.

MARKER="VERIFICATION_COMPLETE_$$"

echo "$MARKER"

for ((i=0; i<100; i++)); do
    if grep -Fxq "$MARKER" "$LOG_DIR/execution.log"; then
        break
    fi
    sleep 0.1
done

(
    cd "$(dirname "$LOG_DIR")"
    zip -q -r "$ZIP_FILE" "$(basename "$LOG_DIR")"
)

if [[ "$FINAL_STATUS" != "PASS" ]]; then
    exit 1
fi

exit 0
