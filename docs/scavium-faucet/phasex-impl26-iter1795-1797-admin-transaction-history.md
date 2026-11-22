# Impl26 1795-1797: transaction history fences on administrative claim transitions

## Baseline and scope

The installed baseline remains iteration 1619. This document accompanies the cumulative 1620-1797 differential and is not a request to deploy it yet.

## 1795: administrative retry and cancellation

`AdminRetryClaim`, `AdminCancelClaim`, and the audited equivalents in `authority_activation.go` previously excluded `signed_transaction_attempts` but did not exclude `transactions`. A partially reconstructed database could therefore contain durable payout evidence without a signed journal entry, permitting an unsafe administrative status transition. All four SQL UPDATE predicates now reject a matching `transactions.request_id` in the same SQLite transaction. Existing no-history semantics are unchanged.

`admin_tx_history_iter1795_test.go` covers the four paths and verifies that the original status remains unchanged.

## 1796: legacy status rejection

`UpdateClaimStatus` previously permitted rejecting an unsigned `received` or `queued` claim even when `transactions` already contained payout evidence. The conditional UPDATE now checks both journals atomically. `claim_status_tx_history_iter1796_test.go` covers both source states.

## 1797: validation and limits

Focused tests passed with `go test -count=1` for the new regressions and selected historical administrative tests. The full SQLite package run and a separate focused `-race` run exceeded the execution window, so neither is certified here. Global suites and offline acceptance are also outstanding. These changes are safety fences, not a complete resolution of multiprocess recovery, chain finality/reorg, or on-chain authority.

## Remaining scope

Cross-process payout fencing and recovery, SQLite/in-memory contract parity, chain finality/reorg and on-chain authority, missing PhaseX witnesses, and full normal/race/offline acceptance. Historical completion estimate remains 82%, pending 18%, without a refreshed contract audit.
