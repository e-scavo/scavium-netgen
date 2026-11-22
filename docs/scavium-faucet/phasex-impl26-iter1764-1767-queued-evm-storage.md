# Implementation 26: iterations 1764-1767 — queued reservation EVM/storage integrity

## Production change

`DequeueBatch` validates the entire queued inventory inside its reservation transaction before selecting or mutating a claim. The validation now rejects amounts exceeding EVM `uint256`, token decimals outside the `uint8` range, negative retries, and SQLite storage-class mismatches for `amount_wei`, `token_decimals`, and `retry_count`. Previously the original TEXT amount was checked for canonical positive representation, but its EVM bound and the other persisted storage classes were not verified in the global preflight.

This is deliberately global: corrupt deferred queued entries cannot be hidden by the caller's single-claim reservation limit. An invalid inventory rolls back without changing any claim to `sending`.

## Evidence

- `TestDequeue1764RejectsEVMAndStorageCorruptionGlobally`: six invalid persisted variants and unchanged status for both the healthy and corrupt claims.
- `TestDequeue1765AcceptsMaximumUint256`: valid boundary retained.
- Focused tests and historical dequeue tests: PASS.
- Selected SQLite tests with `-race -count=2`: PASS.
- Config, chain, frontend packages: PASS.
- Full SQLite suite attempted but exceeded execution time; no full PASS is claimed.

## Scope and remaining acceptance

No schema changes. No changes to deployed funds, keys, RPC endpoints, or network configuration. This change does not certify multi-process fencing, on-chain finality/reorg, SQLite/in-memory parity, global `go test ./...`, global race, or offline acceptance 1576.

The incremental ZIP remains cumulative relative to installed baseline 1619 and must not be applied until a broader set of milestones is ready.
