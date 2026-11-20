#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go test -count=3 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestResolution(1097|1098|1099|1100)'
go test -count=1 -timeout=150s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestResolution|TestSignedResolution|TestResolveConfirmed'
go test -race -count=1 -timeout=150s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestResolution(1097|1098|1099|1100)'
