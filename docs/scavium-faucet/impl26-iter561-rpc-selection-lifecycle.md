# PhaseX implementation 26 — iterations 559–561: RPC selection lifecycle

## Iteration 559 — fail-closed selection configuration

`newValidatedClient` rejects nil/cancelled contexts, non-positive chain IDs and missing client factories before attempting to dial an endpoint. The selection boundary now validates its own prerequisites instead of relying on a downstream RPC callback.

## Iteration 560 — cancellation and connection ownership

Cancellation during a dial must stop the selection loop rather than fail over to another endpoint. If the dial factory returns a client after cancellation, the connection is closed. A factory returning both a non-nil client and an error must also relinquish that connection before another endpoint is attempted.

## Iteration 561 — typed-nil RPC factory results

An interface containing a typed-nil RPC client is rejected without invoking methods on it; selection may continue to a configured secondary endpoint. Tests cover the no-fallback failure as well.

## Validation and deployment

Added `rpc_selection_iter561_test.go` with five regression tests; `gofmt` executed. Full Go tests/build/race remain unverified in the current environment because installed Go 1.23.2 does not meet `go.mod` >=1.24.0. CRC and cumulative patch preservation are verified separately. Do not deploy to production before Go 1.24+ test/build/race and EVM integration acceptance.

## Remaining X.5 gates

This change is confined to startup RPC endpoint selection. It does **not** establish a cross-process single-writer lease, persistent nonce ownership across restart, canonical recovery acceptance, or reorg safety. These remain P0 requirements; a successful RPC endpoint selection must not be interpreted as payout safety certification.
