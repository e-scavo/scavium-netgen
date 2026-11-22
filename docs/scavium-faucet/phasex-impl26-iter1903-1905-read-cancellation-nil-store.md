# Iter1903–1905 — Read cancellation and nil-store safety


## Iter1903–1905 — In-memory scan cancellation, lookup response cancellation, nil-store safety

- Iter1903: InMemoryReadService.AddressHistory checks ctx.Err() during index traversal to avoid scanning a large claim map after cancellation.
- Iter1904: InMemoryReadService.GetClaim checks ctx.Err() after claimResponse materialization, matching the persistent adapter's no-stale-success contract.
- Iter1905: PersistentReadService.GetClaim handles nil claims storage as an absent claim rather than panicking; cancellation retains priority.
- Regression tests: TestParity1903InMemoryCanceledHistory, TestParity1905PersistentNilStoreGetClaim.
- Verified: full internal/faucet package PASS; full internal/faucet with -race PASS; internal/chain and internal/admin PASS. Full ./... and contractual X.1–X.7 not run/certified. Historical estimate 82%; NO APLICAR.
