# PhaseX implementation 26 — EVM recovery acceptance ledger (iteration 810)

Status: **OPEN / candidate, not certified**. Last operator-validated complete baseline: 799. Cumulative candidate: 800–810. This ledger does not authorize broadcasting, retrying, resetting nonces, or marking a payment paid without canonical evidence.

## Non-negotiable invariants

1. Every `sending` claim with a durable signed envelope remains reserved on missing, ambiguous, reverted, immature, or noncanonical RPC evidence. Never rebroadcast solely because a receipt is absent.
2. Before any fenced confirmation, verify the signed transaction identity, chain ID, current canonical receipt, sufficient finality, and identical full receipt evidence across two inspections.
3. Persist a confirmation proof atomically with the state transition. A failed transaction must leave the claim `sending` and proof count zero.
4. An expired, revoked or superseded SQLite reconciliation generation cannot commit a payment, including across physical database reopen.
5. Recovery is operator-initiated; it does not requeue or release a nonce. Two operators must not resolve the same claim twice.
6. No test may silently treat a local mocked RPC as a live-chain E2E test.

## Acceptance scenarios and evidence

| Scenario | Source-level automated coverage | Remaining verification |
|---|---|---|
| Ambiguous `NotFound` then physical SQLite reopen and canonical receipt | `TestFencedRecovery809RestartAfterAmbiguousRPC` | Execute with Go 1.24; process-kill scenario |
| Orphan receipt rejected | `TestFencedRecovery809RejectsOrphanReceipt` | Live devnet reorg |
| Full receipt digest changes (same tx/block/status/gas, different logs) | `TestFencedRecovery810RejectsChangedLogsBetweenRPCReads`, `TestFencedRecovery810BatchRejectsChangedLogs` | Execute with Go 1.24 and live provider fault injection |
| Expired generation, physical reopen, fresh generation | `TestFencedRecovery810RejectsStaleGenerationAfterRestart` | Multiprocess lock/fencing test |
| Changed evidence in recorded observation | `TestFencedRecovery808RejectsChangedReceiptEvidence` | Persistent audit integrity test |
| No duplicate confirmation or rebroadcast | Assertions in 809/810 tests | Concurrent operators in separate OS processes |
| Authorization/budget/rollback for owner campaigns | Prior unit and integration coverage, not re-certified here | Dedicated adversarial integration matrix |

## Operator verification sequence (do not run on mainnet)

1. On a **copy of a test database**, inspect the unresolved `sending` claims, signed envelope identity, chain ID and associated nonce; do not modify them manually.
2. Run `go test -count=1 ./... -timeout 300s` and `go test -race -count=1 ./... -timeout 300s` after applying the cumulative candidate in the user's Go 1.24 environment.
3. Run focused recovery tests: `go test -count=1 ./cmd/scavium-faucet/internal/store/sqlite -run 'TestFencedRecovery(808|809|810)' -timeout 300s`.
4. On an isolated devnet, simulate `NotFound`, provider timeout, receipt metadata drift, canonical reorg, and a process restart while a fence is held. Confirm the database remains `sending` until independently verified canonical finality.
5. Run two recovery operators against one SQLite file and prove that only one generation may commit. Check exactly one confirmation proof, zero recovery broadcasts, and no nonce reuse.
6. Archive test outputs, logs with sensitive data redacted, chain head/block hashes, and DB evidence. Mark a scenario PASS only after actual execution.

## Status / percentages

The historical PhaseX 82% and X.5 97% figures are **unverified planning estimates**, not current completion measurements. An evidence-based percentage requires an agreed, weighted requirements inventory; this ledger tracks scenarios without inventing a completion percentage. X.1, X.2, X.3, X.4, X.6 and X.7 also remain open for acceptance.

### Iteration 811 — independent SQLite handles

- [ ] `TestFencedRecovery811TwoHandlesExactlyOneConfirmation` (written; not executed): two database handles, concurrent RPC inspection, one durable confirmation proof, zero rebroadcast, safe retry if observations supersede each other.
- [ ] `TestRecordedRecovery811RejectsNilAndCanceledContexts` (written; not executed): internal resolution boundary fail-closed.
- [ ] Run Go 1.24 normal and race suites on the complete applied repository; report actual pass/fail before certification.
- [ ] Follow-up: run concurrent **independent OS processes** and RPC fault injection; a two-handle test is not a substitute for multiprocess acceptance.

### Iteration 812 — OS-process restart and stale generation
- [ ] `TestFencedRecovery812SubprocessRestartAndStaleOwner`: a separate process rejects an old lease generation, a new process resolves the persisted signed attempt once, with no rebroadcast; written but **not yet executed**.
- [ ] Simultaneous cross-process contention and kill/restart during the SQLite commit boundary still need explicit acceptance.

### Incremental 813: simultaneous OS-process recovery

`TestFencedRecovery813SimultaneousSubprocesses` starts two independent test processes with separate SQLite connections, synchronizes their entry with a file barrier, and verifies no more than one success and exactly one durable confirmation proof. **Status: implemented, not run.** This does not replace crash-in-commit fault injection, live-node reorg, or complete test-suite certification.


### 814: abrupt exit with open SQLite transaction

`TestRecovery814CrashBeforeCommitAndResume` checks SQLite rollback after a child process exits without commit, followed by fenced recovery in a second process and exactly one confirmation proof. **Authored, not run.** This does not cover process termination within the production resolver or crash-after-commit acknowledgment loss; both remain acceptance gaps.

### 815: commit persisted, operator acknowledgement lost

- [ ] `TestRecovery815DurableCommitWithLostAcknowledgement`: a subprocess invokes the production fenced resolver and exits with an error **after it returned success**; a freshly opened SQLite connection must observe `confirmed` and exactly one durable proof. A repeated recovery attempt must fail and must not rebroadcast. **Authored, not executed.**
- This models lost operator acknowledgement after commit, **not** a crash injected between the database commit syscall and its return. It does not establish linearizability of the remote RPC/SQLite boundary or eliminate the need for devnet reorg and race tests.
- Do not treat exit code 75 as a failed SQLite commit: the child prints `RECOVERY815_COMMITTED_ACK_LOST` only after the production method returned success.

### Incremental 816 — reorg after persisted observation

`TestFencedRecovery816ReorgAfterObservationThenRecover` (implemented; not executed): a receipt is observed as canonical, the canonical header changes at the same height, the old observation is refused without confirming or rebroadcasting, and a new canonical receipt is accepted once with a fresh observation. This is mock-RPC/SQLite coverage, not real-chain E2E acceptance.

### Incremental 817 — finality regression across independent RPC inspections

- [ ] `TestFencedRecovery817RejectsFinalityRegressionBetweenReads`: deterministic RPC mock preserves the same receipt and canonical block while lowering the reported head during the second operator inspection; direct fenced recovery must leave the claim pending, write no proof, and never broadcast. A fresh stable observation must subsequently resolve exactly once.
- [ ] `TestFencedRecovery817BatchRejectsFinalityRegression`: the bounded operator batch must likewise reject a finality regression, report zero resolutions, preserve the pending journal, and never broadcast.
- The RPC fixture changes its reported head after the first four receipt reads (the lower-level canonical inspector performs multiple reads per pass). This is an **unexecuted test scenario**, not evidence of a real-chain reorganization.
- Required next gate: execute both tests on Go >=1.24, then run the complete normal and race suites. If the test's assumed RPC call sequence changes, repair the fixture rather than weakening the finality assertions.

### Incremental 818 — provider chain identity and cancellation

- [ ] `TestFencedRecovery818RejectsChainIDDriftAcrossInspections`: changing chain ID between the two canonical reads must reject the payout; stable retry confirms once.
- [ ] `TestFencedRecovery818CancellationBetweenCanonicalReads`: cancel after first durable observation, before the second canonical read; require `context.Canceled`, no confirmation, and successful fresh-context retry.
- **Not executed:** Go 1.24 normal/race suites and live devnet remain mandatory. No source-level test is treated as a PASS until run.

### Incremental 819 — correct fault injection timing in 818

- Static call-path audit found that a successful canonical inspection performs five `ChainID` calls (preflight, signed-attempt verification, persisted-receipt verification, final receipt verification, postflight). The original 818 mock changed identity or canceled at call 3, *inside the first inspection*, so its advertised second-inspection scenario was not exercised.
- Updated both mocks to inject at call 6, the start of the **second** inspection; added a SQLite assertion that precisely one first observation was committed before the rejection. This is a substantive correction to previously unexecuted tests, not a production behavior change.
- The 818 tests remain **unexecuted** pending Go >=1.24 and cached dependencies; the call-count assumption must be confirmed with a real test run. Do not apply cumulative 800–819 until validated.

### Incremental 820 — cancellation injection regression

- [ ] `TestCancellationFaultCounter820CountsOnlyChainID`: receipt calls cannot advance the ChainID fault counter; cancellation fires on the sixth ChainID call.
- [ ] `TestFencedRecovery818CancellationBetweenCanonicalReads`: re-run after fixing the shared counter; verify one durable first observation, no proof and no rebroadcast before safe retry.
- Re-audited 817 receipt-call threshold; kept unchanged after verifying multiple receipt checks per canonical pass.
- All checks remain **unexecuted** pending Go >= 1.24. Do not interpret source-level checks as test PASS.

### Incremental 821 — cancellation during the initial chain-ID RPC

- [ ] `TestFencedRecovery821PreservesCancellationDuringFirstChainID`: when the first RPC `ChainID` call cancels its context but returns either a misleading chain ID or an unrelated provider error, the recovery must propagate `context.Canceled`, record no observation, leave the signed payout pending, and never broadcast. A subsequent fresh-context recovery must confirm once.
- **Production correction:** `InspectUnresolvedSendingOnChain` now checks `ctx.Err()` immediately after the initial RPC chain-ID call, matching the existing postflight cancellation behavior. This prevents a canceled operation from being misreported as a chain-ID mismatch.
- **Execution status:** authored, not run; Go >= 1.24 normal and race suites remain mandatory before applying the cumulative candidate.

### Incremental 822 — cancellation during receipt RPC

- [ ] `TestFencedRecovery822ReceiptCancellationPreservesPending`: an RPC provider cancels the caller during its first receipt read and either returns an unrelated transport error or a nil receipt; recovery must return `context.Canceled`, persist no observation or confirmation, retain the signed `sending` attempt, never rebroadcast, and permit exactly one stable-context confirmation.
- **Production change:** `InspectUnresolvedSendingOnChain` checks cancellation immediately after `chain.InspectPersistedPayout` before interpreting its result. This closes a cancellation precedence gap between the preflight and postflight chain-ID checks.
- **Unexecuted:** source-level coverage is not a Go test PASS. Execute Go >= 1.24 normal and race suites, then E2E acceptance, before recommending application.

### Incremental 823 — cancellation during first head/header RPC

- [ ] `TestFencedRecovery823PreservesMidRPCHeadAndHeaderCancellation`: simulate a provider that cancels the caller during the first `BlockNumber` or first canonical `HeaderByNumber` request but returns an unrelated RPC error. Require `context.Canceled`, zero durable observations, pending payout, zero broadcasts, and exactly one proof after a fresh-context retry.
- **Production correction:** `chain.InspectSignedAttempt` checks `ctx.Err()` immediately after those two RPC calls, before interpreting errors or stale data. The rest of canonical verification remains unchanged.
- **Execution pending:** run Go >=1.24 normal and race suites, then real-chain acceptance. Do not apply cumulative candidate yet.

### Incremental 824 — cancellation during post-inspection canonical-header verification

- [ ] `TestFencedRecovery824CancellationAtPostInspectionHeader`: cancel on the third canonical-header request, after the two lower-level `InspectSignedAttempt` reads, while returning an unrelated transport error. The recovery must propagate `context.Canceled`, persist no observation or proof, retain the pending signed payout, never rebroadcast, and permit exactly one subsequent confirmation.
- **Production change:** `InspectPersistedPayout` now checks cancellation immediately after its first additional canonical-header request, consistent with the later header/head RPC checks.
- **Not executed:** run Go >=1.24 normal/race suites and live EVM acceptance before applying cumulative 800–824.

## Incremental 825 — cancellation precedence at the shared chain identity boundary

- **Production change:** `chain.ValidateChainID` checks `ctx.Err()` immediately after `ChainID` returns, before interpreting any RPC transport error. This prevents a non-cooperative provider from masking cancellation with an unrelated error.
- **Regression coverage:** `TestValidateChainID825CancellationOverridesProviderFailure` covers cancellation with an RPC error, incorrect chain ID and correct chain ID; `TestValidateChainID825UncancelledProviderErrorPreserved` checks noncancelled mismatch; `TestInspectSignedAttempt825ChainIDCancellationOverridesProviderFailure` exercises the signed-attempt entrypoint and verifies no confirmed evidence.
- **Acceptance status:** source/format/ZIP checks only. Runtime Go 1.24 normal and race suites, SQLite multiprocess stress and blockchain E2E remain required. No claim of functional PASS.

### 826 — missing-receipt network recheck

Authored but unexecuted: missing receipt followed by context cancellation during the chain-ID recheck, with both misleading transport-error and nil-response variants. Assert no terminal evidence and safe fresh-context unresolved inspection. Also test expired-deadline preflight. This does not close the Go 1.24 execution gate or live-chain E2E gate.

## Iteration 827 — observed failures and required revalidation

User Go 1.24.13 run: two 818 fault-injection tests failed before committing the expected observation; multiprocess 446 expired its short test lease; SQLite suite exceeded the 300s package timeout while test 648 was migrating. Fixed test injection to trigger after durable observation, extended 446 test lease to 15s, and added `scripts/verify-impl26-iter827.sh` for targeted, full and race runs with saved logs. **Acceptance remains BLOCKED until real Go 1.24 targeted, full and race results are supplied.**

## Iteration 828 — receipt drift matrix (pending execution)

| Scenario after first durable observation | Expected | Verification |
|---|---|---|
| Receipt gas used changes | Reject, preserve sending, no proof or broadcast | `TestFencedRecovery828RejectsReceiptDriftAfterDurableObservation/gas-used` — not run here |
| Receipt success becomes revert | Reject, preserve sending, no proof or broadcast | `.../status-reverted` — not run here |
| Receipt canonical block hash changes | Reject, preserve sending, no proof or broadcast | `.../block-hash` — not run here |
| Stable canonical receipt after rejected drift | Confirm once, proof once, no rebroadcast | All three subtests — not run here |

These mocked RPC tests do not replace real controlled-chain reorg/finality, restart/crash or concurrent-process acceptance. Go 1.24 is required to execute them.

## Iteration 829 — additional fail-closed acceptance cases (pending execution)

| Case | Fault injected after durable first observation | Expected result |
|---|---|---|
| 829-R1 | Second receipt missing (`nil`, `nil`) | Remain sending, no proof, no broadcast |
| 829-R2 | Second receipt transport error | Remain sending, no proof, no broadcast |
| 829-H1 | Second canonical header missing | Remain sending, no proof, no broadcast |
| 829-H2 | Second canonical header transport error | Remain sending, no proof, no broadcast |
| 829-H3 | Second canonical header replaced at same height | Remain sending, no proof, no broadcast |
| 829-B1/B2 | Batch second-read receipt transport error / header reorg | Zero resolved, no broadcast |

Single-claim tests additionally require later stable evidence to create exactly one proof. These are mocked RPC regression tests, **not** real-chain E2E. Execution status: **NOT RUN** (Go >=1.24 required).

## Iteration 830 — batch receipt drift acceptance (not yet executed)

Added `reconciliation_batch_receipt_drift_iter830_test.go`: after the first durable observation, mutate gas usage, receipt status or block hash in the batch second inspection; require fail-closed, no rebroadcast, no confirmation proof, and later recovery from stable evidence with exactly one proof. This complements the single-claim 828 and batch fault 829 matrices. The Go 1.24 test suite and controlled-chain E2E remain outstanding; see `phasex-impl26-iter830-status-and-acceptance.md`.
