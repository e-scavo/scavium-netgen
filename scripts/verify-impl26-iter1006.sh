#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go test -count=3 -timeout 240s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestFence100[56]|TestReconciliationFence794|TestReconciliationFence255'
go test -race -count=1 -timeout 900s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestFence100[56]'
