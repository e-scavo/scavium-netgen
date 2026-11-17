# PhaseX implementation 26 — incremental 897

Base: full implementation 26 at incremental 864; cumulative changes 865–897.

## Internal passes

1. Revisited strict RFC3339Nano journal validation introduced in 896 and its shared read/preflight gates.
2. Reproduced SQLite `julianday` precision loss: resolution one nanosecond earlier than preparation compares as equal in SQLite.
3. Added regression `TestSignedTimestamp897RejectsSubmillisecondReversal`: fail closed on inverted nanosecond chronology, preserve caller count on preflight failure, reject lookup/count, and accept corrected history.
4. Added positive regression `TestSignedTimestamp897AcceptsEquivalentOffsetsAndNanosecondForwardOrder`: prevent accidental rejection of equal instants represented in different RFC3339 offsets or forward one-nanosecond resolution.
5. Formatted Go, checked Bash syntax, and rebuilt cumulative archive relative to 864.

No production change: 896 already checks chronology with parsed Go instants. The new tests target an otherwise untested boundary in that correction.

## Acceptance status

The container Go version is 1.23.2 while go.mod requires 1.24+. New Go tests are not executed; neither compile nor runtime PASS is claimed. `scripts/verify-impl26-iter897.sh` runs these tests with race and delegates to the full prior incremental chain on a compatible host.

Recommendation: **WAIT** for cumulative Go 1.24+ and race validation, crash/restart across independent processes, RPC ambiguity and E2E blockchain acceptance.
