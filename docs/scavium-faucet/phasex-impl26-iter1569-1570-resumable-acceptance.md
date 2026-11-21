# Impl26 1569-1570: acceptance evidence without losing partial progress

## Motivation
The global `go test ./...` run can be interrupted while the long SQLite suite is still running. A partial package log cannot certify acceptance; this is a verification limitation, not evidence of a product test failure.

## New tools
- `scripts/verify-impl26-iter1569-resumable-go-tests.sh normal` executes all Go packages one by one, retaining only strict, verified JSON evidence and assembling a complete stream at the end.
- `scripts/verify-impl26-iter1569-resumable-go-tests.sh race` repeats the same procedure under the race detector.
- `scripts/verify-impl26-iter1570-resumable-test.py` tests first run, safe reuse, and rejection of truncated cached evidence with a controlled fake Go command.
- Cache invalidation fingerprints all Go and SQL sources plus go.mod/go.sum; changed sources invalidate previous PASS evidence. Keep a stable source snapshot during a verification run.

## Commands
```
SCAVIUM_RESUMABLE_LOGDIR=/tmp/scavium-impl26-acceptance bash scripts/verify-impl26-iter1569-resumable-go-tests.sh normal
SCAVIUM_RESUMABLE_LOGDIR=/tmp/scavium-impl26-acceptance bash scripts/verify-impl26-iter1569-resumable-go-tests.sh race
```

This does not replace the transversal, owner-commit and multiprocess checks in `verify-impl26-iter1396-full-acceptance.sh`; execute those independently after both suites pass. No production code or DB schema was changed in this pass.

## Verified in this iteration
- Strict JSON parser adversarial scenarios: PASS (12).
- Resumable runner self-test: PASS (initial, resume, corrupt cache).
- Worker and faucet suites: PASS.
- Full suite and 1396 acceptance: **not certified**. Do not claim PASS based on partial logs.
