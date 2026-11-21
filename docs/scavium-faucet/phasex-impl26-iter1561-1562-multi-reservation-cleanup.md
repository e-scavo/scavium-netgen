# Implementation 26 — iterations 1561–1562

Base: full repository 1471 + cumulative differential 1560. Cumulative deliverable remains relative to base 1471. Do not apply yet.

- 1561: after a canceled dequeue returns more than one claim, do not send. Attempt bounded release of each identifiable reservation. Preserve the single-reservation contract error and cancellation.
- 1562: retain cleanup failures in the returned joined error, while attempting the other releases. Regression checks that both release attempts occur.
- Tests: focal regressions PASS; complete worker suite PASS; worker race PASS (Go 1.23.2, offline dependencies).
- Previous base 1560 `go test ./...` completed with exit 0; full suite on 1562 is not certified until it finishes. Full 1396 acceptance and external Wallet/EVM tests remain pending.
- Historical global completion estimate: 82%, pending 18%; PhaseX individual witnesses 20/46, 26 outstanding, 0 fully certified.
- Dependency rules: use existing offline Go 1.23.2 module cache (`GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`); do not alter go.mod/go.sum or bundle dependency archive.
