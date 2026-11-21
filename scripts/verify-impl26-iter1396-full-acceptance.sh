#!/usr/bin/env bash
# Iter1396: full, repeatable offline acceptance, including race and subprocess
# recovery. No real EVM sends. Do not report success from partial JSON logs.
set -euo pipefail
cd "$(dirname "$0")/.."
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
logdir="${SCAVIUM_ACCEPTANCE_LOGDIR:-/tmp/scavium-impl26-iter1396}"
mkdir -p "$logdir"
# Capture the expected package set before running either suite. This prevents
# a truncated JSON stream with only successful packages being certified.
python3 scripts/verify-impl26-iter1397-acceptance-json-test.py
# Iter1460: certify the completeness of the X.1-X.7 inventory before running
# suites. Historical PASS remains pending until separately attested.
python3 scripts/verify-impl26-iter1459-contract-inventory-test.py
python3 scripts/verify-impl26-iter1458-contract-inventory.py --output "$logdir/phasex-contract-ledger.json"
# Iter1463: execute named X.7 witnesses, not merely a structural ledger.
python3 scripts/verify-impl26-iter1462-contract-evidence-test.py
python3 scripts/verify-impl26-iter1461-contract-evidence.py --output "$logdir/phasex-x7-offline-evidence.json"
go list ./... > "$logdir/expected-packages.txt"
test -s "$logdir/expected-packages.txt"
verify() {
  python3 scripts/verify-impl26-iter1397-acceptance-json.py "$1" --packages-file "$logdir/expected-packages.txt"
}
# A full package run is mandatory; a partial log is not success.
go test -json -count=1 -timeout=900s ./... > "$logdir/full.jsonl"
verify "$logdir/full.jsonl"
# Race is independent and must also finish with package PASS records.
go test -race -json -count=1 -timeout=900s ./... > "$logdir/race.jsonl"
verify "$logdir/race.jsonl"
# Explicit process-boundary tests are intentionally repeated even if present
# in the full suites; the repetitions catch timing-sensitive COMMIT failures.
SCAVIUM_ACCEPTANCE_LOGDIR="$logdir/transversal" bash scripts/verify-impl26-iter1377-transversal.sh
SCAVIUM_ACCEPTANCE_LOGDIR="$logdir/multiprocess" bash scripts/verify-impl26-iter1339-multiprocess.sh
SCAVIUM_ACCEPTANCE_LOGDIR="$logdir/owner" bash scripts/verify-impl26-iter1378-owner-commit.sh
printf 'PASS complete offline acceptance: %s\n' "$logdir"
