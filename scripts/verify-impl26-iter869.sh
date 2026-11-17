#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Legacy queue integrity, recipient and scheduling regressions (30 repetitions) ==='
go test -count=30 ./cmd/scavium-faucet/internal/store/sqlite -run 'Test(LegacyDequeue869|ClaimRecipientIntegrity868|LegacyDequeue867|LegacyDequeue866|LegacyDequeueSchedule865)' -timeout 900s
echo '=== Static analysis ==='
go vet ./...
echo '=== Full suite ==='
go test -count=1 ./... -timeout 900s
echo '=== Race suite ==='
go test -race -count=1 ./... -timeout 900s
