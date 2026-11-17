#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== SQLite URI and admin cancellation isolation (30 repetitions) ==='
go test -count=30 -run 'TestSQLiteURI864SubtestIsolation|TestSQLiteDSN863PreservesLegacyFormatAndEscapesReservedPath|TestAdminCancel852CannotBeRetriedThroughCustomReason|TestSQLiteDSNAppendsBasePragmasAfterCustomQuery' ./cmd/scavium-faucet/internal/store/sqlite -timeout 300s
echo '=== Static analysis ==='
go vet ./...
echo '=== Full suite ==='
go test -count=1 ./... -timeout 600s
echo '=== Race suite ==='
go test -race -count=1 ./... -timeout 900s
