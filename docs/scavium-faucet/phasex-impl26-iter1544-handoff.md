# SCAVIUM Faucet — impl26 continuity through iter1544

Baseline applied by operator: complete repository iter1471. Incremental cumulative iter1544 (not yet applied) includes all changes from 1472 through 1544. Do not apply until more milestones have accumulated.

## Latest code changes

- Iter1542: canceled optional wallet proof fails closed.
- Iter1543: canceled challenge store response cannot validate a proof.
- Iter1544: cancellation during clock read prevents consuming a one-use wallet proof.
- Regression: `cmd/scavium-faucet/internal/faucet/persistent_wallet_cancel_iter1542_1544_test.go`.

## Entorno Go 1.23.2 y dependencias offline del proyecto

First locate shared `scavium-go123-dependencies-impl26-v2.zip`, verify byte access and extraction, and restore local module cache/proxy. Use `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local` with Go 1.23.2. If archive unavailable, request attachment; never regenerate or request the 166 modules when usable. Keep dependency ZIP separate and do not change go.mod/go.sum.

## Evidence and remaining work

Targeted iter1542-1544 tests: PASS. Full package tests faucet/httpapi/iputil/abuse: PASS. Race those packages: PASS. ZIP integrity: PASS. Full offline acceptance 1396 on iter1544: NOT RUN. Real Wallet/browser/EVM, finality/reorg/recovery certification: PENDING. PhaseX inventory 46 contracts, 20 mapped offline witnesses, 0 fully certified. Global progress 82% historical estimate, 18% estimated remaining, not recalculated. Preserve all prior impl26 iterative, audit, cumulative, fail-closed and handoff rules. Next priority: durable post-COMMIT recovery and idempotency with reproducible failure tests.
