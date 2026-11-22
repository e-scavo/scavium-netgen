# Iter1890–1891 — Public Config parity and cancellation


## Iter1890–1891 — Public Config parity and cancellation

- Iter1890: PersistentReadService.Config now checks context cancellation before dynamic policy reads and again after catalog/policy assembly before returning a successful snapshot. The in-memory Config adapter also rechecks cancellation after materializing tokens.
- Iter1891: TestParity1890ConfigAndCancellation compares complete public configuration responses for both adapters under matching default policy, and checks canceled requests. Focused TestParity(1881|1883|1885|1887|1889|1890) PASS and PASS -race (2.743s).
- Known outstanding: queued history UpdatedAt differs because SQLite Enqueue persists wall-clock transition time whereas memory retains injected clock; avoid rewriting persisted chronology solely to satisfy a test. Full repository suite and contractual X.1-X.7 acceptance not certified. Estimate unchanged 82% / 18%. NO APLICAR.
