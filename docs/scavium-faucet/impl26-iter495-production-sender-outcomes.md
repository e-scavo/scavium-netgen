# Implementation 26 — cumulative increment 495: production sender outcomes

Baseline: complete repository increment 421. This document accompanies the cumulative 422–495 patch.

## Internal iterations

- **493:** When canonical recovery is configured, any sender error is treated as potentially post-broadcast, including an unclassified error without a hash. The claim stays `sending`; `Fail` is not called, and the worker stops for reconciliation. This intentionally changes production-mode semantics only. Dry-run / opt-out workers retain their existing handling of ordinary errors.
- **494:** When canonical recovery is configured, sender success with a zero transaction hash is rejected before `Ack`. No journal resolution, acknowledgement, requeue, or second send occurs.
- **495:** Added focused regression coverage for generic errors, zero-hash success and normal hash-bearing success. Updated existing preflight worker test doubles to return a realistic nonzero transaction hash, rather than dry-run's zero hash.

## Safety / operational trade-off

This is deliberately fail-closed. A real sender can fail before signing, but without a trusted explicit pre-broadcast error protocol the worker cannot prove that from an arbitrary error string. Production operators must inspect the durable journal and on-chain canonical receipts before any manual recovery. No automatic rebroadcast, nonce release, or requeue is introduced.

## Validation limitations

The environment contains Go 1.23.2 while `go.mod` requires Go >= 1.24.0. `gofmt` and ZIP CRC checks can run, but Go unit tests, race tests and EVM integration cannot be certified here. Do not deploy until a Go 1.24+ test suite and restart/ambiguous-RPC acceptance pass.
