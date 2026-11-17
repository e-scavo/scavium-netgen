#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Nonce history and journal safety (20 repetitions) ==='
go test -count=20 ./cmd/scavium-faucet/internal/store/sqlite -run 'TestPrepareSigned872|TestPrepareSigned871|TestPrepareSigned870' -timeout 900s
echo '=== Static analysis ==='
go vet ./...
echo '=== Full suite ==='
go test -count=1 ./... -timeout 900s
echo '=== Race suite ==='
go test -race -count=1 ./... -timeout 900s
