# Implementation 26 — internal iterations 502–504

Base: cumulative incremental 501 (repository full baseline 421). No implementation renumbering.

## Iteration 502 — pending nonce selection

The EVM sender's NonceManager previously seeded from `NonceAt(..., nil)`, which means the **latest confirmed** nonce, not the **pending** nonce. A node may have accepted a transaction not yet mined; reseeding from latest could reuse that nonce and potentially replace a pending payment. When `PendingNonceClient` is implemented, seed from `PendingNonceAt` instead. The production RPC client already implements this interface. Preserve legacy `NonceAt` behavior for lightweight ChainClient test adapters that do not implement the optional pending interface. Do not fall back to latest when the pending RPC itself fails.

## Iteration 503 — nonce overflow

Reject `math.MaxUint64` before incrementing; do not silently wrap to zero. Reject cancellation after the nonce RPC and before advancing state.

## Iteration 504 — regression coverage

Added `nonce_pending_iter504_test.go`: pending-vs-latest selection, reset reseed, pending RPC failure, overflow, nil manager and invalid contexts.

## Validation status

`gofmt` completed. Go test execution remains blocked because the local toolchain is Go 1.23.2 and `go.mod` requires Go >=1.24.0. No claim of test PASS or operational acceptance is made. Integration tests against real RPC mempool, restart and nonce recovery remain mandatory.

## Application decision

Do not apply to operational payments until Go 1.24+ compilation, unit/race tests and EVM integration are completed. This cumulative patch includes all changes since baseline 421.
