#!/usr/bin/env bash
# Extended offline recovery gate: real SQLite processes, signed journal, reorg and payout.
# Does not assert that live-chain or contractual acceptance is complete.
set -euo pipefail
cd "$(dirname "$0")/.."
export GOPROXY=off GOSUMDB=off
pkg=./cmd/scavium-faucet/internal/store/sqlite
run_group() {
  local label="$1" regex="$2"
  echo "=== ${label} ==="
  go test -count=1 -timeout=240s "$pkg" -run "$regex" -v
}
run_group '1947: SIGKILL / lease takeover / stale fencing' '^(TestIter1859SIGKILLTakeoverRejectsOldGeneration|TestIter1860SIGKILLPendingSignedPayoutSuccessor|TestFence1085SIGKILLRollsBackWriteAndRecovers|TestFence1086SIGKILLConcurrentSuccessors|TestFence1088SIGKILLStaleLeaseCannotResolve|TestFence1130SIGKILLStaleTokenCannotResolve)$'
run_group '1948: signed journal commit boundaries' '^(TestPrepare1439SIGKILLBeforeCommitRollback|TestPrepare1440SIGKILLAfterCommitPersists|TestRecovery941ProcessCrashInsideRPCPreservesExactlyOnce|TestRecovery815DurableCommitWithLostAcknowledgement)$'
run_group '1949: finality and reorg across restarts' '^(TestRecovery905RestartedUnknownReorgAndCanonicalResolution|TestRecovery909FinalityTransitionAcrossRestarts|TestRecovery890ReorgBetweenDurableObservationAndPhysicalRestart|TestFencedRecovery816ReorgAfterObservationThenRecover|TestFence1075CrashObservationThenReorgSuccessor)$'
run_group '1950: signed payout no rebroadcast / canonical successor' '^(TestFence1073TakeoverReorgRejectsOldProofAndAcceptsNewCanonical|TestFence1131SIGKILLStaleGenerationAndReorg|TestFence1133SIGKILLBatchRecovery|TestFence1134SIGKILLStaleBatchGeneration|TestFence1135SIGKILLBatchReorgRecovery)$'
run_group '1951: canonical finality regression and renewed lease' '^(TestFencedRecovery817RejectsFinalityRegressionBetweenReads|TestFencedRecovery817BatchRejectsFinalityRegression|TestRenewingBatch1009RejectsRegressingFinalityAndAllowsStableRetry|TestIter1873RenewingReorgAndFinalityRecovery)$'
run_group '1952: payout and sender recovery' '^(TestSender954SuccessiveFinalityReorgAndCanonicalRecovery|TestIter1869OneShotReorgThenCanonicalSuccessor|TestFencedRPCRecoveryRejectsInsufficientFinality320|TestFence1087SIGKILLThenCanonicalReorg)$'
echo 'Extended recovery gate: PASS (all groups)'
