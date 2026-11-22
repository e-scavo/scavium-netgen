# PhaseX impl26 — Iterations 1816–1817: administrative queue retry readiness

## Iteration 1816
`AdminQueueCounts` previously classified queued retry readiness with SQLite `julianday()` comparisons. SQLite rounds fractional timestamps and can treat a retry scheduled one nanosecond in the future as ready. The implementation now reads `status,next_attempt_at` in one SQLite SELECT (single statement snapshot), counts statuses in Go, and compares RFC3339Nano instants with `time.Time` precision. NULL means ready; malformed non-NULL retry timestamps remain delayed (fail closed). No payout transition is authorized by this reporting function.

Witness `TestAdminQueue1816NanosecondRetryBoundaryAndOffsets` checks future nanosecond, past offset, equality and malformed timestamp.

## Iteration 1817
Witness `TestAdminQueue1817SecondRolloverAndStatusIsolation` checks second rollover, offset equivalence and exclusion of sending records from ready/delayed totals.

## Validation and limitations
Focused normal tests 1816–1817 plus existing `TestAdminQueueCountsAndListAdminQueueClaims`: PASS. Focused race test attempted but interrupted by execution timeout; no race PASS claimed. Full SQLite and full repository suites remain pending. This changes administrative reporting, not payout execution, and does not close the contractual fencing, finality, journal, or authority requirements. Historical 82%/18% unchanged; 0/46 formal E2E certified.
