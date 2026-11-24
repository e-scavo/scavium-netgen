# SCAVIUM Faucet — impl26 handoff iter2285–2288

## Base and packaging
- Applied immutable baseline: iter2242. Cumulative differential: iter2243–2288 (includes all earlier changes). Do not apply until integrated closure; **NO APLICAR**.
- Go 1.23.2 offline dependency bundle `scavium-go123-dependencies-impl26-v2.zip` (166 modules), GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local. Do not change go.mod or TTL semantics.

## Changes
- 2285: Ack protects all reconciliation observations from trigger tamper, including NUL/BLOB/insert/delete.
- 2286: Ack protects exact reconciliation lease authority row and SQLite storage types.
- 2287: SIGKILL + takeover/release + forged lease trigger is rejected atomically.
- 2288: SIGKILL + takeover/release + injected observation trigger is rejected atomically.
- Files: store.go, ack_observation_integrity_iter2285_test.go, ack_lease_integrity_iter2286_test.go, ack_sigkill_evidence_iter2287_test.go, audit and this handoff.

## Verified
- Normal Ack2285-2288 PASS; `-race` Ack2270-2279 and Ack2281-2288 PASS.
- Full suite and real Wallet/blockchain E2E NOT run (deferred until implementation closure).

## Next task iter2289+
- Broaden SIGKILL/real multiprocess crash windows at journal resolution and transaction insert, concurrent Ack exactly-once, and finality/reorg invariants.
- Profile O(N) snapshots for large historical tables; optimize only with equivalent exact fail-closed guarantees.
- SQLite/in-memory parity and X.1-X.7 transversal acceptance. Update audit append-only and package only changed/new files relative to 2242.
- Conservative historical estimate 82% done / 18% remaining, not a measured certification.
