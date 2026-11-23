#!/usr/bin/env bash
set -euo pipefail
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
pkg=./cmd/scavium-faucet/internal/store/sqlite
pattern='^(TestAck2110|TestAck2108|TestAck2106)'
go test -count=1 -timeout=120s "$pkg" -run "$pattern"
go test -race -count=1 -timeout=120s "$pkg" -run "$pattern"
