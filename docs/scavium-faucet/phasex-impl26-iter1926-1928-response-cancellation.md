# Iter1926–1928 — Response cancellation boundaries


## Iter1926–1928 — Response materialization cancellation boundaries

- 1926: in-memory and persistent idempotent claim replay now recheck context after response materialization. A canceled replay does not return stale success.
- 1927: both adapters recheck context after claim response materialization on newly created/queued claims. Durable writes remain committed.
- 1928: both adapters recheck context after Wallet challenge response materialization. Challenges committed before cancellation remain stored.
- Verification: internal/faucet, internal/chain, internal/admin all PASS (regular and -race). The wider internal/... attempt did not finish before timeout; other packages shown as PASS in partial output do not certify the whole run.
- These are incremental correctness hardenings, not contractual closure. Outstanding: SQLite/in-memory UpdatedAt semantics; multiprocess recovery and fencing; signed journal/double payout; finality/reorg; on-chain authority X.7; PX1.1, PX1.2, PX1.3, PX6.1; formal X.1–X.7 acceptance. Historical estimate 82% /18% pending. NO APLICAR.
