# SCAVIUM Faucet — Impl26 WIP handoff 2194

Applied full base: **2136**. This cumulative differential ZIP 2137–2194 replaces earlier WIP ZIPs. **NO APLICAR** until integration closure. Do not layer cumulative ZIPs.

## New iterations 2192–2194
- 2192: SQLite restart retains resolved-journal rejection for sending claim, with unchanged durable evidence.
- 2193: concurrent signed acknowledgements yield one success, one transaction, one resolved attempt.
- 2194: fault-injected journal resolution failure rolls back Ack claim and transaction atomically; retry succeeds.
- All three are **adversarial regression tests**, no production code changes in these iterations.
- Offline Go 1.23.2 targeted tests and SQLite go vet PASS; global/race suites not certified. Real chain and Wallet tests deferred.

## Pending
X.7 multiprocess fencing closure; crash/restart uncertain-payment recovery; signed journal durable resolution and idempotency; SQLite concurrency and atomicity; SQLite/in-memory parity; 46 E2E contracts (0 certified); API/config/frontend integration; full documentation. Historical rough estimate **82% implemented / 18% remaining**; no block certified by these tests.

Preserve the entire historical audit `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md`. Offline dependency archive `scavium-go123-dependencies-impl26-v2.zip` contains 166 modules; no dependency changes.
