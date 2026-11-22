# SCAVIUM Faucet impl26 — iter1647–1649 (unapplied)

Base: complete iter1619; cumulative differential includes 1620–1649.

- 1647: SQLite canceled claim transaction rejects mutation and does not consume idempotency key. New test `TestIter1647CanceledIdempotentClaimDoesNotPersist`, PASS.
- 1648: SQLite idempotency conflict rolls back without changing original payout or blocking subsequent writes. New test `TestIter1648IdempotencyConflictRollbackPreservesOriginal`, PASS under `-race` alongside 1647.
- 1649: cumulative packaging and targeted verification. No production runtime change in these iterations: both tests verify existing behavior.

A global `go test -count=1 -timeout=900s ./...` was attempted but the execution process exceeded the external command timeout; its incomplete log is NOT a global PASS. No global race or full iter1576 acceptance was completed. Live EVM and browser checks remain deferred.

Contract witnesses: last fully verified count 42/46, zero fully certified. The two new SQLite tests are NOT silently mapped to missing documentary contracts.

Functional progress remains the historical 82% implemented / 18% pending estimate, not a certified metric. Priorities: SQLite/in-memory parity across transactional operations; recovery/fencing; finality/reorg; full normal/race and acceptance. Operator should NOT apply this incremental yet.
