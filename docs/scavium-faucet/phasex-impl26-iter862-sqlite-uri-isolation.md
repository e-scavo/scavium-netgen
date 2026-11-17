# Implementation 26 — Incremental 862: SQLite URI fragment isolation

## Root cause

Go testing.TempDir preserves `#` in generated subtest directory names (e.g. `#00`). The prior sqliteDSN constructed `file:` URI strings by concatenating the raw filesystem path. SQLite interprets `#` as a URI fragment separator, so the database path is truncated and test subcases can operate on the same unexpected file. This explains the pre-existing `requests.id` in the supposedly fresh fixture and why changing the claim ID in 861 did not solve it.

## Correction

sqliteDSN now percent-encodes the filesystem path through net/url before appending the existing optional query pragmas. This fixes paths containing `#`, spaces, and `%`, without altering the production database schema or the payment state machine. The 861 diagnostic remains in place. Added TestSQLiteDSN862ReservedFragmentKeepsIndependentDatabases and a verifier that repeats the 852 and 862 regressions 20 times.

## Validation

Formatting and shell syntax checked in the packaging environment. Go 1.24+ compilation, repeated regression, vet, full suite and race suite must be executed on the developer's Go toolchain. Apply only to the existing 861 working tree; this is a partial delta, not a cumulative archive from 827.
