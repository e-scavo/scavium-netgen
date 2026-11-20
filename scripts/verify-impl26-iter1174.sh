#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
printf '%s\n' '=== Impl26 iter1174: ERC20 activation write boundaries ==='
go test -count=10 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestCampaign117[023]'
printf '%s\n' '=== Impl26 iter1174: cross-package compilation ==='
go test -run '^$' ./...
printf '%s\n' '=== Impl26 iter1174: PASS ==='
