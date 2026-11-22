# Iter1929–1930 — Worker post-Ack cancellation


## Iter1929–1930 — Worker post-Ack cancellation and confirmed recovery

- 1929: worker `processBatch` now returns `ctx.Err()` after successful durable Ack, even when this was the last reservation of a poll. Ack remains committed and the payout is never released or requeued. Added deterministic cancel-on-Ack regression.
- 1930: confirmed-recovery signed payout mode has a separate deterministic cancel-on-Ack regression; preflight, one send, durable Ack, no second send or Fail are asserted. Added failed-batch metrics for invalid received recovery counts and malformed multi-claim reservations.
- Verification: worker, faucet, chain, admin full package suites PASS with `-race`; worker race suite re-run after adding second regression PASS. No full-repository `go test ./...` or contractual X.1–X.7 acceptance certified.
- Historical completion estimate remains 82% / 18% pending. Remaining: SQLite/in-memory UpdatedAt; multiprocess fencing and recovery closure; signed journal/double payout; finality/reorg; X.7 authority; PX1.1/PX1.2/PX1.3/PX6.1 witnesses; formal offline X.1–X.7 acceptance and later live chain/Wallet. NO APLICAR.
