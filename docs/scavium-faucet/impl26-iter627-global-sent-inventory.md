# Implementation 26 — iterations 625–627: global sent inventory fail-stop

## 625 — Global evidence integrity

The SQLite receipt watcher now checks every `sent` request for exactly one matching `sent` transaction before selecting its limited page. Previously a sent request without a transaction was invisible to the INNER JOIN; multiple transaction rows for the same request could be hidden behind the page limit. The new preflight rejects both, plus mismatched transaction status, before RPC receipt inspection. This is diagnostic only; it never rebroadcasts or requeues.

## 626 — Deterministic page and regression cases

Pending transactions are returned in transaction-id order. Regression tests cover missing, duplicated and wrong-status evidence beyond the first selected page and an intact inventory. A duplicate-hash fixture is avoided because the database enforces unique transaction hashes.

## 627 — Consolidation and limitations

This is an additional full-table preflight per watcher poll; it trades query cost for fail-closed integrity. The check and subsequent receipt processing are not one SQLite snapshot and do not provide distributed fencing. The existing live ownership guard remains required. This does not close RPC ambiguity, crash/restart E2E, reorg testing or multi-host signer exclusivity. Run Go 1.24+ tests, race and live integration before deployment.
