#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter895 recovery preflight timestamp integrity ==='
go test -count=10 -race ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecoveryPreflight895' -timeout 900s
echo '=== Iter894 cumulative verification ==='
bash scripts/verify-impl26-iter894.sh
