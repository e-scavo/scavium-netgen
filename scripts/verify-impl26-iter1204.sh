#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter1202-1203 SIGKILL during uncommitted SQLite write ==='
go test -count=10 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestCampaign(120[23]|119[67]|118[67])'
echo '=== Race: real SIGKILL critical-write integration ==='
go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestCampaign120[23]'
echo '=== Previous lease-owner SIGKILL regressions ==='
go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestCampaign119[34]'
echo '=== Compile all packages ==='
go test -run '^$' ./...
echo '=== PASS iter1204 ==='
