# SCAVIUM Faucet — implementation 26 handoff, WIP 2221

## Baseline and application decision
- Last applied full implementation: **2136**.
- This cumulative WIP ZIP covers **2137–2221**, replaces the previous 2137–2219 WIP ZIP and is differential against the complete 2136 baseline. **DO NOT APPLY YET**.
- The working tree is `/mnt/data/scavium-work/scavium-netgen` in the development environment.

## New iterations
- **2220**: `MarkSendingForManualReview` now preserves the exact contents of all prior manual-review evidence rows in the writer transaction, not just row counts and maximum ID. A trigger that modifies a prior review decision is rejected with rollback and clean retry.
- **2221**: `RecordManualReviewAction` similarly preserves all prior action evidence for the same review. A trigger modifying a previous note is rejected with rollback and clean retry.
- Files: `cmd/scavium-faucet/internal/store/sqlite/reconciliation_review_iter272.go`, `reconciliation_review_actions_iter291.go`, `reconciliation_review_history_iter2220_test.go`, `reconciliation_review_action_history_iter2221_test.go` and cumulative audit.

## Verification
- Go 1.23.2; `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local GOMODCACHE=/mnt/data/scavium-modcache`.
- Targeted 2220/2221 and prior 2217–2219 regressions: PASS.
- `go vet ./cmd/scavium-faucet/internal/store/sqlite`: PASS.
- Full global and `-race` suites: NOT certified. Real blockchain and Wallet tests: NOT run, deferred until all implementations complete.

## Remaining blocks
- X.7 cross-process fencing, loss of authority and complete handoff.
- Crash recovery and uncertain-payment resolution.
- Signed journal durable integrity, resolution and idempotence.
- SQLite concurrency, atomicity, rollback and full transition coverage.
- SQLite/in-memory parity; API/OpenAPI/frontend integration.
- Formal X.1–X.7 E2E: **0/46 certified**.
- Final traceability and documentation closure.

## Estimate and next priority
- Historical rough estimate: **82% implemented / 18% remaining**; not a certification and unchanged because no major block closed.
- Prioritize full uncertain-payment recovery across restart and journal/fence state, rather than only isolated trigger defenses.
- Never execute live blockchain or Wallet tests until all implementation tasks are complete.
- Preserve `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md` fully, append only.
