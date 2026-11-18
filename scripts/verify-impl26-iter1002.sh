#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=auto
go test -count=10 -timeout 900s ./cmd/scavium-faucet/internal/store/sqlite -run '^(TestRecovery906InsufficientDepthSurvivesPhysicalRestart|TestRecovery888AmbiguousRPCAcrossTwoPhysicalRestarts|TestRecovery908CanonicalReplayAcrossRestarts|TestRecovery910CrossHandleFenceAndResolution)$'
go test -race -count=5 -timeout 900s ./cmd/scavium-faucet/internal/store/sqlite -run '^(TestRecovery906InsufficientDepthSurvivesPhysicalRestart|TestRecovery888AmbiguousRPCAcrossTwoPhysicalRestarts|TestRecovery908CanonicalReplayAcrossRestarts|TestRecovery910CrossHandleFenceAndResolution)$'
