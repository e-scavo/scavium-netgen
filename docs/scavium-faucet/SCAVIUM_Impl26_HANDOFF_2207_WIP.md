# SCAVIUM Faucet — Impl26 WIP handoff 2207

## Baseline and application
Full applied baseline: iteration 2136. Iterations 2137–2207 are an unapplied cumulative differential ZIP, replacing all earlier WIP cumulative ZIPs. **NO APLICAR** until a larger functional closure. Do not layer cumulative WIP ZIPs.

## Current work (2204–2207)


## Impl26 iterations 2204–2207 — terminal postcondition atomicity (offline)

- 2204: introduced `verifyTerminalPostcondition2204` inside the same SQLite write transaction. It checks both the request and its single payment transaction actually retain the expected terminal status, rather than trusting SQLite `RowsAffected` after an AFTER trigger.
- 2205: applied the postcondition to observed-receipt confirmation and failure.
- 2206: applied the same protection to legacy confirmation and failure.
- 2207: added an eight-case adversarial matrix (`terminal_postcondition_iter2204_test.go`) spanning observed/legacy, confirmed/failed, and AFTER-trigger restoration of either requests or transactions. Every case verifies full rollback to `sent` and a successful retry after removing the fault.
- Offline checks: targeted terminal and Ack regressions PASS; `go vet` for SQLite PASS. No live chain or Wallet tests. Full suite and race not certified.
- These checks prevent partial terminal closure, but do not certify all PhaseX E2E contracts or the full recovery pipeline.

## Remaining work
- X.7: full cross-process lease handoff, authority revocation and fencing.
- Crash recovery: interrupted and uncertain on-chain payouts.
- Signed journal: durable resolution and complete idempotency.
- SQLite: concurrency, rollback and atomicity across every transition.
- SQLite/in-memory parity for statuses, errors and dates.
- Formal X.1–X.7 E2E certification: 0/46 contracts certified.
- API/OpenAPI/frontend/config integration and final traceability.

Historical rough estimate: 82% implemented, 18% pending; not independently certified. Real blockchain/Wallet tests are deferred until implementation is complete. Offline Go 1.23.2 dependency cache at /mnt/data/scavium-modcache (GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local). Preserve the complete historical audit; never truncate it.
