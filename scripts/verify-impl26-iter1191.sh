#!/usr/bin/env bash
set -euo pipefail
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
: "${GOMODCACHE:=${HOME}/.cache/scavium-go-mod}"
export GOMODCACHE
PKG=./cmd/scavium-faucet/internal/store/sqlite
printf '%s\n' '=== Iter1189-1190 OS-process SIGKILL/restart (10 repetitions) ==='
go test -count=10 -timeout=180s "$PKG" -run '^TestCampaign(1186|1187|1189|1190)'
printf '%s\n' '=== Iter1189-1190 race (1 repetition) ==='
go test -race -count=1 -timeout=180s "$PKG" -run '^TestCampaign(1189|1190)'
printf '%s\n' '=== Compile all Go packages ==='
go test -run '^$' -timeout=180s ./...
printf '%s\n' '=== Iter1191 PASS ==='
