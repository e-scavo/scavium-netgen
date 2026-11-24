# SCAVIUM Faucet - Impl26 handoff 2257 (WIP)

Applied base: 2242. Pending cumulative differential: 2243-2257. Do not apply yet.

2256: fail-closed exact snapshot of every payout request during RPC observation persistence, including unrelated claims. Adversarial trigger tests for rewrite/delete/insert and rollback plus legitimate successor.
2257: same complete snapshot in a single SQL query rather than N+1 per-row queries. Exact quote()/typeof() comparisons preserved.

Go 1.23.2 offline targeted TestObservation225[456] PASS and targeted -race PASS. No global suite or real blockchain/Wallet execution.

Remaining: integrated multiprocess X.7 crash/SIGKILL and signed journal/Ack, double payout proof, canonical finality/reorg, SQLite/in-memory parity, X.1-X.7 acceptance, API/frontend audit. Historical 82%/18% estimate, not E2E certification.

Next iteration 2258. Keep append-only static audit. Package only repo-relative new/modified files against applied 2242; do not require installing intermediate patches.
