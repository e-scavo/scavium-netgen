#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter899 cross-process historical chronology fail-closed ==='
go test -count=5 -race ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery899' -timeout 900s
echo '=== Iter898 cumulative verification ==='
bash scripts/verify-impl26-iter898.sh
