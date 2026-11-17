#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter865 legacy dequeue schedule precision ==='
go test -count=30 ./cmd/scavium-faucet/internal/store/sqlite -run 'TestLegacyDequeueSchedule865' -timeout 900s
echo '=== Static analysis ==='
go vet ./...
echo '=== Full suite ==='
go test -count=1 ./... -timeout 900s
echo '=== Race suite ==='
go test -race -count=1 ./... -timeout 900s
