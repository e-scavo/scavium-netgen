# Impl26 iterations 1698-1700: terminal chronology fences

Base installed by operator: complete 1619. This cumulative differential ZIP includes 1620-1700; do not apply until instructed.

## 1698: sent request chronology

Terminal operations overwrote `requests.updated_at` before validating immutable claim evidence. The pre-update `validateTerminalChronology1698` now rejects unparsable, inverted, or future `created_at`/`updated_at` values, using a single timestamp for validation and the terminal write. This runs inside the same transaction for observed confirm/fail and compatibility confirm/fail, before any status changes.

## 1699: sent transaction chronology

The same pre-update fence now also checks `transactions.created_at` and `transactions.updated_at`, which terminal operations otherwise overwrite. A missing sent transaction fails closed. Both request and transaction evidence must be valid before either can transition.

## 1700: regression and verification

New 1698 and 1699 tests exercise four terminal routes times four corruption variants each (32 subtests), and assert claim and transaction remain `sent` on rejection. Focused terminal tests passed twice under Go race detector; config, chain and frontend packages passed normal Go tests. The full SQLite suite, global suites and offline acceptance 1576 are not certified by this iteration. No real chain or wallet operations performed.

Remaining priorities: multiprocess fencing/recovery, finality/reorg, authority, SQLite/in-memory parity, four PhaseX witness gaps and complete acceptance.
