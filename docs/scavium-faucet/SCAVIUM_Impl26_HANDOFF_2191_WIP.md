# SCAVIUM Faucet — Impl26 WIP handoff 2191

Applied base: full 2136. This ZIP is cumulative differential 2137–2191, replacing all previous cumulative WIP ZIPs; do not layer them. **NO APLICAR** until integration closure.

## New iterations
- 2190: `Ack` rejects a signed attempt already resolved while the claim is still `sending`, preserving durable journal evidence and preventing silent replay. Cross-connection adversarial test first reproduced failure and then passed after fix.
- 2191: adversarial test verifies rollback/no transaction rows and explicit operator repair of the journal followed by exactly one successful acknowledgement. Targeted regressions and SQLite `go vet` PASS with offline Go 1.23.2.

## Outstanding
X.7 multiprocess fencing and authority handoff closure; crash/restart and uncertain-payment recovery; signed journal resolution and integrity; SQLite concurrency/rollback; SQLite-memory parity; 46 E2E contracts (not certified); API/config integration; final documentation. Historical rough estimate 82% implemented / 18% pending, unchanged. Global/race suites remain pending; real blockchain and Wallet tests deferred until all implementations are completed.

Preserve the full append-only `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md`. Offline dependencies `scavium-go123-dependencies-impl26-v2.zip` (166 modules). No Go dependency changes.
