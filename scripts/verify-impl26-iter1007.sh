#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go test -count=5 -timeout 600s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestFence100[567]|TestReconciliationFence795'
go test -race -count=1 -timeout 900s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestFence100[567]'
