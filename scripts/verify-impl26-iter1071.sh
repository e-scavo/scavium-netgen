#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go test -count=3 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestFence107[01]'
go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestFence1007|TestReconciliationFenceAcquireRenewRelease255'
