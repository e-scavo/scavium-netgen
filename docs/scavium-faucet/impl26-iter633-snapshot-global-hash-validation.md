# PhaseX implementation 26 — iterations 631–633

## 631 — SQLite snapshot for watcher inventory
`ListPendingTransactions` now executes global sent-claim cardinality checks, cross-page duplicate hash checks, signed-journal matching, and page retrieval in one read transaction. This prevents a concurrent SQLite writer from changing the evidence between the checks and selected rows. This is a consistent read snapshot, **not** a guarantee that the state remains unchanged after return; terminal writes and exclusive signer fencing still matter.

## 632 — Global persisted hash validation
Before applying LIMIT, the store rejects missing, wrong-length, non-hex, prefix-less, and zero hashes in all sent transaction rows. This closes a pagination gap where an invalid hash outside the selected page could otherwise remain undetected. No automatic retry or nonce reuse was introduced.

## 633 — Regression coverage and verification
Added tests for invalid hashes outside the selected page and a valid mixed-case hexadecimal representation. Formatted with gofmt. Go test execution remains unverified until a Go 1.24+ toolchain is available. Integration/reorg and multi-host exclusive signing remain P0.
