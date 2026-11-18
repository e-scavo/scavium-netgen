#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go test -count=10 -timeout 90s ./cmd/scavium-faucet/internal/store/sqlite -run "TestActivationEvidence983"
