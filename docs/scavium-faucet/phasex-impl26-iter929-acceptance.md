# PhaseX implementation 26 — Iteration 929 acceptance

Base: user-supplied full implementation 26 with iteration 928 applied. This patch is cumulative relative to 928 and resets only after user confirms application.

## Reported regression

`TestRecovery914FailClosedEvidenceMatrixAcrossPhysicalReopen/reverted-receipt` failed during canonical recovery with `context canceled` and `renew reconciliation fence: context deadline exceeded`.

## Root cause and change

The matrix reused `recovery913Run`, which acquires a one-second lease. A relatively expensive inventory and reconciliation scan can outlast that lease on loaded systems. This test is intended to assert canonical evidence and durable idempotent recovery, not short-lease expiration. Iter929 uses a matrix-specific helper with a 15-second lease and a bounded 30-second parent context, preserving the existing production fence/heartbeat behavior. Other tests specifically exercise lease expiry, cancellation, and contention.

## Acceptance

1. All eight invalid-evidence scenarios fail closed, without broadcasting.
2. Each scenario permits exactly one later canonical recovery after physical SQLite reopen.
3. Idempotent repeat leaves exactly one confirmation and zero unresolved attempts.
4. Dedicated short-lease and cancellation tests remain unchanged.
5. `bash scripts/verify-impl26-iter929.sh` passes, including race tests and complete Go suite.

## Execution status

Static `gofmt`, shell syntax, ZIP integrity and differential verification performed. Go tests attempted but could not start because required Go modules are absent from this environment and proxy.golang.org is unreachable. No functional PASS is claimed.
