# Implementation 26 / iteration 1011 — X.7 authority network drift

## Production change

Authority verification previously checked `ChainID` and head once, then made several RPC reads at a confirmation-delayed numeric block tag. If the trusted RPC endpoint changed network during these calls, a successful owner/role result could be returned without detecting that drift. A head regression during the same operation was likewise not detected.

`VerifyERC20Owner`, `VerifyERC20Role`, and both success paths of `VerifyERC20Authority` now recheck trusted chain ID and confirmation depth after their authority reads. Drift, insufficient depth, RPC errors, or cancellation fail closed. Contract calls remain pinned to the original confirmed block number. This is a real production guard, not just a test adjustment.

## Validation

- X.7 new owner and role drift tests: PASS, 5 repetitions.
- Existing ERC20 authority regression tests: PASS, 5 repetitions.
- Entire `internal/chain` package: PASS.
- Entire `internal/chain` package with race detector: PASS.
- `go build ./cmd/scavium-faucet`: PASS after resolving modules through local offline proxy.
- Global `go test ./...`: INTERRUPTED by execution limit; do not call PASS.
- Real EVM integration: deferred by user until implementation complete.

## Remaining limitations

A repeated chain ID and block height cannot prove canonical block hash identity: the current `AuthorityReader` contract has no block-hash method. Reorg/endpoint substitution at the same height still requires a stronger snapshot identity design and integration acceptance. X.7 operator approval lifecycle and the X.1-X.6 acceptance matrix remain open. This incremental is cumulative relative to complete iter1004, incorporating iter1005-1010; do not apply older increments separately.
