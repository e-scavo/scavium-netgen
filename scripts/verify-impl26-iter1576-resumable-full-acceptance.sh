#!/usr/bin/env bash
# Impl26/1576: resumable normal/race acceptance, followed by independent
# process-boundary verification. A partial normal/race run is never PASS.
set -euo pipefail
cd "$(dirname "$0")/.."
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
logdir="${SCAVIUM_ACCEPTANCE_LOGDIR:-/tmp/scavium-impl26-iter1576}"
mkdir -p "$logdir"
# An earlier PASS must never survive a subsequent incomplete run.
# Guard the entire acceptance, not just each package-mode directory.
exec 8>"$logdir/acceptance.lock"
if ! flock -n 8; then
  echo "FAIL acceptance already running: $logdir" >&2
  exit 1
fi
# Remove stale success only after acquiring exclusive ownership.
rm -f "$logdir/acceptance.pass"
initial_snapshot=$(python3 scripts/verify-impl26-iter1580-acceptance-snapshot.py)
python3 scripts/verify-impl26-iter1459-contract-inventory-test.py
python3 scripts/verify-impl26-iter1458-contract-inventory.py --output "$logdir/phasex-contract-ledger.json"
python3 scripts/verify-impl26-iter1462-contract-evidence-test.py
python3 scripts/verify-impl26-iter1461-contract-evidence.py --output "$logdir/phasex-x7-offline-evidence.json"
export SCAVIUM_RESUMABLE_LOGDIR="$logdir/packages"
bash scripts/verify-impl26-iter1569-resumable-go-tests.sh normal
bash scripts/verify-impl26-iter1569-resumable-go-tests.sh race
# Do not create a final PASS marker until every transversal has succeeded.
SCAVIUM_ACCEPTANCE_LOGDIR="$logdir/transversal" bash scripts/verify-impl26-iter1377-transversal.sh
SCAVIUM_ACCEPTANCE_LOGDIR="$logdir/multiprocess" bash scripts/verify-impl26-iter1339-multiprocess.sh
SCAVIUM_ACCEPTANCE_LOGDIR="$logdir/owner" bash scripts/verify-impl26-iter1378-owner-commit.sh
# Package evidence can be valid while transversal stages ran on changed source.
# Reject any such mixed-version acceptance, including changed package inventory.
final_snapshot=$(python3 scripts/verify-impl26-iter1580-acceptance-snapshot.py)
if [ "$initial_snapshot" != "$final_snapshot" ]; then
  echo 'FAIL: source, Go environment, or package inventory changed during full acceptance' >&2
  exit 1
fi
printf 'PASS complete offline acceptance: %s\n' "$logdir" | tee "$logdir/acceptance.pass"
