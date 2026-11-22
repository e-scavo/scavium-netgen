# Impl26 iter1656-1658: SQLite durable concurrency evidence

Base: full impl26 iter1619 plus cumulative differential 1620-1655.

- Iter1656: independent SQLite handles concurrently reuse one idempotency key; require one durable claim.
- Iter1657: independent SQLite handles concurrently admit distinct claims against a shared daily budget; require exactly one admission.
- Iter1658: close/reopen SQLite and replay idempotency key; require original claim.

Validation: `go test -race -count=3 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestIter165[678]'` PASS using Go 1.23.2 and offline modules. No production code changed in this tranche.

Limitations: independent database handles within one process, not separate OS processes; clean close/reopen, not forced crash; no full suite, acceptance1576, or EVM validation. Contract witnesses remain last confirmed 42/46. Overall 82%/18% is the prior rough estimate, not a fresh audit. Do not apply this patch yet.
