# PhaseX impl26 / incremental 856: atomic queue dashboard snapshot

Base: full 827 plus cumulative 855. Implementation number remains 26.

## Finding

`AdminQueueCounts` previously executed three separate SQL queries: one grouped status query, one ready count, and one delayed count. Concurrent workers could update a request between queries, yielding inconsistent totals. Moreover, SQLite `julianday` returns NULL for malformed timestamps, leaving such queued rows in neither ready nor delayed totals.

## Change

One grouped SQL statement now returns status counts, ready, and delayed values from the same SQLite statement snapshot. Invalid non-NULL `next_attempt_at` values are classified as delayed (never ready). This ensures `ready + delayed = queued` for a stable statement snapshot and prevents malformed scheduling values from being reported as ready. It does not repair invalid persisted schedules; operational remediation remains necessary.

## Validation

Regression: `TestAdminQueue856SingleSnapshotPartitionsInvalidSchedules`; existing `TestAdminQueue855CountsCompareInstants`. Run `bash scripts/verify-impl26-iter856.sh` with Go >=1.24. Live-chain acceptance remains deferred. Do not claim Go tests pass until run.
