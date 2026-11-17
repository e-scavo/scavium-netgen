#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Historical signed journal integrity (20 repetitions, including zero-sender historical corruption) ==='
go test -count=20 ./cmd/scavium-faucet/internal/store/sqlite -run 'TestPrepareSigned(870|871|872|873|875)' -timeout 900s
echo '=== Static analysis ==='
go vet ./...
echo '=== Full suite ==='
go test -count=1 ./... -timeout 900s
echo '=== Race suite ==='
go test -race -count=1 ./... -timeout 900s
