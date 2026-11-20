#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
printf '%s\n' '=== Iter1177: authorized ERC20 lifecycle and stale authority regression ==='
go test -count=10 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestCampaign117[056]'
printf '%s\n' '=== Iter1177: all packages compile ==='
go test -run '^$' ./...
printf '%s\n' '=== Iter1177 PASS ==='
