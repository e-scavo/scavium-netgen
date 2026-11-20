#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go test -count=3 -timeout=240s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestFence1079ProductionResolutionAtomicOnSQLiteFault|TestFence1078ProcessCrashRollsBackPartialResolution'
