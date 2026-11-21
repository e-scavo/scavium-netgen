#!/usr/bin/env bash
set -euo pipefail
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
: "${GOMODCACHE:=${HOME}/.cache/scavium-go-mod}"
export GOMODCACHE
printf '%s\n' '=== Iter1140-1142 cancellation, lease expiry and successful ignored-cancellation RPC ==='
go test -count=3 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestFence(1137|1138|1139|1140|1141|1142)'
printf '%s\n' '=== Focused race regression ==='
go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestFence114[012]'
printf '%s\n' '=== Core chain/admin suites ==='
go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/admin ./cmd/scavium-faucet/internal/abuse ./cmd/scavium-faucet/internal/captcha
