#!/usr/bin/env bash
set -euo pipefail
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
go test -count=3 -timeout 180s -run 'TestRenewingBatch1009|TestRenewingBatch1008|TestFencedRecovery817' ./cmd/scavium-faucet/internal/store/sqlite
