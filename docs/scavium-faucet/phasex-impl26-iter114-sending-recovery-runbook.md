# PhaseX / impl26 / iter114 — Sending reservation triage (read-only)

## Scope

`Store.InspectSendingRecoveryEvidence(ctx)` inventories every `requests.status='sending'` record using a single SQLite read transaction. It returns the claim ID, update timestamp, count of signed journal entries, unresolved count, and a conservative classification. No signed transaction bytes, private keys or authorization tokens are returned. It performs no state transitions, network calls, requeues or broadcasts.

## Classifications (all require operator review)

| Classification | Local evidence | Permitted action |
| --- | --- | --- |
| `unknown_broadcast_no_journal` | No signed journal entry | Investigate historical senders, RPC, external processes and logs; **never** infer no broadcast |
| `signed_attempt_unresolved` | At least one journal entry with `resolved_at IS NULL` | Read-only RPC reconciliation of transaction hash, canonical receipt and confirmation policy; no retry |
| `signed_history_resolved_but_sending` | Journal history exists, but all entries marked resolved while request remains sending | Investigate inconsistent state, transaction outcome and reconciliation provenance; no retry |

Malformed timestamps, absent journal schema and SQL failures abort inspection. A successful inspection does not establish chain finality, prove that no transaction was broadcast, or authorize changing request state.

## Operator procedure

1. Take a protected backup of the SQLite database and identify the exact network/chain ID, RPC endpoint, worker configuration and deployment instance. Do not copy signed payloads into tickets or logs.
2. Stop payout execution through the approved operational procedure before investigating. Do not disable safety gates or edit database rows manually.
3. Obtain the read-only inventory through an approved internal diagnostic caller; this iteration adds a Store API, **not** a public HTTP endpoint or CLI. Correlate IDs and timestamps with signed journal metadata and independent transaction/RPC evidence.
4. For any signed attempt, verify hash, sender, nonce, destination, amount, chain, canonical block and confirmation depth against the intended claim. For no-journal cases, inspect legacy send paths and external processes: absence of local records is not absence of a transfer.
5. Record evidence and require explicit security/operations review before any future recovery transition. This iteration does not implement such a transition.
6. Keep startup and dequeue fail-closed while any sending reservation or unresolved signed attempt remains. Never retry automatically on timeout, missing receipt or missing journal.

## Remaining blockers

Cross-process fencing and nonce ownership, post-confirmation reorg policy, testchain/RPC acceptance, proof of non-broadcast, and safe manual recovery transitions remain open. Existing startup checks and dequeue barriers are not replaced by this diagnostic. Integration and build validation require Go >= 1.24; this delivery environment has Go 1.23.2 and cannot download the required toolchain.

## Regression tests

`TestSendingRecoveryEvidenceReadOnly114` covers all three categories and verifies that inspection does not change claim status. `TestSendingRecoveryEvidenceMissingJournalFailsClosed114` ensures an inaccessible journal fails inspection. Run from repository root:

```sh
go test -count=1 ./... -timeout 300s
go test -race -count=1 ./... -timeout 300s
go build ./cmd/scavium-faucet
```

No test PASS is asserted by this document; these commands must be executed in an environment with the required Go toolchain.

## Iter115 cumulative hardening — detached unresolved journal

The read-only inspection now refuses to return a seemingly clean sending inventory if any unresolved signed attempt is attached to a request that is no longer `sending`, or has no matching request. This check and the sending inventory share one SQLite read transaction. It does not mutate requests or signed attempts. A resolved journal associated with a non-sending request does not trigger this check.

This is **diagnostic fail-closed**, not a new global payout gate. Existing worker startup and dequeue barriers remain the runtime protections; a successful diagnostic is not proof of absence of broadcast or cross-process safety. Operator investigation must also cover unresolved signed attempts outside `sending`, including any inconsistent request status. Never clear such records or retry on the basis of this report.

Tests added: `TestSendingRecoveryEvidenceDetachedJournalFailsClosed115` (queued and sent requests with unresolved attempts), and `TestSendingRecoveryEvidenceResolvedNonSendingHistoryAllowed115` (resolved history is not a false alarm). Tests must be executed on Go 1.24+ before applying this cumulative incremental.
