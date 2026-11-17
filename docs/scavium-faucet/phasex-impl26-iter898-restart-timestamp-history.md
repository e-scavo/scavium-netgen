# Implementation 26 — Iteration 898: historical chronology across physical SQLite reopen

## Scope

Regression `TestRecovery898HistoricalTimestampCorruptionSurvivesPhysicalReopen` exercises a real on-disk SQLite database containing a valid unresolved sending claim and an unrelated resolved signed attempt whose `resolved_at` precedes `prepared_at` by one nanosecond. The test closes and reopens SQLite three times, requires the preflight to reject the complete inventory without publishing a count, and checks that the active claim stays `sending`. It then repairs the historical timestamp and requires the read-only inventory to become available again.

This is an integration regression for database reopen, not a process-kill or real-chain E2E test. No production logic was changed. Execute the test with Go >= 1.24 before considering the block accepted.
