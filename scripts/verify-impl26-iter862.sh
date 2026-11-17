#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== SQLite URI fragment isolation regression ==='
go test -count=20 ./cmd/scavium-faucet/internal/store/sqlite -run '^(TestSQLiteDSN862ReservedFragmentKeepsIndependentDatabases|TestAdminCancel852CannotBeRetriedThroughCustomReason)$' -timeout 300s
echo '=== Static analysis ==='
go vet ./...
echo '=== Full suite ==='
go test -count=1 ./... -timeout 300s
echo '=== Race suite ==='
go test -race -count=1 ./... -timeout 300s
