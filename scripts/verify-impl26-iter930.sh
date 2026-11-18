#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
PKG=./cmd/scavium-faucet/internal/store/sqlite
PATTERN='^(TestRenewingBatch352SurvivesSlowReceipt|TestRecovery905RestartedUnknownReorgAndCanonicalResolution|TestRecovery913RestartedRPCUncertaintyThenCanonical|TestRecovery894PreflightAcrossPhysicalRestartsAndAmbiguousRPC)$'
echo '=== Iter930 targeted recovery and renewal regression (3 repetitions) ==='
go test -count=3 -run "$PATTERN" "$PKG" -timeout 900s
echo '=== Iter930 targeted race regression ==='
go test -race -count=1 -run "$PATTERN" "$PKG" -timeout 900s
echo '=== Iter930 full suite ==='
go test -count=1 ./... -timeout 900s
