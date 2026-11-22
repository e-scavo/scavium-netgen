# Implementation 26 — iterations 1665–1667: received recovery chronology

Baseline: complete implementation 1619 plus cumulative 1620–1664.

## 1665: inverted timestamps (production defect)

`RecoverReceivedClaims` parsed `updated_at` but failed to compare it with `created_at`. A received claim with `updated_at < created_at` was promoted to queued. A new regression first reproduced this (FAIL: n=2, err=nil). Production now rejects the entire recovery transaction if any received row has inverted timestamps. Existing iter1052 fixture was repaired to restore *both* timestamps consistently; previously it only repaired `created_at` and left an impossible chronology.

## 1666: future creation (production defect)

A received row with future `created_at` and matching future `updated_at` passed the previous check, then recovery wrote current `updated_at`, introducing an inverted chronology. A new test reproduced the defect (FAIL: n=1, err=nil). Recovery now rejects rows created after the captured recovery clock. This is deliberately fail-closed rather than silently rewriting evidence. Operator correction of corrupt timestamps is required.

## 1667: batch atomicity

A valid received row paired with a future-dated received row must not be partially promoted even with `limit=1`. Added a dedicated regression; PASS.

## Validation performed locally

- Go 1.23.2 / offline module cache, `GOPROXY=off`.
- `go test -race -count=2 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestReceivedRecovery166[567]|TestReceivedRecovery1052|TestRecoverReceivedClaimsIter60'`: PASS.
- Complete SQLite package `go test -count=1 -timeout=600s ...`: INTERRUPTED by external execution timeout after 300 seconds; no PASS asserted.
- Full global normal/race, acceptance 1576 and real EVM: NOT RUN.

No chain, wallet, payments, Git operations, deployments or dependency updates performed.

Historical functional estimate remains 82% implemented / 18% pending, not certified. Last verified contract evidence count remains 42/46 with individual witnesses, 0 certified. Prioritize broader SQLite and worker recovery, fencing, finality/reorg, and complete offline acceptance before applying the cumulative ZIP.
