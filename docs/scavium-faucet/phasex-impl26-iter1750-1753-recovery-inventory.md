# Implementation 26 — Iterations 1750–1753

## Recovery inventory hardening

`ListStuckSending` now rejects unsigned `sending` reservations whose canonical amount exceeds the EVM `uint256` limit. The validation scans the full unsigned inventory within a single SQLite read snapshot, before age filtering and pagination. This prevents an off-page corrupted reservation from being silently excluded.

The same inventory now validates SQLite storage classes of `amount_wei`, `retry_count`, and `token_decimals`, because driver scans can coerce BLOB data to Go strings or numbers. Signed attempts remain excluded from the unsigned recovery path and must use the signed reconciliation workflow.

## Regression reliability

`TestStuckPrecision1050ExcludesFutureSubmillisecond` used a 2ms future timestamp, which can expire under race instrumentation before the function executes. Its future-time check now uses a 2s margin. The independent submillisecond sorting test remains intact.

## Evidence

- Focused unsigned recovery and watcher regression matrix: `go test -race -count=2 ... -run 'TestStuck|TestListStuck|TestWatcher1740|TestWatcher1744'`: PASS.
- Full SQLite package: attempted, timed out; no complete PASS claimed.
- Global normal/race and offline acceptance 1576: not certified by this increment.

## Deployment

Cumulative differential patch relative to installed iteration 1619; do not apply until further milestones and acceptance evidence have accumulated.
