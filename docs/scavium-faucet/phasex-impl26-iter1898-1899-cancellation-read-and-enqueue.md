# Iter1898–1899 — Cancellation after synchronization and post-enqueue


## Iter1898–1899 — Read cancellation after synchronization and post-enqueue

- Iter1898: InMemoryReadService.GetClaim checks context after acquiring its read lock and before reporting either found or absent, preventing stale success after cancellation during contention. New concurrent regression TestParity1898InMemoryGetClaimCanceledWhileWaiting.
- Iter1899: PersistentReadService.CreateClaim checks context after the post-enqueue GetClaim returns and before returning successful HTTP response. Committed claim remains durable and recoverable even when caller is canceled.
- PASS focused parity and race; PASS complete internal/faucet package suite. No full ./... run and no contractual X.1–X.7 certification. Timestamp parity and X.7 still open. Historical estimate 82%; NO APLICAR.
