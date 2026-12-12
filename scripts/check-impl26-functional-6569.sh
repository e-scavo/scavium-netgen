#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
timeout="${GO_TEST_TIMEOUT:-180s}"
passes="${FOCUSED_PASSES:-2}"
[[ "$passes" =~ ^[12]$ ]] || { echo "FOCUSED_PASSES must be 1 or 2" >&2; exit 2; }
for ((pass=1;pass<=passes;pass++)); do
 echo "=== focal 6569 pass $pass ==="
 go test -count=1 -v -timeout="$timeout" -run '^(TestIter6569|TestIter6562|TestIter6566SQLite|TestIter6568|TestVerifiedRegistrationChallengeRollbackAndReplayIter47|TestIter6561PilotCreateDisabledAndAtomicAudit)' ./cmd/scavium-faucet/internal/store/sqlite
 go test -count=1 -v -timeout="$timeout" -run '^(TestIter6569|TestIter6564|TestIter6566|TestIter6567Admission|TestIter6568)' ./cmd/scavium-faucet/internal/httpapi
 go test -count=1 -v -timeout="$timeout" -run '^(TestAdmin5305|TestRole5300|TestRole5129|TestAdmin5314)' ./cmd/scavium-faucet/internal/admin
done
make check-canonicality
go build -o /dev/null ./cmd/scavium-faucet
go build -o /dev/null ./cmd/scavium-faucet/maintenance/accounting-reconcile
