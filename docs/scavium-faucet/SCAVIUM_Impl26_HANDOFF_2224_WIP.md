# SCAVIUM Faucet — Implementation 26 handoff, WIP 2224

## Baseline and decision
- Applied complete baseline: **2136**. Cumulative differential ZIP: **2137–2224**, replaces 2137–2221; **DO NOT APPLY YET**.
- Source tree: `/mnt/data/scavium-work/scavium-netgen`. Go 1.23.2 offline (`GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local GOMODCACHE=/mnt/data/scavium-modcache`).

## New iterations
- **2222**: integrated restart scenario for an unresolved signed payout with durable manual review, uncertain RPC, later canonical receipt, exactly-once confirmation and another restart.
- **2223**: noncanonical successful receipt rejected across a further restart; no confirmation or broadcast.
- **2224**: durable operator acknowledgement persists through uncertain and canonical recovery without authorizing retransmission.
- New test: `cmd/scavium-faucet/internal/store/sqlite/recovery_manual_review_restart_iter2222_test.go`. No production changes in these iterations.
- Audit appended: `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md`. Never truncate.

## Verification
- Offline targeted tests `TestRecovery2222|TestRecovery905|TestConfirmedRecovery594|TestReview2220|TestReviewAction2221`: PASS. `go vet` SQLite: PASS.
- Full global/race suites: NOT certified. Real blockchain and Wallet tests: DEFERRED until implementation completion.

## Pending
- X.7 cross-process authority fencing/handoff and lease loss.
- Crash recovery and uncertain payments at additional fault boundaries.
- Signed journal durable resolution/idempotence. SQLite concurrency/atomicity/rollback.
- SQLite/in-memory parity; API/OpenAPI/frontend integration; documentation closure.
- Formal X.1–X.7 E2E: 0/46 certified. Historical rough estimate: 82% implemented, 18% pending.

## Next
- Prioritize full crash/restart and journal/fence transition scenarios, not only isolated guard checks. Preserve fail-closed behavior and avoid broadcasts on uncertain evidence.
