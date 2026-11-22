# Iter1854–1856 — Lease renewal/release under contention


## Iter1854–1856 — SQLite lease lifecycle under writer contention

- 1854: RenewReconciliationFence now retries transient SQLITE_BUSY with fresh transactions, rereading owner/generation/expiry and rejecting stale or expired authority without retrying those errors. TestFence1854RenewAfterWriterContention PASS.
- 1855: ReleaseReconciliationFence likewise retries only transient SQLite contention and preserves token checks on each attempt. TestFence1855ReleaseAfterWriterContention PASS; successor generation increases.
- 1856: TestFence1856RenewReleaseCancellationUnderContention PASS; cancellation leaves original token authorized, no state change.
- Focused regressions and -race including cross-process fencing PASS. Full SQLite suite and E2E X.1–X.7 remain pending. Historical 82%/18%; NO APLICAR.
