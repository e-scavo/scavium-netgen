# Implementation 26 — Internal iterations 709–711

## 709 — Cross-claim signer/nonce fencing

`InspectJournal` now rejects a complete unresolved signed-journal snapshot containing distinct claim IDs and transaction hashes but the same `(chain ID, sender address, nonce)` tuple. The collision is detected before any chain RPC. A signer cannot safely have two independently payable signed attempts for the same chain nonce; even if one eventually wins on chain, the competing durable claim must be investigated rather than implicitly certified.

## 710 — Cancellation after RPC inspection

After each per-record inspection, check the context again before appending a report. An RPC adapter that cancels its context while returning a response must not cause a partial report to be returned.

## 711 — Regression tests and cumulative review

Added tests for two independently signed transactions from one key using the same nonce, and cancellation inside the RPC receipt lookup. Existing tests continue to exercise different senders/nonces, valid pending records, and per-record metadata failures. No automatic rebroadcast, nonce reuse, or journal mutation was introduced.

## Acceptance limitations

Static formatting and cumulative ZIP integrity can be checked here. Functional `go test`, `go test -race`, build, and end-to-end restart/reorg tests require Go >=1.24 and a suitable EVM test environment. This is not production sign-off.
