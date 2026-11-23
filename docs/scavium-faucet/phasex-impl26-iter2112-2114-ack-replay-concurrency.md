# PhaseX impl26 — Iterations 2112–2114: signed Ack replay and concurrent commits

Baseline: cumulative differential 1956–2111, relative to repository baseline 1955.

## Iteration 2112 — Reopen and stale replay

`TestAck2112CommittedReplayAcrossReopenedSQLiteHandles` commits a signed acknowledgement, closes its SQLite connection, opens a fresh store and attempts the same acknowledgement. It verifies the second Ack fails, the request stays `sent`, the signed journal remains resolved and there is exactly one transaction row.

## Iteration 2113 — Concurrent SQLite handles

`TestAck2113ConcurrentSignedAcknowledgementsCommitOnce` starts two concurrent acknowledgements on independent handles. Exactly one may commit; the persisted request, journal and transaction cardinality must remain consistent. Ten consecutive repetitions PASS.

## Iteration 2114 — Verification

Both new SQLite scenarios PASS with `-race`. Full `internal/chain` and `internal/faucet` packages PASS without race. Offline verification script: `scripts/verify-impl26-iter2114-ack-replay-concurrency.sh`.

## Limits

These are new integration regressions, **not production-code modifications**. They do not certify the 46 formal E2E scenarios, finality/reorg, X.7 authority or the entire multiprocess contract. Full SQLite suite and full-repository race were not run in this block. Maintain **NO APLICAR** until broader acceptance.
