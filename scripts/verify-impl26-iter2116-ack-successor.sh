#!/usr/bin/env bash
set -euo pipefail
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
printf 'SQLite Ack successor and replay, normal and race\n'
go test -count=3 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestAck211(2|3|5)'
go test -race -count=3 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestAck211(2|3|5)'
printf 'chain and faucet regressions\n'
go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/faucet
