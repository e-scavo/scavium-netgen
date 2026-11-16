# PhaseX implementation 26 — cumulative iteration 744

## Iteration 742 — first observation snapshot

`InspectSignedAttempt` now snapshots the first validated receipt immediately after the first `TransactionReceipt` call, **before** `BlockNumber` or `HeaderByNumber`. This prevents a mutable RPC adapter from rewriting the first receipt's fields, logs, or block number during later RPC calls and evading the second-observation comparison.

## Iteration 743 — second observation snapshot

The second receipt is independently validated and copied before the remaining canonical header and chain-height reads. The output fingerprint is computed from the frozen first receipt. No send/requeue/nonce allocation is added.

## Iteration 744 — regression coverage

`chain/signed_recovery_alias_iter744_test.go` covers mutation of a shared receipt pointer during the first height read, log mutation during that read, stable aliased receipts, and preservation of block number.

## Validation and limitations

`gofmt` and cumulative ZIP CRC/diff checks can run in the packaging environment. Full `go test`, race, build, and EVM integration remain unverified because local Go is 1.23.2 while `go.mod` requires Go >=1.24. This increment is not approved for production.

## Remaining gates

Full restart/reconciliation E2E, ambiguous RPC responses, distributed signer fencing, canonical reorganization tests, and Go 1.24+ test/race/build execution. PhaseX 82%, X.5 97% (unchanged; not acceptance-certified).
