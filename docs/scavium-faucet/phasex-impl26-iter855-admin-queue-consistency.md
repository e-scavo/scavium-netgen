# PhaseX impl26 — iteration 855: administrative queue consistency

## Finding

`AdminQueueCounts` used `julianday(next_attempt_at) <= julianday(now)` for ready claims, but lexical string comparison `next_attempt_at > now` for delayed claims. RFC3339Nano timestamps with fractional seconds or timezone offsets are not lexicographically ordered by instant. This could make the dashboard report incorrect delayed counts and break the invariant `queued = ready + delayed` for parseable timestamps.

## Correction

Both comparisons now use SQLite `julianday`, preserving the established ready-query semantics. Four administrative read entrypoints now validate nil/uninitialized stores and nil/cancelled contexts before database access. Added regressions covering offset and fractional timestamps, and invalid boundaries.

## Verification status

Formatting, shell syntax and ZIP integrity can be checked locally. Go tests require the project's Go 1.24 toolchain; they must not be marked PASS until executed.
