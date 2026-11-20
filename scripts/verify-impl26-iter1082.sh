#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go test -count=3 -timeout=300s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestFence108(0|1|2)'
