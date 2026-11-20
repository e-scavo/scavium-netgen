#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter1205-1208 stale fenced critical reconciliation after SIGKILL ==='
go test -count=10 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestCampaign120[5-8]'
echo '=== Race selected stale fencing ==='
go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestCampaign120[5-8]'
echo '=== Prior SIGKILL critical-write regression ==='
go test -count=2 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestCampaign120[23]'
echo '=== Compile all Go packages ==='
go test -run '^$' ./...
echo '=== PASS iter1209 ==='
