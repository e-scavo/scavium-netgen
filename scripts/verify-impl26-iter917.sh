#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter917 reservation gate parity and corruption (10 repetitions) ==='
go test -count=10 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestReservation917' -timeout 900s
echo '=== Iter917 race and cross-version fencing regression ==='
go test -race -count=3 ./cmd/scavium-faucet/internal/store/sqlite -run '^(TestReservation917|TestFence916|TestFencePhysicalTypesFailClosed362|TestFenceReleasedAllowsReservationGate363)' -timeout 900s
echo '=== Iter917 inherited verification ==='
bash scripts/verify-impl26-iter916.sh
