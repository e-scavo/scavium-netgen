# Iter1851–1853 — Fence acquisition under SQLite contention


## Iter1851–1853 — Bounded SQLite contention retry for fence acquisition

- 1851: AcquireReconciliationFence retries transient SQLite BUSY using retryBusyFenceOperation791. Each attempt creates a fresh transaction and rereads the persisted generation and owner. No retry for live lease or corruption. TestFence1851AcquireAfterTemporaryWriterContention PASS.
- 1852: TestFence1852ContendingSuccessorCannotBeOverwritten PASS. The losing acquirer cannot replace the winning live owner after writer contention resolves.
- 1853: TestFence1853CancelledContenderNeverAcquires PASS. Context cancellation under writer contention leaves generation and owner unchanged.
- Selected fencing regressions PASS, focused race for 1851/1852 PASS. These changes do not certify SIGKILL payout recovery or X.1–X.7. Historical 82%/18%; NO APLICAR.
