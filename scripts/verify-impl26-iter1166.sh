#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
: "${GOMODCACHE:=${HOME}/.cache/scavium-go-mod}"
export GOMODCACHE
printf '%s\n' '=== Iter1163-1165 complete registration lifecycle ==='
go test -count=10 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestLifecycle116(3|4|5)'
printf '%s\n' '=== Race: review and activation lifecycle ==='
go test -race -count=2 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^(TestLifecycle116(3|4|5)|TestRevalidateAndEnableCampaignRequiresEnabledToken)$'
printf '%s\n' '=== Cross-package compile ==='
go test -run '^$' -timeout=180s ./...
printf '%s\n' '=== PASS iter1166 ==='
