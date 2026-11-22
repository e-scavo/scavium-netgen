# Iter1893 — Durable queue transition timestamp contract


## Iter1893 — Durable queue transition timestamp contract

- Regression: `TestParity1893DurableQueueTimestampContract` verifies that the public persisted claim and history expose the same `UpdatedAt` and that the received-to-queued transition timestamp falls within the actual wall-clock enqueue interval.
- Finding: the in-memory adapter deliberately uses the injected service clock, whereas SQLite enqueuing is a separate durable queue transition using real UTC time. Artificially overriding the persisted transition timestamp to match the mock clock could invalidate chronological recovery guards; no production timestamp change was made.
- Focused verification PASS: TestParity1893, TestParity1881, TestParity1883. Remaining: define an explicit clock injection/transition contract for both adapters, full repo tests, X.1–X.7 acceptance. Historical estimate 82%/18%. NO APLICAR.
