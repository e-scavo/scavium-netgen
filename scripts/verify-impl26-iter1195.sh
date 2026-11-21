#!/usr/bin/env bash
set -euo pipefail
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
: "${GOMODCACHE:=${HOME}/.cache/scavium-go-mod}"
export GOMODCACHE
PKG=./cmd/scavium-faucet/internal/store/sqlite
printf '%s\n' '=== Iter1193-1194 killed lease-owner campaign recovery ==='
go test -count=5 -timeout=180s "$PKG" -run '^TestCampaign119(3Authorized|4Pending)'
printf '%s\n' '=== Earlier multiprocess campaign regressions ==='
go test -count=2 -timeout=180s "$PKG" -run '^TestCampaign118(6Authorized|7Pending|9Killed)'
printf '%s\n' '=== Compile all packages ==='
go test -run '^$' -timeout=180s ./...
printf '%s\n' '=== Iter1195 PASS ==='
