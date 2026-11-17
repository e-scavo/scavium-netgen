# PhaseX / implementation 26 / internal iteration 914

## Baseline and delivery contract

Full repository baseline: iteration 904; overlays 905 through 913, in ascending order. This bundle is **914 on top of 913**. Implementation number remains **26**. Apply at repository root; only files changed by this pass are included. Do not infer deployment readiness from a static PASS.

## Internal passes (actual source modifications)

1. **Reconstruct:** rebuild the 904+905..913 repository and inspect the actual 913 process-recovery integration and the 795 child-process protocol.
2. **Production hardening:** `validFenceInput` now rejects invalid UTF-8 owner identities before they can become durable lease owners. Existing control-character, whitespace, size and TTL checks remain unchanged. This affects acquisition, renewal, release and transactional validation via the shared validator.
3. **Crash-test repair:** 913's crash-recovery test now uses an explicit 12-second crash lease mode in the existing 795 subprocess helper. This gives the parent a deterministic window to assert that a still-live lease cannot be stolen, instead of depending on the old three-second subprocess scheduling window. The helper still exits without releasing the lease. Its expiry is polled from the actual database; no fake clock is introduced.
4. **Fencing regression:** add tests for malformed owner rejection without mutation, malformed stored owner fail-closed, cancelled context no-op, and same-owner stale generation/ABA denial.
5. **Recovery matrix:** add eight independent receipt/chain/finality failure scenarios. Each starts from a durable signed attempt, verifies no confirmation/no rebroadcast, closes and reopens SQLite, confirms once with canonical evidence, and repeats idempotently.
6. **Verification wiring:** add `verify-impl26-iter914.sh` with repeated targeted tests, race tests, crash-process check, and inherited verification chain.
7. **Static review and packaging:** `gofmt`, Bash syntax and ZIP integrity checks. No Go runtime PASS is claimed for these tests in this environment.

## Acceptance targets

| Requirement | Test | Evidence status |
|---|---|---|
| Invalid UTF-8 owner rejected at API boundary | `TestFence914RejectsMalformedOwnerWithoutChangingDurableLease` | Source added; runtime pending |
| Corrupt stored owner cannot be silently reclaimed | `TestFence914MalformedPersistentOwnerFailsClosedAcrossReopen` | Source added; runtime pending |
| Cancelled fence operations cannot mutate persisted lease | `TestFence914CancelledContextCannotAcquireRenewOrRelease` | Source added; runtime pending |
| ABA generation cannot authorize renewal, release or transaction | `TestFence914OldGenerationCannotMutateSuccessor` | Source added; runtime pending |
| Wrong chain, missing receipt, wrong hash, orphan block, immature finality, reverted receipt, missing header, future block | `TestRecovery914FailClosedEvidenceMatrixAcrossPhysicalReopen` | Source added; runtime pending |
| OS-process crash retains lease until expiry | `TestRecovery913CrashedOwnerRequiresExpiryBeforeCanonicalResolution` | Timing hardened; runtime pending |
| Previous safety and regression chain | `scripts/verify-impl26-iter913.sh` | Inherited; runtime pending |

## Open work

This is **not** full PhaseX closure. Remaining X.5 acceptance includes adversarial RPC changes between observation and commit, true kill -9 after durable signing and during RPC, independent competing worker processes under load, local EVM reorg/finality integration, and end-to-end no-double-payout acceptance. X.1-X.4 and X.6-X.7 remain subject to their separate acceptance criteria.

**Decision:** retain the ZIP as an accumulated development candidate. Apply only in a development checkout with a working test toolchain, execute `bash scripts/verify-impl26-iter914.sh`, and provide the complete output before accepting it. No production deployment recommendation.
