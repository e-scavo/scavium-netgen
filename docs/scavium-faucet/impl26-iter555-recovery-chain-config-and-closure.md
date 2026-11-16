# PhaseX implementation 26 — cumulative iterations 553–555

## Scope and safety

- 553: fail closed if a live recovery callback is configured with a non-positive Chain ID. This is a **configuration** check, not a substitute for checking the RPC's live Chain ID.
- 554: regression tests reject zero and negative Chain IDs even when the signed journal is empty.
- 555: regression test preserves valid empty-journal fenced startup behavior.

## Why this is not X.5 closure

A syntactically valid Chain ID does not prove the RPC endpoint is on the expected network. The selected production RPC is checked during client construction, and the sender checks during preparation, but a real acceptance suite must still verify endpoint changes, persistent recovery across process restarts, ambiguous RPC outcomes, canonical confirmations and reorgs, and cross-process single-writer behavior.

## Blocking validation

The execution environment has Go 1.23.2, while go.mod requires Go >= 1.24. The new regression tests are not marked passing. Run full test, race, build and EVM acceptance on a compatible toolchain before applying to production.

## Important outstanding design risk

The renewing SQLite reconciliation lease protects reconciliation passes; it is **not** a process-lifetime exclusive lease over every live sender instance. PendingNonceAt is not a distributed nonce lock. Production deployment must ensure a single writer per funded account, or add a durable lease/ownership protocol covering the entire send lifecycle and recovery, with fencing enforced by every state transition.

No automatic requeue, nonce release or rebroadcast is authorized by these changes.
