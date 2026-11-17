# PhaseX implementation 26 — incremental 896

## Scope

Cumulative overlay on complete iteration 864 (includes 865–895). Keep implementation number 26.

## Finding

SQLite `julianday()` accepts calendar-impossible values such as `2026-02-30T00:00:00Z` and incomplete date-only values. Previous SQL-only validation could treat such values as durable preparation or resolution evidence.

## Change

`rejectMalformedSignedResolution878` retains its SQL storage-class/chronology guard, then validates every journal timestamp using Go `time.Parse(time.RFC3339Nano)` and checks resolved time is not before prepared time. This shared gate is used by payout preparation, unresolved count, individual signed lookup, signed listing and recovery preflight, within their existing SQLite transactions. Invalid evidence fails closed; no retry or RPC broadcast is authorized.

## Regression

`TestSignedTimestamp896RejectsSQLitePermissiveDatesAcrossRecovery` covers impossible resolved/prepared dates and date-only strings; asserts SQLite itself accepts the fixture, all recovery paths reject it and preflight does not publish a new count.

## Acceptance

`bash scripts/verify-impl26-iter896.sh` on Go >=1.24. The current container has Go 1.23.2 and cannot run the project suite. Race, E2E blockchain, process-kill and cross-process tests remain pending. Application deferred. Historical X.5 97%, PhaseX 82% unchanged.
