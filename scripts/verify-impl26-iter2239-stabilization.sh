#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
source scripts/impl26-offline-env.sh
pkg=./cmd/scavium-faucet/internal/store/sqlite
regex='^(TestReservation917|TestUnowned918|TestFence216[56]|TestFence113[789]|TestFence114[245]|TestCampaign119[34]|TestRecovery22(28|29|30|31|32|33|34))'
go test -count=1 -timeout=300s "$pkg" -run "$regex"
go test -race -count=1 -timeout=600s "$pkg" -run "$regex"
go vet "$pkg"
