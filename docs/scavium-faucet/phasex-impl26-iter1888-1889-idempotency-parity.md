# Iter1888–1889 — Normalized payout identity and public idempotency parity


## Iter1888–1889 — Normalized payout identity and public idempotency parity

- Iter1888: Persistent service payout-identity helper now treats nil and zero amount as equivalent, matching SQLite sameIdempotentClaimIdentity normalization. Nonzero payouts remain strictly distinct. Added TestIdempotentClaimMatchesNormalizedZero1888.
- Iter1889: New cross-adapter public replay test verifies identical idempotency key returns same payout identity and only one claim in AddressHistory for both SQLite and in-memory.
- Focused TestParity188* and TestIdempotentClaimMatches* PASS with -race (2.439s). Historical timestamp difference in queued UpdatedAt remains unresolved because SQLite Enqueue uses real wall-clock transition while memory uses injected clock. Do not normalize timestamps by hiding or rewriting persisted chronology. Full repo suite and X.1-X.7 acceptance remain pending. Estimate 82% / 18%; NO APLICAR.
