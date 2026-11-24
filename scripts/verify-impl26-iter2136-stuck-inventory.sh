#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
source scripts/impl26-offline-env.sh
go test -count=1 -timeout=900s ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/faucet
go test -race -count=1 -timeout=900s ./cmd/scavium-faucet/internal/chain -run 'TestWatcher213[1-5]'
