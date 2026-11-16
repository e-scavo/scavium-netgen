# PhaseX implementation 26 — internal iterations 694–696

## 694: graceful cancellation in Run

`Watcher.Run` promises a nil return on clean context shutdown. A cancellation occurring while `watchReceipts` or `reconcileStuck` was reading SQLite or awaiting RPC could previously bubble up as `context.Canceled` and look like a watcher failure. `Run` now treats cancellation observed after either operation as clean shutdown, while keeping ordinary store/RPC failures fatal when the context remains active. Direct lower-level calls still return cancellation errors for diagnostics.

## 695: truthful reverted metric

The `watcher_reverted_total` metric previously increased before `FailObservedTransaction642` / `FailTransaction` persisted a terminal state. An unsuccessful or ambiguous SQLite write therefore produced a false success metric. It now increases only after the store operation reports success, consistent with confirmed metrics. A failed persistence still stops the batch and requires reconciliation.

## 696: regression and cumulative packaging

`watcher_shutdown_metrics_iter696_test.go` covers clean shutdown when cancellation arrives during pending or stuck inventory reads, and verifies reverted metrics remain unchanged on failed persistence and increase only after a successful subsequent write. Existing store-failure fail-stop regressions remain unchanged. Go formatting and archive consistency verified; Go tests/race/build **not executed** because local Go 1.23.2 is below go.mod minimum Go 1.24.0. These changes do not close the EVM crash/restart, distributed signer lock, or reorg acceptance requirements.

**Estimates unchanged:** PhaseX 82%; X.5 EVM 97%. **Application:** staging only after Go >=1.24 test/build/race and acceptance; not production-ready.
