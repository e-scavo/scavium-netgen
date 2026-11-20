#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter1199-1200 stale lease operations after campaign critical write crash ==='
go test -count=10 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestCampaign119[67]'
echo '=== Race focused ==='
go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestCampaign119[67]'
echo '=== Earlier campaign SIGKILL regression ==='
go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestCampaign119[34]'
echo '=== Compile all packages ==='
go test -run '^$' ./...
echo '=== PASS iter1201 ==='
