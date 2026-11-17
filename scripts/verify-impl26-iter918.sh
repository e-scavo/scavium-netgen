#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter918 unowned fence state, reservation and canonical recovery ==='
go test -count=10 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestUnowned918' -timeout 900s
echo '=== Iter918 race and inherited fence integrity ==='
go test -race -count=3 ./cmd/scavium-faucet/internal/store/sqlite -run '^(TestUnowned918|TestReservation917|TestFence916)' -timeout 900s
echo '=== Iter918 inherited verification ==='
bash scripts/verify-impl26-iter917.sh
