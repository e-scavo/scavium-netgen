# Iter1857–1858 — Reconciliation retry budgets


## Iter1857–1858 — Single bounded retry policy for reconciliation operators

- 1857: one-shot operator release delegates SQLITE_BUSY retries to ReleaseReconciliationFence rather than wrapping its 25-attempt policy in another 25-attempt loop. The bounded independent release context is retained.
- 1858: renewing operator heartbeat delegates retries to RenewReconciliationFence; final cleanup delegates retries to ReleaseReconciliationFence. This removes nested retry budgets without changing persisted epoch, owner, expiry, or fail-closed behavior.
- Selected operator/lease tests PASS (17.258s). Focused -race for lease lifecycle and contention PASS (1.906s). A broader -race attempt exceeded execution time and is NOT certified. Full SQLite suite, SIGKILL integration and X.1-X.7 acceptance remain pending. Historical 82%/18%; NO APLICAR.
