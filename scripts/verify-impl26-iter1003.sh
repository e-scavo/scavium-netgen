#!/usr/bin/env bash
set -euo pipefail
PKG=./cmd/scavium-faucet/internal/store/sqlite
go test -count=5 -timeout 900s "$PKG" -run '^TestRecovery909FinalityTransitionAcrossRestarts$'
go test -race -count=5 -timeout 900s "$PKG" -run '^TestRecovery909FinalityTransitionAcrossRestarts$'
