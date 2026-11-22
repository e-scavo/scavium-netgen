# Iter1931–1933 — Worker durable Fail cancellation


## Iter1931–1933 — Worker durable Fail cancellation and joined errors

- 1931: after a successful durable queue.Fail, processBatch checks the parent context before continuing or returning a healthy final poll; cancellation is propagated without undoing the retry/dead-letter transition. Deterministic cancel-on-Fail regression verifies only one send and no Ack.
- 1932: final batch return checks context; cancellation cannot silently become success after the final iteration.
- 1933: if queue.Fail reports a persistence error while also canceling the parent, processBatch preserves sender, persistence and cancellation causes in errors.Join. A deterministic regression initially failed and passed after the production fix.
- Verification: complete internal/worker package PASS; complete internal/worker with -race PASS. Full repository and contractual X.1–X.7 acceptance NOT executed or certified in this iteration.
- Historical completion estimate remains 82% / 18% pending. Remaining: SQLite/in-memory UpdatedAt; multiprocess fencing and recovery closure; signed journal/double payout; finality/reorg; X.7 authority; PX1.1/PX1.2/PX1.3/PX6.1 witnesses; formal offline X.1–X.7 acceptance and later live chain/Wallet. NO APLICAR.
