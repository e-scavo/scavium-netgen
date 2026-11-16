# Implementation 26 — Iterations 685–687: immutable RPC receipt observation

Baseline: cumulative incremental 684. No implementation renumbering; no Git operations.

## Iteration 685 — Independent first-observation snapshot

A chain client may reuse the same `*types.Receipt` pointer on consecutive RPC calls. Comparing the first pointer against the second response is unsafe if the provider mutates that object: the supposed first observation is silently overwritten. The watcher now snapshots the first validated receipt before additional canonical RPC calls. The copy includes `BlockNumber`, `EffectiveGasPrice`, `BlobGasPrice`, `PostState`, the log slice, each log object, topics and data bytes. Immutable value fields are copied with the receipt struct.

## Iteration 686 — Adversarial regression scenarios

`watcher_receipt_alias_iter687_test.go` supplies a client returning the same pointer twice and mutating the object on the second call. Test scenarios cover gas used, block number, effective gas price, log payload, topics, address and receipt status. All should retain pending status without a terminal write. A stable alias is expected to confirm. A separate test verifies deep-copy isolation for mutable fields.

## Iteration 687 — Cumulative closure

Formatted changed Go files and consolidated this block with the prior cumulative partial ZIP. All existing cumulative changes remain included.

## Operational limitations

No Go test, race, build or EVM integration pass is claimed: the available Go version is 1.23.2, while go.mod requires >=1.24.0. Production application remains blocked pending actual tests and EVM recovery/reorg acceptance. No automatic retransmission, nonce reuse or new signer behavior was added.
