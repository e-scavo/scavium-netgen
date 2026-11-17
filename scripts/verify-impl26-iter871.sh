#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Signed journal reconciliation fence regression (20 repetitions) ==='
go test -count=20 ./cmd/scavium-faucet/internal/store/sqlite -run 'TestPrepareSigned871RespectsReconciliationFence' -timeout 900s
echo '=== Static analysis ==='
go vet ./...
echo '=== Full suite ==='
go test -count=1 ./... -timeout 900s
echo '=== Race suite ==='
go test -race -count=1 ./... -timeout 900s
