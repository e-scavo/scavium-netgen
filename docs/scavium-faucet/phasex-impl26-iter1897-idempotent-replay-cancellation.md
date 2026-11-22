# Iter1897 — Idempotent replay cancellation parity


## Iter1897 — Cancellation parity for idempotent claim replay

- Production: in-memory replay checks context immediately before successful replay return; persistent replay after atomic writer's existing-row return checks context before success. Existing early persistent replay already checked context.
- Added TestParity1897CanceledIdempotentReplayDoesNotMutate, exercising both public adapters, canceled replay and single-claim idempotent recovery.
- PASS full faucet, chain, admin package suites; PASS focused race parity tests.
- UpdatedAt SQLite/in-memory difference remains open; no timestamp mutation was made. Contractual witnesses and X.1–X.7 remain pending. 82% historical estimate, NO APLICAR.
