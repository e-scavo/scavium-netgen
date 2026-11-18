# PhaseX implementation 26 — iteration 930 (cumulative over applied 929)

## Source and scope

Base: user-supplied full repository with iteration 929 applied. No implementation renumbering. This incremental contains all changes since the last confirmed applied base (929).

## Failure analysis

The user's full-suite run passed the 929 targeted matrix (10 repetitions), its race run (3 repetitions), and then failed four other recovery tests under the substantially longer full-suite workload. All four report a stale, expired, or cancelled reconciliation lease during valid recovery; none reports an incorrectly confirmed payout.

## Changes

1. `TestRenewingBatch352SurvivesSlowReceipt`: 4-second simulated RPC delay and 3-second lease, preserving the central invariant that RPC outlasts the lease and renewal must occur, while avoiding a 450ms lease under loaded CI.
2. `TestRecovery905RestartedUnknownReorgAndCanonicalResolution`: 15-second lease for full physical-restart and canonical proof acceptance.
3. `recovery913Run`: 15-second lease for multi-open recovery; deliberately leaves the separate bounded lock-cancellation test unchanged.
4. `TestRecovery894PreflightAcrossPhysicalRestartsAndAmbiguousRPC`: 15-second lease for uncertain and canonical paths, preserving idempotency and no rebroadcast assertions.

## Verification status

- Go source formatted, Bash syntax checked, ZIP CRC and file comparison verified.
- Go functional/race execution unavailable in this container because Go modules are not cached and proxy.golang.org DNS is unavailable.
- User should run `bash scripts/verify-impl26-iter930.sh`; a successful run is necessary before considering this correction accepted.
- No production safety or lease logic was weakened. Expiry-specific and cancellation-specific tests were not modified.

## Remaining acceptance

Cross-process recovery, crash between signing and RPC, ambiguous RPC, reorg/finality and full X.1–X.7 acceptance remain open. Do not infer certification from a static patch.
