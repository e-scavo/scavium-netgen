# Impl26 iterations 1689-1691: terminal transition invalid callers

Baseline: complete installed iteration 1619; cumulative overlay 1620-1688.

## 1689 — terminal caller guards

Added store/context/cancellation validation to `terminalObserved642`, `ConfirmTransaction`, and `FailTransaction` before database access. `Ack` already had equivalent guards and remains unchanged. New `TestTerminal1689RejectsInvalidCallers` exercises four public terminal methods against nil/zero stores, nil contexts and cancelled contexts. Existing watcher receipt/hash regressions passed.

## 1690 — atomic cancellation regression

`TestTerminal1690CancelledContextPreservesSentPayment` creates a real sent claim and transaction and verifies all four terminal operations reject a cancelled context without changing either persisted status.

## 1691 — verification and cumulative packaging

Offline Go tests passed: targeted SQLite watcher/terminal and recent release/fail regressions with `-race`; terminal 1689-1690 and watcher 642 with `-race -count=2`; normal config, chain, frontend package suites. Full SQLite package attempted, but execution exceeded the available wall-clock timeout; no full-package PASS claimed. Global normal/race and acceptance 1576 are not certified.

This is a focused defensive correction, not a claim that on-chain finality/reorg or all multiprocess fencing contracts are complete. Keep the cumulative incremental unapplied pending further milestones.
