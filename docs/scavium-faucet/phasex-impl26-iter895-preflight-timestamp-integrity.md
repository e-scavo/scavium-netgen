# PhaseX implementation 26 — Iter895: recovery preflight signed timestamps

## Scope and source of truth

Incremental cumulative relative to full Iter864, incorporating all changes through Iter895. Implementation number stays 26. No deployment, RPC broadcast, wallet changes or database migration.

## Production correction

`inspectSendingRecoveryEvidenceWithCount886` now invokes `rejectMalformedSignedResolution878` and `rejectMalformedUnresolvedPreparation880` in the same read-only SQLite transaction as the historical identity/nonce checks and recovery inventory. Previously, journal read paths and payout preparation enforced these timestamp checks, but operator recovery preflight did not. Resolved historical entries with malformed `resolved_at`, invalid `prepared_at`, or impossible chronology could therefore escape the preflight's history validation. Likewise, malformed unresolved preparation dates were not uniformly rejected by preflight.

All failures abort the snapshot and leave the caller-provided unresolved count unchanged. No payout state is modified.

## Regression coverage

- `TestRecoveryPreflight895RejectsMalformedHistoricalTimestamps`: resolved invalid date, resolution preceding preparation, and malformed unresolved preparation. Requires read-only failure and no count publication.
- `TestRecoveryPreflight895RejectsResolvedCorruptionAlongsidePending`: one valid sending journal alongside corrupted resolved history; fail closed, then correct historical timestamp and verify one pending entry and count.

## Validation and limits

Run `bash scripts/verify-impl26-iter895.sh` under Go 1.24+; includes `-race` and previous cumulative verification. `gofmt`, Bash syntax, ZIP CRC and cumulative diff are structural checks, not functional acceptance. Go 1.24+, race, real process crash/restart, ambiguous RPC and blockchain E2E acceptance remain pending. Application deferred.
