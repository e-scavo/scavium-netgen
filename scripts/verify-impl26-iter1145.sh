#!/usr/bin/env bash
set -euo pipefail
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
: "${GOMODCACHE:=${HOME}/.cache/scavium-go-mod}"
export GOMODCACHE
printf '%s\n' '=== Independent process lease ownership, SIGKILL, renewal and recovery ==='
go test -count=3 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestFence114[45]'
printf '%s\n' '=== Previous concurrent recovery regression ==='
go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestFence(1137|1138|1139|1140|1141|1142)'
printf '%s\n' '=== Cross-package compile ==='
go test -run '^$' -timeout=180s ./...
