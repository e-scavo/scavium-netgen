#!/usr/bin/env bash
set -euo pipefail
# Documental: verifica los tests afectados y deja la suite global para ejecución explícita.
PKG=./cmd/scavium-faucet/internal/store/sqlite
go test -count=1 -timeout 900s "$PKG" -run '^TestRecovery(888AmbiguousRPCAcrossTwoPhysicalRestarts|906InsufficientDepthSurvivesPhysicalRestart|908CanonicalReplayAcrossRestarts|909FinalityTransitionAcrossRestarts|910CrossHandleFenceAndResolution)$'
go test -race -count=1 -timeout 900s "$PKG" -run '^TestRecovery(888AmbiguousRPCAcrossTwoPhysicalRestarts|906InsufficientDepthSurvivesPhysicalRestart|908CanonicalReplayAcrossRestarts|909FinalityTransitionAcrossRestarts|910CrossHandleFenceAndResolution)$'
