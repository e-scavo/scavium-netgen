# PhaseX / implementation 26 — cumulative iterations 529–531

## 529 — immutable signed journal identity after send entry

The sender now freezes its signed journal configuration on entering the first serialized send attempt. Replacing the journal after a payout could lose the durable record that protects against a duplicate payout; late `SetJournal` calls are ignored. Configure the journal before sending.

## 530 — immutable live safety mode after send entry

`RequireDurableLiveSafety` now synchronizes on the same sender mutex and may only change the sender before its first send attempt. This prevents a concurrent configuration race. An attempt rejected for missing durable journal cannot be repaired by injecting a journal into an already-started sender: reconstruct the sender after canonical reconciliation.

## 531 — regression and concurrent reconfiguration coverage

Tests exercise journal immutability after a successful broadcast, missing-journal fail-closed behavior, and concurrent reconfiguration after an ambiguous journal commit. The existing journal failure latch remains effective. No automatic retry, nonce release or rebroadcast is introduced.

## Validation and deployment

`gofmt` and cumulative ZIP CRC/byte comparisons were performed. The available toolchain is Go 1.23.2, whereas `go.mod` requires >= 1.24, so tests/build/race remain **not executed**. Do not apply the ZIP to production until those tests and EVM acceptance pass. Estimates remain PhaseX 80% / X.5 97%, not measured test coverage.
