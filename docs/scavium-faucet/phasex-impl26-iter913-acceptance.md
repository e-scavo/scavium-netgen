# PhaseX / implementation 26 / iteration 913 — OS-process recovery acceptance

## Scope and baseline

Base: complete 904 with incrementals 905–912 applied sequentially. This incremental contains only differences relative to that cumulative state. Implementation number remains 26. No mainnet, deployment, secret, or contract changes.

## Internal development passes (not simulated Go execution)

1. Reconstructed the *correct repository root*: the complete 904 archive contains a `scavium-netgen/` top-level directory, whereas each incremental is relative to that directory. Reapplied 905–912 inside that directory before editing. This distinction is essential for accurate differential packaging.
2. Inspected the existing 795 OS-process lease harness, 905–912 tests, signed journal setup, and the 422 preflight API. Avoided duplicating the 795 lease-only tests: added signed-payout assertions to actual process handoffs.
3. Implemented process-held fence versus canonical receipt: the second process must not confirm until the owner releases; then the same signed attempt resolves exactly once, including a repeated preflight.
4. Implemented crash/expiry takeover with a bounded poll, RPC outage after takeover, and later canonical resolution. Verified the test asserts monotonic generation, no broadcast and one durable confirmation.
5. Implemented repeated physical reopenings under NotFound/outage followed by canonical receipt.
6. Implemented cross-process SQLite writer contention and cancellation followed by successful recovery. During review moved parent `Open` *before* the child acquires its writer lock to avoid setup itself blocking on SQLite migration/initialization.
7. Ran `gofmt`, `bash -n`, reviewed paths, and packaged only changed files. Go tests and race remain **NOT EXECUTED** in this packaging environment; their execution must not be represented as PASS.

## Acceptance scenarios and required assertions

| Test | OS processes | Safety invariant | Expected |
|---|---|---|---|
| `TestRecovery913CrossProcessFenceBlocksCanonicalConfirmation` | Parent + live lease owner | A canonical receipt cannot bypass a live process-owned fence; post-handoff only one proof | PASS required |
| `TestRecovery913CrashedOwnerRequiresExpiryBeforeCanonicalResolution` | Parent + exited owner | Crash does not free lease early; takeover after expiry increments generation; RPC outage cannot confirm | PASS required |
| `TestRecovery913RestartedRPCUncertaintyThenCanonical` | Independent SQLite reopenings | NotFound/outage never confirm or rebroadcast; eventual canonical receipt resolves once | PASS required |
| `TestRecovery913CrossProcessWriterLockPreservesPendingJournal` | Parent + writer-lock owner | Timeout/cancel cannot commit proof; post-unlock recovery can confirm once | PASS required |

## Verification

`bash scripts/verify-impl26-iter913.sh` runs 3 normal and 2 race repetitions of all four scenarios, then the complete inherited 912 chain. This script is intentionally chained, not a substitute for the earlier acceptance suites.

## Remaining work / no artificial percentage increase

Historical X.5 97% and PhaseX 82% are *estimates*, not certified completion. Subtasks: SQLite 98%; queue 97%; signed journal 97%; nonce/idempotency 96%; fencing/concurrency 96%; crash/restart 97%; ambiguous RPC 96%; reorg/finality 95%; double payout 96%. Outstanding acceptance includes automated isolated-node EVM chain reorg/finality and real interrupted process between signed persistence and broadcast, complete end-to-end double-payout demonstration, and transversal X.1–X.7 sign-off. 913 does not assert these are complete.

## Delivery decision

The 913 changes extend integrated OS-process recovery acceptance, but are **not yet a closed, verified general block**. Do not deploy to production or claim functional PASS until the verification script runs successfully in the project environment. Keep accumulating internal work rather than treating this file as a deployment authorization.
