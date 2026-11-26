# Implementación 26 — continuidad iter2920

- Applied baseline: 2822. Cumulative differential: 2823–2920; DO NOT APPLY yet.
- Production: `BeginSignedBroadcast` checks `typeof(id)='integer'` on the reserved `id=1` durable RPC marker before commit.
- New adversarial test: `TestBroadcast2920RelocatedSentinelRejectsRPC` moves the sentinel to id=2 with a trigger, proves rollback, and proves the clean path works.
- Focused SQLite tests PASS x3 and `go vet` PASS on Go 1.23.2 offline.
- Outstanding: full cross-process RPC→journal→ACK and finality/reorg closure; PX1.3 historical snapshots; PX6.1 integral acceptance; external RPC and E2E (0/46). Historic estimate 82% implemented / 18% pending.
