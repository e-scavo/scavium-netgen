#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter916 canonical fencing expiry integrity ==='
go test -count=5 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestFence916' -timeout 900s
echo '=== Iter916 signed recovery cannot bypass corrupt fence ==='
go test -count=3 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery916' -timeout 900s
echo '=== Iter916 race regression ==='
go test -race -count=2 ./cmd/scavium-faucet/internal/store/sqlite -run '^(TestFence916|TestRecovery916)' -timeout 900s
echo '=== Iter916 inherited verification ==='
bash scripts/verify-impl26-iter915.sh
