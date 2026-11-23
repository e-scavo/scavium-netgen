# Iter2034–2036 — Terminal chronology storage-class fence

**Subsystem:** PhaseX, SQLite finality/reorg terminal receipt transitions.

## Finding
SQLite `BLOB` timestamps can scan into Go strings and pass the existing timestamp parser. The terminal chronology check must validate the underlying SQLite storage class before authorizing a terminal transition.

## Changes
- Iter2034: `validateTerminalChronology1698` reads `typeof(created_at)` and `typeof(updated_at)` on both `requests` and `transactions`; requires `text`. Eight observed confirm/revert adversarial tests with repair.
- Iter2035: eight adversarial tests on legacy `ConfirmTransaction` and `FailTransaction` entrypoints.
- Iter2036: committed corruption from a second SQLite connection, rejection and repair.

## Evidence
Focused normal tests and focused race tests PASS (Go offline cache). Full SQLite, general Go and general race suites not run in this block. Blockchain and Wallet E2E deferred.

## Remaining
Broader finality/reorg and multiprocess closure, authority X.7, parity in-memory/SQLite, full suites, E2E acceptance. No claim of subsystem completion.
