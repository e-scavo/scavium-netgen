#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== DSN contract and SQLite isolation (20 repetitions) ==='
go test -count=20 ./cmd/scavium-faucet/internal/store/sqlite -run '^(TestSQLiteDSNAppendsBasePragmasAfterCustomQuery|TestSQLiteDSN863PreservesLegacyFormatAndEscapesReservedPath|TestSQLiteDSN862ReservedFragmentKeepsIndependentDatabases|TestAdminCancel852CannotBeRetriedThroughCustomReason)$' -timeout 900s
echo '=== Static analysis ==='
go vet ./...
echo '=== Full suite ==='
go test -count=1 ./... -timeout 900s
echo '=== Race suite ==='
go test -race -count=1 ./... -timeout 900s
