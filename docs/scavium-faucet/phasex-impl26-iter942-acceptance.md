# PhaseX implementation 26 — iteration 942 acceptance

Baseline applied: 930. Incremental 942 includes 931–942 cumulatively.

## New coverage

`TestRecovery942InitialBroadcastCrashAndAmbiguousRestart` starts a distinct OS process after a durable signed attempt exists, kills it at the initial RPC boundary (exit 74), then reopens the same physical SQLite database. It tests unavailable receipt, orphaned receipt and canonical receipt, asserting zero premature proofs, preservation of the unresolved journal, eventual exactly-once confirmation and zero rebroadcast.

**Scope limitation:** this is a boundary-level subprocess simulation; it does not yet kill the actual production `EthSender.Send` inside `SendTransaction`. A production sender crash harness remains a high-priority acceptance gap. No production code was changed in iteration 942.

## Local checks

Go 1.23.2, offline dependencies, `GOPROXY=off` after restoration. `go mod verify` PASS after `go mod download all` via local file proxy. New regression 10 repetitions PASS; related `TestSender940` PASS; package-specific `go vet` PASS. `-race` attempted but did not finish before tool timeout. Full suite not run to completion.

## Operator validation

Run `bash scripts/verify-impl26-iter942.sh` from the repository root. Do not claim full acceptance until the full suite and race suite pass.
