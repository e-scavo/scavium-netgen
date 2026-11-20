#!/usr/bin/env bash
set -euo pipefail
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
printf '%s\n' '=== 1183-1184 authorized ERC20 claim to signed journal reconciliation ==='
go test -count=10 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestCampaign118[34]'
printf '%s\n' '=== prior cross-handle integration regressions ==='
go test -count=3 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^(TestCampaign1178|TestJournal118[01])'
printf '%s\n' '=== all packages compile ==='
go test -run '^$' -timeout=180s ./...
