# Implementation 26 / Iteration 1050 — stranded recovery timestamp precision

## Changes

- `ListStuckSending` now evaluates the full persisted RFC3339Nano `updated_at` timestamp in Go rather than accepting SQLite `julianday` millisecond-rounded cutoff comparisons.
- The candidate selection sorts by the exact persisted instant, with ID tie-breaking, before applying the result limit. This prevents a newer reservation with a lexically smaller ID from displacing an older reservation in the same rounded millisecond.
- Rejects negative `stuckAfter` values instead of treating future reservations as stranded.
- Keeps the signed-history exclusion and existing read-only behavior intact; does not authorize retries, rebroadcasts or release of nonces.

## Verification

- New precision and chronological selection regressions, plus historical stuck-sending and received-recovery tests.
- The focused suite passed 3 repetitions during development and the iter1050 verifier was run 5 times.
- Independent `chain`, `admin`, `httpapi`, and `faucet` package tests passed.
- Full SQLite/global/race acceptance remains outstanding.

## Remaining

- Multi-process lease handoff/fencing, durable signed-journal reconciliation, canonical reorg/finality evidence, X.7 authority closure and cross-phase acceptance X.1–X.7.
- Do not apply the incremental yet; it is a cumulative implementation checkpoint, not a certified release.
