# Implementation 26 — Iterations 1739–1741

## Production hardening

The SQLite watcher now checks durable storage classes for sent claim amount/retry count and transaction value/token decimals globally, within the same read snapshot and before paginated RPC work. Go's Scan may normalize malformed BLOB values, so numeric checks alone cannot establish persisted evidence integrity.

It also validates the SQLite types and nonnegative ranges of transaction block number and gas used globally, including sent transactions outside the requested page. Existing zero values remain permitted.

## Regression evidence

- `TestWatcher1739RejectsOffPageStorageTypeCorruption`: four BLOB storage-class variants beyond LIMIT.
- `TestWatcher1740RejectsOffPageInvalidChainCounters`: negative and BLOB block/gas values beyond LIMIT.
- Focused watcher tests: PASS.
- `go test -race -count=2` on watcher regressions: PASS.
- config, chain, frontend: PASS.
- Full SQLite package: attempted; process timed out externally without PASS. Not certified.
- Global suite and offline acceptance 1576: not certified.

## Installation

Differential cumulative ZIP is relative to the user's installed implementation 1619. Do not apply until additional milestones and acceptance evidence accumulate.
