#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter915 Unicode owner spoofing and SQLite corruption ==='
go test -count=5 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestFence915' -timeout 900s
echo '=== Iter915 canonical recovery blocked by forged Unicode lease ==='
go test -count=3 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery915' -timeout 900s
echo '=== Iter915 race checks ==='
go test -race -count=2 ./cmd/scavium-faucet/internal/store/sqlite -run '^(TestFence915|TestRecovery915)' -timeout 900s
echo '=== Iter915 inherited verification ==='
bash scripts/verify-impl26-iter914.sh
