# SCAVIUM Faucet — Impl26 handoff at iteration 2209 (WIP)

## Baseline and application
Full applied baseline 2136. Cumulative differential ZIP 2137–2209 replaces the preceding 2137–2207 WIP; do not stack WIP ZIPs. **NO APLICAR** pending broader closure.

## Implemented in this turn
- Iter2208: transactional persisted postcondition in `Store.Fail` covering state, reason, retry count, canonical updated_at, retry deadline, and absence of payout evidence.
- Iter2208: 8 trigger-injection cases with rollback and retry.
- Iter2209: trigger `RAISE(IGNORE)` suppression case with rollback and retry.
- Offline directed tests and `go vet` for SQLite PASS. Global/race not certified. No real chain/Wallet tests.

## Go 1.23.2 and offline dependencies
Use Go 1.23.2, `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local GOMODCACHE=/mnt/data/scavium-modcache`. Shared dependency archive `scavium-go123-dependencies-impl26-v2.zip` contains 166 modules.

## Remaining
X.7 multiprocess authority handoff and revocation; crash and uncertain payment recovery; signed journal durable integrity/idempotence; SQLite atomicity and concurrency; SQLite/in-memory parity; 46 formal X.1–X.7 E2E contracts (0 formally certified); API/OpenAPI/frontend integration; cumulative audit and closure. Historical rough estimate 82% implemented, 18% remaining. Defer live blockchain and Wallet tests until implementation complete.

## Next priority
Investigate actual post-interruption reconciliation and journal state-machine gaps rather than only adding isolated defensive tests; use multiple internal iterations, regression and adversarial offline tests, preserve full audit, then deliver one cumulative ZIP relative to 2136.
