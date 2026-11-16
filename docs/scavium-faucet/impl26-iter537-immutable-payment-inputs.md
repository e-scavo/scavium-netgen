# PhaseX implementation 26 — iterations 535–537

## Iteration 535: snapshot payment amount

`EthSender.Send` copies the caller-owned `Claim.AmountWei` before the first RPC interaction. The copied amount is used for the signed native value, ERC20 transfer calldata, affordability preflight and the returned transaction. A caller or RPC callback cannot silently change the economic intent during signing, nor change the returned transaction after completion.

## Iteration 536: snapshot RPC gas price

The sender copies the RPC-provided gas price before constructing a transaction, avoiding aliasing mutable external objects. The gas floor remains applied without mutating the provider's object.

## Iteration 537: typed-nil journal safety

A typed-nil `SignedTransactionJournal` is rejected by strict live mode and treated as absent in compatibility mode rather than dereferenced. The live path fails before nonce reservation or broadcast.

## Regression tests

`sender_immutable_inputs_iter537_test.go` exercises mutation of caller-owned amount during RPC preflight, independence of returned transaction values, gas price policy behavior and typed-nil journals in live/compatibility modes.

## Validation and operational caveats

`gofmt` and cumulative ZIP CRC are verified. This environment only provides Go 1.23.2 while `go.mod` requires >= 1.24.0. Go tests, race tests, full build and real EVM acceptance remain unexecuted. This patch is **not approved for production application** until those checks pass. No change to implementation number 26; no git operations.
