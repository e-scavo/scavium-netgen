# Impl26 — Iterations 2090–2093: RPC outcome ownership fencing

Base: cumulative 1956–2089 over repository baseline 1955.

- **2090:** receipt RPC must revalidate the live ownership guard before interpreting `ethereum.NotFound`, transport errors or nil receipt. A revoked lease must not be reported as a healthy polling cycle.
- **2091:** fresh-head RPC revalidates the ownership guard before interpreting errors or changed confirmation depth; a concurrent lease revocation must be surfaced instead of silently skipping a terminal transition.
- **2092:** new regression `TestWatcher2092RevokedReceiptOutcomes`, three adversarial RPC outcomes. PASS.
- **2093:** complete `internal/chain` and `internal/faucet` tests normal and with `-race`: four PASS executions. Cumulative differential ZIP integrity verified.

Scope limitation: no new multiprocess integration acceptance, no E2E X.1–X.7 certification. SQLite 1210-test run belongs to the previous 2089 block, not rerun in 2093. Estimate remains 82% functional / 18% outstanding, 0/46 formal E2E. **DO NOT APPLY** until a broader functional acceptance milestone.
