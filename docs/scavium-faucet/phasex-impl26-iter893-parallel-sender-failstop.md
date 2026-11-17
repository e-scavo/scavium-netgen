# PhaseX / Implementation 26 / Iter893: concurrent sender fail-stop

Base: full Iter864 plus cumulative Iter865–892. This increment remains cumulative over Iter864.

## Added regression coverage

- `TestSender893ParallelClaimsCannotEscapeAmbiguousBroadcast`: after one ambiguous RPC send, 24 simultaneous claims must all be blocked, even after the RPC provider recovers. No additional nonce reads, journal writes or broadcasts are allowed.
- `TestSender893ParallelClaimsCannotEscapeJournalFailure`: after an uncertain journal commit, 24 simultaneous claims must all be blocked even after the journal fixture returns to service.

These regressions exercise sender locking and durable-uncertainty latches under goroutine contention. They do not simulate an actual process kill, cross-process sender ownership or real RPC. No production authorization or broadcast behavior was modified.

## Acceptance status

Go 1.24+ and `-race` must run before acceptance. The current authoring environment has Go 1.23.2, so the new tests have not been executed. `gofmt`, Bash syntax and ZIP CRC are structural checks only. Do not apply the incremental yet.

## Next

Cross-process crash/restart between durable journal COMMIT and RPC submission; durable reconciliation and lease/fencing ownership; RPC ambiguity and canonical reorg; complete Go/race/E2E acceptance.
