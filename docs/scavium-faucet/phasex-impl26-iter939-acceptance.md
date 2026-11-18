# PhaseX implementation 26 — iteration 939 acceptance

## Cumulative baseline

The last user-confirmed applied baseline is full implementation 26 with incremental 930. Iteration 939 includes the cumulative changes from 931–939 and must be applied directly over 930.

## Added regression

`TestRecovery939ProcessCrashLeaseTakeoverAndExactlyOnce` runs a separate operating-system process that acquires the durable reconciliation fence and exits without releasing it. A successor cannot acquire the still-live lease. After the test explicitly expires the persisted lease, a successor must acquire a strictly newer generation. The dead worker's token must not confirm the payout; the successor must confirm with canonical evidence exactly once, resolve the journal and never rebroadcast. A second stale confirmation attempt must remain rejected.

This simulates worker death after fence acquisition, **not** a real crash during an in-flight RPC send. It does not establish complete multiprocess or ambiguous-send acceptance.

## Local evidence

- Go 1.23.2, local module ZIP as a file proxy for cache population, then GOPROXY=off.
- Focused subprocess test and existing 938/813 regressions: 15 repetitions PASS.
- `go mod verify`: PASS after offline cache population.
- `go vet` of SQLite package: PASS.
- `-race` attempt did not finish within the execution budget; no PASS claim.
- Full suite was not completed locally; run `bash scripts/verify-impl26-iter939.sh` on the user's machine.

## Pending

Real process death during RPC send, ambiguous send outcomes, reorg/finality, broad race and full-suite acceptance, cross-cutting X.1–X.7. Historical estimates X.5 ~97%, PhaseX ~82% are not acceptance measurements.
