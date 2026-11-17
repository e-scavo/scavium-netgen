#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter902 repaired historical regression cases ==='
go test -count=1 ./cmd/scavium-faucet/internal/store/sqlite -run 'TestSendingRecoveryEvidenceReadOnly114|TestSendingRecoveryEvidenceResolutionBeforePreparation121|TestSendingRecoveryEvidenceCaseInsensitiveHashCollision125|TestSendingRecoveryEvidenceBlankResolvedClaimID127|TestSendingRecoveryEvidenceCorruptHistoricalJournalBlocks130|TestStartupInspectorRejectsNonTextJournalTimes185|TestStartupInspectorAllowsResolvedTextJournal187|TestSendingRecoveryInspectorRejectsNonTextSignedIdentity209' -timeout 900s
echo '=== Iter901 cumulative chained verification ==='
bash scripts/verify-impl26-iter901.sh
