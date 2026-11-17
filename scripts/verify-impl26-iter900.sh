#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter900 focused regressions ==='
go test -count=1 ./cmd/scavium-faucet/internal/store/sqlite -run 'TestRecoveryPreflight895RejectsMalformedHistoricalTimestamps|TestSignedUnresolved880CorruptPreparationBlocksAllRecoveryPaths|TestSignedRead877RejectsNonCanonicalHistoricalClaim|TestSignedNonce884RejectsDuplicateResolvedHistory|TestRecovery889FenceTransferDuringBlockedRPCFailsClosed' -timeout 300s
go test -count=1 ./cmd/scavium-faucet/internal/app -run 'TestDisabledStartupRejectsDetachedSignedJournal600|TestLiveRecoveryOrphanSignedAttempt597' -timeout 300s
echo '=== Iter900 full suite ==='
go test -count=1 ./... -timeout 900s
