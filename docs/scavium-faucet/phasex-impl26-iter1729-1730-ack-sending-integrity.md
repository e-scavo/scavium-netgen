# Impl26 iterations 1729-1730: Ack sending evidence

- Ack now validates persisted sending claim ID, canonical positive amount, nonnegative retry count, and creation/update chronology before transitioning sending to sent.
- Signed-attempt hash guard and reconciliation fence remain prior to evidence validation.
- A failed validation rolls back the acknowledgement and cannot write a transaction row.
- Added TestAck1729RejectsCorruptSendingEvidenceAtomically (six corruption scenarios).
- PASS: selected Ack and signed-attempt tests with -race -count=2; config, chain, frontend.
- Full SQLite suite attempted but exceeded execution limit; no PASS claimed. Global normal/race and offline 1576 remain unverified.
- ZIP is cumulative relative to baseline 1619; do not apply yet.
