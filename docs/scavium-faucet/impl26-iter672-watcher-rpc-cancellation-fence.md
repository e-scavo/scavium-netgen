# PhaseX implementation 26 — incremental 670–672

## Iteration 670: initial RPC cancellation

The receipt watcher checks `ctx.Err()` immediately after the initial `BlockNumber` and `TransactionReceipt` calls. A late `ethereum.NotFound` response cannot hide a cancellation. The watcher returns the cancellation error and never performs a terminal write from that response.

## Iteration 671: canonical RPC cancellation

The same cancellation fence now follows both canonical header calls, the receipt recheck and the final confirmation-head RPC call. Cancellation is checked before accepting a successful or otherwise non-error RPC result. This supplements the existing ownership and lock checks before terminal writes.

## Iteration 672: ambiguous nil receipts and regression tests

Both the initial receipt lookup and the receipt recheck reject `(nil, nil)` responses. Only `ethereum.NotFound` explicitly represents absence. The regression tests cover cancellation at each of seven RPC boundaries, an initial `(nil,nil)` and a recheck `(nil,nil)`; none may finalize a payment.

No automatic retry, rebroadcast, nonce reuse or claim requeue was introduced. These are safety-oriented changes, not proof of end-to-end EVM recovery.

## Validation

`gofmt` applied. `GOTOOLCHAIN=local go test ./cmd/scavium-faucet/internal/chain -count=1 -timeout 300s` could not run: local Go 1.23.2 is below go.mod's minimum Go 1.24. These tests require execution on the user's supported Go toolchain.
