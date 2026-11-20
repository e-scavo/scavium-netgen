#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go test -count=3 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestResolution109[78]'
go test -race -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestResolution109[78]'
