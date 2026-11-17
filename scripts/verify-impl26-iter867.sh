#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter867 queued inventory fail-closed regression (30 repetitions) ==='
go test -count=30 ./cmd/scavium-faucet/internal/store/sqlite -run 'TestLegacyDequeue(867|866|Schedule865)' -timeout 900s
echo '=== Static analysis ==='
go vet ./...
echo '=== Full suite ==='
go test -count=1 ./... -timeout 900s
echo '=== Race suite ==='
go test -race -count=1 ./... -timeout 900s
