# PhaseX implementation 26 — internal iterations 658–660

- **658**: fail closed on a `sent` transaction whose parent request status is SQL NULL. SQLite's `<>` evaluates to NULL for this case, so the previous LEFT JOIN orphan predicate could miss it.
- **659**: reject signed-journal `prepared_at` and non-NULL `resolved_at` values that are TEXT but blank or not recognized as a timestamp by SQLite. Apply this both in the global pending inventory snapshot and inside terminal write transactions. This supplements storage-class checks, without claiming full RFC3339 validation.
- **660**: add persistent SQLite close/reopen regression tests for malformed journal times outside the selected watcher page, four terminal methods and orphaned sent evidence.

No automatic retransmission, requeue, or nonce reuse. The journal's raw signed payload is not cryptographically revalidated by this SQL timestamp check. Integration tests and race tests remain required with Go >= 1.24; this runtime has Go 1.23.2.
