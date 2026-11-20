#!/usr/bin/env bash
set -euo pipefail
# Run from any directory; no absolute assistant-specific paths.
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root"
go test -count=3 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestResolution109[0-4]|TestSignedResolution765|TestResolution768'
go test -count=1 -race -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestResolution109[0-4]|TestSignedResolution765|TestResolution768'
