# PhaseX impl26 — Iter1991–1993 canonical retry scheduling

## Finding

The unsigned `Fail` transition wrote `next_attempt_at` using SQLite `strftime('%Y-%m-%dT%H:%M:%fZ')`, producing a millisecond-spelled timestamp that did not necessarily match the canonical UTC RFC3339Nano representation required by the recovery validators. A legitimate retry could therefore be rejected by the next strict recovery pass.

## Fix and boundaries

Compute `next_attempt_at` in Go from the transaction's observed `retry_count` and a single UTC `now`, persist via `formatTime`, and guard the UPDATE with the observed retry count. Preserve signed-attempt and transaction exclusions, reconciliation fence, and rollback on failure. Reject corrupted counters that could overflow duration arithmetic.

## Offline evidence

- `TestFail1991PersistsCanonicalRetryDeadline`: PASS.
- `TestFail1992RetryAndTerminalDeadline`: PASS.
- `TestFail1993RejectsOverflowingRetryCounter`: PASS.
- Focused pre-existing sending exit and stuck sending regressions: PASS.

No full general/race suite or real-chain certification is claimed. Keep this differential **NO APLICAR** pending broader acceptance.
