# Implementation 26 — Iterations 1705–1708

## 1705 — Watcher sent chronology

Reproduced a production gap: `ListPendingTransactions` returned a sent claim with a future `requests.updated_at` timestamp. The regression failed before the fix. Added a full-inventory, single-snapshot chronology check prior to selecting the watcher page.

## 1706 — Cross-record and global chronology

The same read transaction now rejects malformed timestamps, future creation/update timestamps, reversed request/transaction chronology, and transactions created before their requests. Tests cover corrupt entries outside the selected `LIMIT` page. The test fixture uses an actual earlier-than-claim date for inverted chronology scenarios.

## 1707 — Signed journal fence precedence

Expanded watcher regression exposed an existing failure: `FailTransaction` evaluated sent chronology before the unresolved-signed fence, returning a chronology/no-row error for a `sending` claim with an unresolved signed attempt. The unresolved-signed fence now runs first, preserving the explicit `ErrUnresolvedSignedTransaction` fail-stop contract. No payout is finalized.

## 1708 — Validation and remaining limitations

Offline focused watcher/terminal regression suite passed under `-race`; selected watcher suites passed twice under `-race`; config, chain, and frontend passed normal tests. These results do not certify the full SQLite package, the global normal/race suite, or offline acceptance 1576. Further work remains on multiprocess fencing, reorg/finality, on-chain authority, in-memory parity and full acceptance.

The ZIP remains cumulative relative to the complete 1619 baseline; it must not be applied until the user explicitly chooses to apply the accumulated changes.
