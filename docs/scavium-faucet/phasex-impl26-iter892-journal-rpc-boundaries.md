# PhaseX implementation 26 — incremental 892

## Scope

Cumulative over complete implementation-26 ZIP 864; builds on incremental 891. Implementation number is unchanged.

This iteration adds sender-level regressions for three safety-critical transitions around the signed-journal / RPC boundary:

1. A signed journal write reports an ambiguous commit result. The sender must retain the nonce and block later payouts even if the journal later appears healthy.
2. Cancellation occurs immediately after a successful durable signed-journal write. The sender must not broadcast, release the nonce, or retry on a fresh context.
3. The first RPC submission returns an ambiguous error. Even if the provider recovers and the nonce manager is reset, the sender must not submit again without reconciliation.

Each test checks journal invocation counts, broadcast counts, nonce reservation, and lack of nonce reseeding after the fail-stop latch. These are deterministic sender-level tests using controlled collaborators; they are **not** process-kill, real-RPC, or physical SQLite restart tests. Existing integration tests from iterations 888–891 cover related restart and rollback scenarios, but their execution is still pending.

## Validation

- `gofmt`: performed on new test source.
- `bash -n scripts/verify-impl26-iter892.sh`: passed.
- `go test`: requires Go >= 1.24, unavailable in this execution environment; do not mark the tests PASS until run on a supported toolchain.
- ZIP CRC: check during packaging.

## Next

Run `bash scripts/verify-impl26-iter892.sh` with Go >= 1.24 and the race suite; resolve any regressions before recommending application. Then extend physical process termination, SQLite persistence, fencing transfer, RPC ambiguity, reorg/finality and end-to-end double-payout testing.
