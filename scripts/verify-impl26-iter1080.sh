#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go test -count=3 -timeout=300s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestFence107(4|5|6|7|8)|TestFence1079|TestFence1080'
