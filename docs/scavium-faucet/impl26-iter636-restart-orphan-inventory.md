# PhaseX implementation 26 — iterations 634–636

## 634 — global orphaned sent transaction detection

`ListPendingTransactions` now checks, inside the existing SQLite read snapshot, for `transactions.status='sent'` whose parent request is absent or no longer `sent`. Previously the request-driven checks could not see these rows, allowing inconsistent payout evidence to be ignored indefinitely. An inconsistency fails closed before RPC receipt queries; no automatic resend or nonce reuse is introduced.

## 635 — durable close/reopen regression matrix

New `watcher_restart_inventory_iter636_test.go` exercises on-disk SQLite with three separate close/reopen cycles for each of: orphaned sent transaction, missing transaction, malformed hash, and signed-journal hash mismatch, plus a valid control. The first and second request have distinct hashes to prevent the cross-request duplicate guard from masking the intended fault. Every invalid scenario expects no pending page and an error.

## 636 — cumulative review

The new orphan check runs in the same read transaction as global request/transaction inventory, cross-page hash checks, journal reconciliation and page retrieval. It is not a distributed lock and cannot prevent changes after the snapshot closes. Go 1.24+ compilation, race, full integration, RPC ambiguity and chain reorganization tests remain mandatory before operational deployment.
