# Impl26 iterations 1768-1771: direct enqueue durable payout evidence

## Production changes

- Iter1768: `Enqueue` now refuses a `received` claim whose `transactions` journal exists even if the signed-attempt journal is absent. It also rejects a `queued` idempotent replay when transaction history exists. The conditional update and history inspection run in the same SQLite transaction, preserving state on rejection. Existing signed-attempt precedence is retained.
- Iter1769: before `received -> queued`, validate the persisted `amount_wei` representation and `uint256` range, `token_decimals` range `0..255`, retry count, and the actual SQLite storage types. This closes the difference between direct enqueue and the guarded dequeue/recovery paths.
- Iter1770: regression verifies the maximum `uint256` and `uint8` decimals remain admissible. Additional cases cover transaction history in both statuses and six forms of corrupted durable evidence.
- Iter1771: run selected historical and new enqueue/dequeue regressions twice with the race detector and consolidate the cumulative differential.

## Validation

PASS: `go test -race -count=2 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestEnqueue176|TestEnqueue1770|TestEnqueue168|TestReplayQueueBarrier457Enqueue|TestDequeue1762'`.

PASS: `go test -count=1 -timeout=90s` for `internal/config`, `internal/chain`, and `internal/frontend`.

NOT CERTIFIED: full SQLite package (execution exceeded available command time); global normal/race suites and offline acceptance 1576. No live blockchain or funds involved.

## Installation policy

This differential is relative to the installed complete impl26 iteration 1619 baseline and includes all cumulative changes 1620 through 1771. Do not apply until a later combined acceptance checkpoint is requested.
