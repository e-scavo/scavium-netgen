#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
printf '%s\n' '=== Iter1170-1171 ERC20 campaign activation bypass and native compatibility ==='
go test -count=10 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestCampaign1170|TestCampaignWrites1042|TestCampaignCreation1042|TestLifecycle1163'
printf '%s\n' '=== Iter1171 campaign and authority regression ==='
go test -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run 'Test.*(Campaign|Activation|Lifecycle1163|Review116)'
printf '%s\n' '=== Iter1171 compilation ==='
go test -run '^$' -timeout=120s ./...
