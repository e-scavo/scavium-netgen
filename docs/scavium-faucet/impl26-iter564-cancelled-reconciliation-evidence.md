# PhaseX implementation 26 — iterations 562–564

## 562 — Cancelled receipt lookups
`InspectSignedAttempt` now rejects a late `ethereum.NotFound` after context cancellation. A cancelled RPC must not be interpreted as an unresolved-but-successful inspection. Typed-nil RPC clients, nil contexts and oversized durable payloads are rejected before RPC.

## 563 — Cancelled height/header lookups
The inspection rejects chain height or canonical-header evidence obtained after cancellation, rather than reporting confirmation from a cancelled operation.

## 564 — Persisted payout boundary and regressions
`InspectPersistedPayout` rejects nil/cancelled contexts and typed-nil RPC clients before decoding durable signed bytes, and rejects canonical header results received after cancellation. Added focused regression tests covering late receipt NotFound, late chain height and invalid/cancelled dependencies.

## Safety / limits
All changes are read-only inspection guards. They do not grant retries, nonce reuse, requeue or rebroadcast. Canonical reconciliation after restart, process-wide single writer, reorg scenarios and Go 1.24+ runtime tests remain open. This is not an operational acceptance certificate.
