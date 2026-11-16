# SCAVIUM Faucet PhaseX — implementation 26, cumulative iteration 459

## Scope

Three internal increments (457–459) address a replay risk outside the opt-in preflight: legacy and recovery paths could move claims with **resolved** signed transaction history back into payout eligibility. The SQLite payout reservation path already blocked unresolved journals, but resolved historical evidence must also be treated as potentially paid.

- 457: Enqueue refuses signed history, including idempotent queued state.
- 458: RecoverReceivedClaims refuses received claims with signed history under its fenced transaction.
- 459: DequeueBatch refuses signed history in any queueable state before reservation, within the reservation transaction.

Tests: `replay_queue_barrier_iter459_test.go`. These guards never broadcast, retry, requeue uncertain signed transactions or delete evidence. Manual triage remains required.

## Validation and rollout

`gofmt` completed. Go tests could not compile locally (Go 1.23.2; module requires Go >=1.24). Do not apply until the full suite, race suite, and relevant adversarial scenarios pass on a compatible toolchain. This archive is a partial cumulative delta against full baseline 421, not a standalone repository.

## Remaining

X.5 P0 startup integration, full restart and multiprocess operational scenarios, canonical RPC/reorg, nonces, and EVM integration; PhaseX X.7, X.4, X.6, X.3, X.1–X.2 and general acceptance.

Progress: historical PhaseX 70% / X.5 88%; estimated current static implementation PhaseX 72% / X.5 90% (±5 pp, unverified). New regression suite locally certified PASS: 0% due to toolchain limitation. This does not imply zero implementation progress.
