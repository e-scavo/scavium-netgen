#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter927 duplicate journal and BLOB historical payout protection ==='
go test -count=10 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestResolution927' -timeout 900s
echo '=== Iter927 race regression ==='
go test -race -count=3 ./cmd/scavium-faucet/internal/store/sqlite -run '^(TestResolution927|TestResolution926|TestResolveConfirmedSignedAttemptAtomicAndFailClosed)' -timeout 900s
echo '=== Iter927 inherited verification ==='
bash scripts/verify-impl26-iter926.sh
