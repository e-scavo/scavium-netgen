#!/usr/bin/env bash
set -euo pipefail
bash scripts/verify-impl26-iter955.sh
printf '%s\n' '=== Iter956-957 batch cancellation and diagnostics ==='
go test -count=20 -timeout 120s ./cmd/scavium-faucet/internal/chain -run '^TestBatch95(6|7)'
go test -race -count=3 -timeout 180s ./cmd/scavium-faucet/internal/chain -run '^TestBatch95(6|7)'
go test -count=1 -timeout 180s ./cmd/scavium-faucet/internal/chain
go vet ./cmd/scavium-faucet/internal/chain
