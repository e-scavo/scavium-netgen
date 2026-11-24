# SCAVIUM Faucet — Implementation 26, cumulative cut 2271

Applied baseline: 2242. Cumulative ZIP: 2243–2271, do not apply yet.

## Completed
- 2269: SIGKILL and successor lease block Ack across separate SQLite handles, rollback preserved, release enables atomic Ack.
- 2270: stale generation cannot release successor lease or unblock Ack.
- 2271: repeated Ack after crash-surviving journal cannot create second payment or reopen journal.
- Focused offline Go 1.23.2 normal and race tests PASS. No production changes this round; full suite not run.

## Next
- Continue 2272+ with journal/Ack interruption boundary and proof of exactly-once durable transition; prioritize code fixes only where tests demonstrate a defect.
- Integrated finality/reorg, SQLite/in-memory parity, X.1–X.7 acceptance, and performance of O(N) evidence snapshots remain open.
- No live blockchain/Wallet tests until implementation closure.
- Historical estimate 82% implemented, 18% pending, unverified at system level.
