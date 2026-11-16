# PhaseX implementation 26 — iterations 622–624

## 622 — strict pending transaction evidence

`ListPendingTransactions` rejects persisted transaction hashes unless they are exactly 32 bytes of valid hexadecimal with a `0x` prefix. `common.HexToHash` is deliberately not used to parse untrusted persisted strings because it silently pads/truncates. It also rejects rows where a sent request is paired with a transaction in a different status. The watcher does not query an arbitrary reconstructed hash or finalize inconsistent evidence.

## 623 — terminal-state transaction cardinality and rollback

`ConfirmTransaction` and `FailTransaction` now require exactly one `sent` transaction row for the claim. Zero matching rows, multiple matching rows, or a mismatched transaction status cause a transaction rollback, including the preceding request-status update. This avoids a confirmed/failed request with no corresponding single terminal transaction record. The existing `FailTransaction` unresolved-signed-journal safety gate is preserved.

## 624 — regression tests and cumulative consolidation

Added SQLite tests for truncated, malformed, missing-prefix and oversized hashes; mismatched status; absent, non-sent, and duplicate transaction rows; and atomic request rollback for confirmation/reversion. Tests were authored and gofmt applied but cannot be executed here: container Go 1.23.2 versus go.mod >= 1.24.0. These changes are not production-accepted without Go 1.24+ test/race/build and EVM integration acceptance.

No automatic requeue, rebroadcast, or nonce reuse is introduced. Distributed signer exclusivity and complete crash/RPC ambiguity tests remain P0.
