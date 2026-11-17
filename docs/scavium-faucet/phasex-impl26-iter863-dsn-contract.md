# Implementation 26 / incremental 863 — SQLite DSN compatibility

## User-reported evidence

The user's `verify-impl26-iter862.sh` run passed the repeated URI-isolation regression and `go vet ./...`, but failed the full suite in `TestSQLiteDSNAppendsBasePragmasAfterCustomQuery` (`store_test.go:26`). The prior change used `url.URL{Scheme:"file", Path:path}.String()` and changed the existing `file:/tmp/...` representation to `file:///tmp/...`. The race suite did not run because the verifier uses `set -e`.

## Correction

Construct `file:` plus `(&url.URL{Path:filePath}).EscapedPath()` to retain the historical DSN format while escaping `#`, `%`, spaces and other reserved path characters. Preserve custom query string ahead of WAL and busy-timeout pragmas. The existing 862 isolation test and pre-existing DSN contract test are both retained; add a 863 matrix for representation and encoding. This change is limited to SQLite DSN creation and tests, with no changes to payout or recovery logic.

## Validation status

Formatting and shell syntax are checked in packaging environment. Go 1.24+ tests and race are NOT executed here (packaging environment has Go 1.23.2). Run `bash scripts/verify-impl26-iter863.sh` on user's Go 1.24+ environment. Do not claim all tests passed until the user confirms.
