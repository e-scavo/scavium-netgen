#!/usr/bin/env bash
set -euo pipefail
go test -count=10 -timeout 900s ./cmd/scavium-faucet/internal/store/sqlite -run '^(TestRecovery908CanonicalReplayAcrossRestarts|TestRecovery910CrossHandleFenceAndResolution)$'
go test -race -count=3 -timeout 900s ./cmd/scavium-faucet/internal/store/sqlite -run '^(TestRecovery908CanonicalReplayAcrossRestarts|TestRecovery910CrossHandleFenceAndResolution)$'
