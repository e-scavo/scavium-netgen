# Impl26 iter2127 — nil watcher receiver

- Production: fail closed in `Run`, `watchReceipts`, and `reconcileStuck` when the watcher receiver is nil, before dereferencing its fields.
- Regression: `TestWatcher2127NilReceiverFailsClosed`, covering these entrypoints and the existing terminal helpers.
- Verified: full `internal/chain` suite PASS; full `internal/chain` and `internal/faucet` suites with `-race` PASS.
- SQLite targeted regression invocation was interrupted by execution timeout, not certified PASS.
- No integrated X.7/finality or 46 formal E2E certifications claimed.
- Decision: WIP / NO APLICAR.
