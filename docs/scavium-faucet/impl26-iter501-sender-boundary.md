# PhaseX / Implementation 26 — cumulative iteration 501

Base: full repository iteration 421, cumulative patches through 498.

## Internal iterations

- **499 — sender dependencies and lifecycle**: `NewEthSender` no longer dereferences an absent signer, including typed-nil interfaces; `Send` rejects nil sender, nil RPC, nil signer, nil nonce manager, nil context, and cancelled context before using the nonce or RPC.
- **500 — ERC20 and gas metadata**: the sender independently validates ERC20 decimal metadata (`0..255`), even when invoked outside the worker; rejects gas policy floors wider than EVM uint256 and oversized RPC gas-price responses before nonce reservation.
- **501 — regression and cumulative verification**: tests for dependency failures, invalid context, ERC20 decimals, oversized configured and RPC gas prices. All edits formatted; ZIP compared against full base 421 and previous cumulative 498.

## Operational acceptance

This environment only has Go 1.23.2, whereas `go.mod` requires Go 1.24.0. An attempted automatic toolchain download failed because DNS/network access to `proxy.golang.org` is unavailable. Tests and race/build are **not certified**; do not apply to the operational repository until a compatible toolchain executes them.

## Remaining work

X.5 EVM reconciliation, restart, ambiguous RPC, nonce/reorg and integration tests; X.7 on-chain authority; X.4 wallet E2E; X.6 HTTP/OpenAPI; X.3 catalog/store alternatives; X.1–X.2 administrative acceptance; build/race and operational security review.

Estimates unchanged: PhaseX overall 80% (20% pending); X.5 97% (3% pending). These are functional estimates, not test coverage.
