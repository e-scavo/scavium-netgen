# Implementation 26 — cumulative iterations 481–483: payout acknowledgement fencing

## 481 — atomic reconciliation fence on Ack

`Store.Ack` now checks the reconciliation lease **inside the same SQLite transaction** that updates `requests`, inserts `transactions`, and resolves signed journal evidence. A concurrent operator reconciliation lease must not be bypassed by a delayed sender acknowledgement. Missing store, DB, nil context, and cancelled context fail before mutation.

## 482 — immutable transaction identity across resolved journal history

`Ack` compares the supplied transaction hash with the signed attempt for the claim **whether or not `resolved_at` is populated**. Previously a resolved journal row was ignored, allowing a late/stale Ack to associate an inconsistent transaction with a `sending` claim. Dry-run/legacy claims without signed attempts retain the existing zero-hash behavior. No automatic broadcast, nonce release, or requeue was introduced.

## 483 — regression coverage

`ack_fence_history_iter483_test.go` covers active lease rejection, preservation of `sending`, release followed by successful acknowledgement, mismatch against resolved signed history, and invalid entrypoints. These tests require execution under Go >=1.24; this environment has Go 1.23.2, so tests are **not certified**.

## Remaining blockers

- Execute full `go test -count=1 ./... -timeout 300s`, race tests and build with Go >=1.24.
- Exercise multi-process lease/ack race, crash/restart, canonical receipt reorg, ambiguous RPC and live EVM integration.
- Complete remaining PhaseX X.1–X.7 acceptance criteria.

Do not apply to production until tests and operational review pass. The implementation number remains **26**.
