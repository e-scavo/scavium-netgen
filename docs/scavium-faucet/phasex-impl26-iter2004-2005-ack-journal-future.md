# Impl26 Iter2004–2005 — Signed journal future chronology

Production change: `Ack` refuses canonical signed journal timestamps that occur after a single captured UTC bound. Existing canonical format and chronology checks remain intact.

Tests: `TestAck2004RejectsFutureSignedJournalEvidence` covers future preparation and resolution with rollback and repair. `TestAck2005RejectsCommittedFutureJournalFromOtherConnection` verifies persisted corruption from a second SQLite connection and recovery after repair. Focused Go and race suites passed.

No live blockchain/Wallet testing, full suite or formal E2E certification is claimed.
