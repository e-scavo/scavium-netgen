# Iter1885–1887 — Public cancellation parity


## Iter1885–1887 — Public adapter cancellation parity

- Iter1885–1886: PersistentReadService.AddressStatus checks canceled context before work and before successful response; InMemoryReadService.AddressStatus checks before returning after calculations. Both fail closed on canceled context. New TestParity1885AddressStatusCancellation PASS.
- Iter1887: PersistentReadService.Tokens checks cancellation before reading runtime policy and after loading token catalog. New TestParity1887TokensCancellation PASS.
- Focused parity tests 1881, 1883, 1885, 1887 PASS under race detector. No change to persisted timestamps: historical AddressHistory UpdatedAt parity remains unresolved, and no semantic rewrite of queued transitions was attempted. Full repository suite and contractual X.1–X.7 remain pending. Historical estimate 82% implemented /18% pending. NO APLICAR.
