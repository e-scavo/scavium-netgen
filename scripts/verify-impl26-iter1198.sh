#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter1196-1198 critical SQLite crash in authorized ERC20 payout lifecycle ==='
go test -count=10 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestCampaign119[67]'
echo '=== Focused race ==='
go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestCampaign119[67]'
echo '=== Historical multi-process campaign recovery ==='
go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestCampaign(1186Authorized|1187Pending|1193Authorized|1194Pending)'
echo '=== All Go packages compile ==='
go test -run '^$' ./...
echo '=== PASS iter1198 ==='
