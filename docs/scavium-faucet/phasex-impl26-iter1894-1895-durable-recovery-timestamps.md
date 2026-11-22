# Iter1894-1895 — Durable recovery timestamp invariants


## Iter1894-1895 — Durable queue recovery and idempotent timestamp invariants

- Iter1894: `TestParity1894RecoveryPreservesDurableQueueClock` reproduces an actual SQLite post-commit/pre-enqueue failure, then verifies that received recovery changes status and records a real transition timestamp while preserving CreatedAt.
- Iter1895: `TestParity1895IdempotentReplayDoesNotRewriteQueueClock` verifies that replay with a different injected clock preserves durable CreatedAt/UpdatedAt and original response identity.
- Verification PASS: TestParity1893, 1894, 1895; focused -race PASS (1.881s). No production changes. The unresolved discrepancy is intentional clock ownership: durable SQLite enqueue uses real UTC time, while in-memory CreateClaim uses its injected clock. Full repo tests and contractual X.1-X.7 remain pending; historical estimate 82%/18%; NO APLICAR.
