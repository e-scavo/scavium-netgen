#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Repeated regression for intermittent 852 fixture failure ==='
go test -count=20 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestAdminCancel852CannotBeRetriedThroughCustomReason$' -timeout 300s
echo '=== Static analysis ==='
go vet ./...
echo '=== Full test suite ==='
go test -count=1 ./... -timeout 300s
echo '=== Race suite ==='
go test -race -count=1 ./... -timeout 300s
