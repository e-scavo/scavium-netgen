# Implementation 26 — iteration 1005: fence expiry boundary

Scope: offline-only deterministic regression against the full user-supplied iteration 1004 tree. No production transaction or EVM RPC is performed.

## Code inspection

- `reconciliation_batch_renewing_iter348.go`: ticker `ttl/3`, bounded renewal context `ttl/2`, cancellation on renewal failure, join heartbeat before lease release; SQLite writes independently validate fencing.
- `reconciliation_fence_iter255.go`: renewal validates the exact generation, owner, persisted expiry and current time, and checks expiry again before commit; a stale owner must not renew or release a successor.
- `retryBusyFenceOperation791`: retries only SQLite busy responses and stops on context cancellation or a non-busy error.

## Added regression

`TestFence1005BusyRetryCannotReviveExpiredLease`: a simulated transient SQLITE_BUSY outlives the 300 ms lease. A subsequent renewal must reject the expired token, the next owner must obtain a strictly higher generation, and the old owner must not release the new fence. This is a safety regression, not a claim that the previously observed suite flakiness is resolved.

## Remaining audit

1. Repeat focused tests and global race tests with a fully prepared offline Go module cache; distinguish environment timeouts from test failures.
2. Verify heartbeat behavior under real cross-process SQLite contention and cancellation during RPC.
3. Continue worker/finality and X.7 authority transitions; do not run real EVM tests until implementation completion as requested.
4. Preserve fail-closed behavior; never requeue an uncertain signed transaction solely because its receipt is absent.

No runtime behavior or Go dependencies changed in this iteration.
