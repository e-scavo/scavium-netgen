# PhaseX impl26 — Iter1983–1985: direct unsigned sending exits

The direct `ReleaseUnsentClaim` and `Fail` transitions share `validateSendingEvidence1685`. Prior to this block, `ListStuckSending` validated canonical UTC chronology and retry deadlines, but callers of direct transitions did not enforce the identical representation/storage-class checks. This could allow a malformed persisted reservation to be mutated without consulting the inventory.

1983 adds canonical `created_at`/`updated_at` and TEXT checks. 1984 confirms `Fail` uses the gate. 1985 extends the gate to optional `next_attempt_at` (NULL or canonical UTC TEXT). SQLite transaction fencing and signed-history predicates remain unchanged.

## Evidence

- `TestReleaseUnsent1983RejectsNoncanonicalOrBlobChronology` PASS (2 cases)
- `TestSendingExit1984FailRejectsNoncanonicalChronology` PASS
- `TestSendingExit1985RejectsMalformedRetryDeadline` PASS (2 cases)
- `TestStuckSending` selection PASS
- Full SQLite package timed out; no conclusion. General/race/E2E not certified.
