# Implementation 26 — iterations 1778–1781: durable rate-limiter integrity

## Changes

- **1778:** Reject invalid rate-limiter callers before touching SQLite: nil store/context, cancelled context, empty or noncanonical keys, nonpositive limits, zero/negative/subsecond/nonintegral-second windows. Previous subsecond windows could divide by zero when truncated to integer seconds.
- **1779:** Guard SQLite rate-limit counter increments by storage class and signed-int64 range. Reject negative counts, BLOB/TEXT/REAL values and `MaxInt64` before arithmetic; roll back the transaction rather than allowing SQLite coercion/overflow.
- **1780:** Regression tests exercise independent SQLite connections sharing one durable counter and cross-connection corruption rejection.
- **1781:** Consolidate these changes with cumulative incremental 1620–1777. No migrations required.

## Verified locally

- `go test -race -count=2 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestRateLimiter17|TestAllow|TestCooldownViaRateLimiter'` — PASS.
- `go test -count=1 -timeout=600s ./...` — started; all completed non-SQLite packages reported PASS or no tests, but command exceeded runner wall-clock limit before SQLite completed; **not a global PASS**.

## Remaining acceptance

Complete SQLite package, global normal/race, offline acceptance 1576, cross-process payout fencing, SQLite/in-memory parity, finality/reorg and on-chain authority. The historical 82% estimate is not a new audited percentage. Installed baseline remains 1619; do not apply this incremental yet.
