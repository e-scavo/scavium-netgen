#!/usr/bin/env bash
set -euo pipefail
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
printf '%s\n' '=== 1178 verified ERC20 campaign -> claim -> exclusive payout reservation ==='
go test -count=10 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestCampaign117(5|6|8)'
printf '%s\n' '=== 1178 cross-handle payout race ==='
go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestCampaign1178'
printf '%s\n' '=== all package compilation ==='
go test -run '^$' -timeout=180s ./...
