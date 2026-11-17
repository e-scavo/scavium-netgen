# SCAVIUM Faucet — PhaseX / Impl26 / Iter928

## Baseline

User confirmed application of cumulative iter927. Iter928 is **differential relative to the user's applied iter927**, resetting the cumulative baseline only at this confirmed application. Implementation remains 26.

## Regression fixes

1. `TestReview923EmptyHistoryParentCorruption/decision`: SQLite CHECK explicitly rejects illegal decision; assert database constraint instead of expecting the UPDATE to succeed.
2. `TestPrepareSigned871RespectsReconciliationFence/active`: create a valid owned lease with positive generation, preserving the expected active-fence sentinel.
3. `TestResolution926HistoricalJournalCollision`: set `resolved_at` at insertion for resolved fixtures; deliberately drop the singleton unresolved index only in the unresolved corruption fixture. Do not change production uniqueness constraints.
4. `TestResolution927SameClaimResolvedHistory`: represent the historical same-claim identity as BLOB to bypass the physical TEXT primary-key constraint, exercising the existing CAST-based fail-closed alias check.
5. `TestResolution762RejectsResolvedJournalCollisionWithoutTransactionRow`: prioritize specific resolved-history collision errors over the generic collision error.
6. `TestResolution774RejectsBlobEncodedHistoricalIdentities`: prioritize malformed historical journal hash detection over generic collision reporting.

## Safety invariants

- No confirmed payout without sufficient chain evidence.
- All journal collision checks remain in the same write transaction.
- No rebroadcast or retry is authorized by these changes.
- Corruption, duplicate signed attempts, and malformed storage classes reject without changing `sending` payouts.

## Verification

Run `bash scripts/verify-impl26-iter928.sh` on the user's Go environment. In this sandbox the Go 1.23.2 toolchain is available, but the required dependency versions are not cached and proxy.golang.org is unreachable. Therefore functional and race results are **not claimed**.
