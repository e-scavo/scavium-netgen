# Implementation 26 — Iterations 1747–1749: SQLite chain counter bounds

## Production invariant

The domain exposes `Transaction.BlockNumber` and `Transaction.GasUsed` as `uint64`, whereas SQLite INTEGER persists a signed 64-bit integer. `Ack` and `ConfirmTransaction` now reject values greater than `math.MaxInt64` before changing the durable payout state. This prevents an unrepresentable chain observation from being silently normalized or rejected by a driver only after a mutation is attempted.

## Regression evidence

`chain_counter_bounds_iter1747_test.go` verifies both counters independently at each transition. Invalid Ack leaves the claim `sending` and does not insert a transaction. Invalid confirmation leaves both claim and transaction `sent`. Selected historical Ack/Confirm tests and these new cases passed twice with the race detector. Config, chain, and frontend tests passed.

## Remaining acceptance

The full SQLite package was attempted but exceeded the execution budget, so it is not certified on this cumulative build. Global normal/race and offline acceptance 1576 remain outstanding. No real-chain or deployment test was performed. Keep installed baseline 1619 until acceptance is completed and the user explicitly applies a cumulative patch.
