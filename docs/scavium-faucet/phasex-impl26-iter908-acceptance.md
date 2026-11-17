# PhaseX / implementation 26 / iteration 908 — acceptance extension

Base: full ZIP 904 plus differential patches 905, 906 and 907, in order. This patch 908 is differential against that composed base.

## Iteration passes

1. Reconstructed the cumulative repository and reviewed the three preceding acceptance tests and chained verifiers.
2. Added physical-restart canonical replay test: four independent reopenings, single durable proof, resolved signed attempt, confirmed request and zero rebroadcasts.
3. Added failed EVM receipt status test: reject confirmation, preserve pending state and avoid rebroadcast.
4. Added canceled-context preflight test: fail closed without changing signed journal or rebroadcasting.
5. Ran gofmt and bash syntax checks, reviewed test fixtures and packaging paths, and attempted focused Go tests.

## Evidence / limitations

- `gofmt`: PASS; `bash -n scripts/verify-impl26-iter908.sh`: PASS.
- Go tests: NOT EXECUTED; local toolchain is Go 1.23.2, while go.mod requires >= 1.24.0. Attempted with GOTOOLCHAIN=local; toolchain refused before compilation.
- `go test -race`: NOT EXECUTED; EVM node E2E: NOT EXECUTED.
- Prior 904 `-race` and verifier chain: PASS reported by user. New 905-908 tests have no user PASS yet.

## Remaining priority

P0: compile and execute 905-908, including race and inherited chain. Follow with isolated EVM-node E2E for signing-to-send crash, ambiguous RPC, canonicality/reorg, independent processes, fencing expiry, rollback and no double payout. Do not deploy to mainnet or use real funds.

P1: X.1, X.2, X.3, X.4, X.6, X.7 functional acceptance and contract/documentation parity.

## Historic estimates (not newly certified)

X.5 97%; PhaseX 82%. X.5 components: SQLite persistence 98%, queue/reservations 97%, signed journal 97%, nonce/idempotency 96%, fencing/concurrency 96%, crash/restart 97%, ambiguous RPC 96%, reorg/finality 95%, no-double-payout 96%.

This iteration is a partial regression expansion, not a completed E2E acceptance or proof of production readiness.
