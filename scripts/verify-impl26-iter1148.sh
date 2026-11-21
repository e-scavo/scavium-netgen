#!/usr/bin/env bash
set -euo pipefail
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
: "${GOMODCACHE:=${HOME}/.cache/scavium-go-mod}"
export GOMODCACHE
printf '%s\n' '=== Independent-process operator contention and heartbeat ==='
go test -count=3 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestFence114[4567]'
printf '%s\n' '=== Previous process and concurrent connection recovery ==='
go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestFence(1137|1138|1139|1140|1141|1142|1133|1134|1135)'
printf '%s\n' '=== Focused race detection ==='
go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestFence114[4567]'
printf '%s\n' '=== Core packages ==='
go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/admin ./cmd/scavium-faucet/internal/abuse ./cmd/scavium-faucet/internal/captcha
printf '%s\n' '=== Cross-package compile ==='
go test -run '^$' -timeout=180s ./...
