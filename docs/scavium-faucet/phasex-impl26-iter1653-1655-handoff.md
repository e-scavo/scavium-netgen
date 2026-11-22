# PhaseX Impl26 iterations 1653-1655

Baseline: full 1619 with cumulative differential 1620-1652. This is a cumulative incremental patch, not a deployable full repository.

## 1653: SQLite budget idempotency nil/zero parity

Added `claim_budget_replay_iter1653_test.go`: checks nil/zero replay in both directions for daily-budget and combined-budget claim paths. Initial fixture omitted a required token ID and failed with `invalid_token`; fixed the fixture and reran PASS. No production defect established.

## 1654: concurrent SQLite idempotency

Added `claim_concurrent_iter1654_test.go`: 12 concurrent requests with the same idempotency key must resolve to one claim ID. PASS. This is in-process concurrency, not multiprocess restart/fencing certification.

## 1655: daily budget replay accounting

Added `claim_budget_iter1655_test.go`: the original claim exhausts the daily budget; its idempotent replay succeeds without another debit, while a distinct key is rejected and no second claim persists. PASS.

## Evidence

- `go test -count=1 -run TestIter1653BudgetReplayNormalizesNilAndZero ./cmd/scavium-faucet/internal/store/sqlite`: PASS.
- `go test -count=1 -run TestIter1654ConcurrentIdempotencySingleWinner ...`: PASS.
- `go test -count=1 -run TestIter1655ReplayDoesNotDoubleChargeDailyBudget ...`: PASS.
- `go test -race -count=1 -timeout=120s -run 'TestIter165[345]' ./cmd/scavium-faucet/internal/store/sqlite`: PASS.
- The attempt to run the full SQLite package timed out; NOT PASS.
- No global normal/race suite, acceptance1576, real EVM, or multiprocess acceptance was completed in this pass.

## Scope and remaining work

Only regression tests and documentation were added in these three iterations; production runtime was unchanged. Functional completion estimate remains historical 82% / 18% pending, not certified. Last verified individual PhaseX witnesses: 42/46. Focus next on multi-process recovery/fencing, rollback parity, reorg/finality, full suite and acceptance. Do not apply until further cumulative milestones are complete.
