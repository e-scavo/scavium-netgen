# Iter1828 — Signed journal resolution chronology

The durable signed journal is a safety boundary. SQLite's `julianday()` rounds timestamps and must not be the authoritative comparator for submillisecond signed-resolution chronology. `rejectMalformedSignedResolution878` retains SQL physical-type, blank-value and parseability checks, then delegates the exact instant comparison to the existing `rejectNonCanonicalSignedTimestamps896` Go RFC3339Nano scan. This does not relax the prohibition on resolution preceding preparation.

`TestSignedResolution1828NanosecondChronology` verifies a one-nanosecond inversion is rejected, equality is accepted, and a later instant across a second boundary with a -05:00 offset is accepted. Focal tests PASS. Full SQLite suite attempted but interrupted by execution timeout, not PASS. No real EVM/Wallet tests were run. No new contractual witness is certified. Historical estimate remains 82% / 18%; do not apply.
