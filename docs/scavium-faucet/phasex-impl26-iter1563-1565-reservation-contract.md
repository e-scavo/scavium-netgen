# Implementation 26, iterations 1563-1565: malformed reservation recovery

Base: full repository 1471 plus cumulative differential 1562. The new ZIP remains cumulative from 1471; do not apply until the user decides.

- 1563: if a queue breaks the single-reservation contract and returns multiple reservations even without cancellation, attempt bounded release of every identified unsent claim, and fail closed before any send.
- 1564: do not abandon later releases when an earlier release fails; retain both the contract error and cleanup errors.
- 1565: when cancellation coincides with cleanup failure, retain `context.Canceled` in the error chain while reporting cleanup failure.

Regression: `go test -count=1 ./cmd/scavium-faucet/internal/worker` PASS; `go test -race -count=1 ./cmd/scavium-faucet/internal/worker` PASS. The first test run exposed a newly introduced error-filtering bug; fixed before final PASS. Full `go test ./...` and acceptance 1396 were attempted but did not complete within the available execution window; neither is certified PASS on this cut. Acceptance structural inventory and 20 mapped witnesses passed, but no full certification.

Unchanged: no database migration, no change to payout authorization or send semantics. Contract certification remains 0/46 fully certified; 20/46 individually mapped offline witnesses. Historical overall estimate 82% implemented, 18% pending (not recalculated).

Offline environment: Go 1.23.2, project dependency archive `scavium-go123-dependencies-impl26-v2.zip`, `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`; do not modify go.mod/go.sum or embed dependency cache in differential.

Next: full acceptance 1396 with independently verifiable complete JSON package records and race; cross-process crash recovery and remaining 26 witness mappings; browser wallet, EVM finality/reorg, and real integration certification.
