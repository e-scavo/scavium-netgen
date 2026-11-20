#!/usr/bin/env bash
set -euo pipefail
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
printf '%s\n' '=== 1186-1187 cross-process ERC20 claim and signed journal recovery ==='
go test -count=10 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestCampaign118[67]'
printf '%s\n' '=== 1183-1184 cross-handle lifecycle regression ==='
go test -count=3 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestCampaign118[34]'
printf '%s\n' '=== compile all Go packages ==='
go test -run '^$' -timeout=180s ./...
