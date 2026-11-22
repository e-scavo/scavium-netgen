# Iter1906–1908 — Post-commit cancellation


## Iter1906–1908 — Post-commit cancellation for Wallet and claims

- Iter1906: PersistentReadService.CreateWalletChallenge now checks ctx.Err() after the durable store returns a committed challenge. Cancellation never becomes an acknowledged success; committed data is not rolled back.
- Iter1907: InMemoryReadService.CreateWalletChallenge checks ctx.Err() after insertion and mutex unlock, preserving committed challenge state.
- Iter1908: InMemoryReadService.CreateClaim checks ctx.Err() after committing claim and idempotency mapping, preserving replay discoverability while preventing stale success.
- New regression TestParity1906WalletCommitCancellation uses a store that commits and cancels before returning.
- Verified: internal/faucet suite PASS; internal/faucet, internal/chain, internal/admin -race PASS. Full repository ./... and X.1–X.7 acceptance not certified. Historical estimate remains 82%; NO APLICAR.
