# PhaseX implementation 26 — Iter894: physical startup gate across ambiguous RPC

## Scope

The cumulative incremental is based on the complete Iter864 repository, including all previous changes through Iter893. Implementation 26 is unchanged.

## New integration regression

`TestRecovery894PreflightAcrossPhysicalRestartsAndAmbiguousRPC` uses the actual `ConfirmedRecoveryPreflight422` startup callback across multiple independently opened SQLite handles. It tests:

1. A durable unresolved signed transaction after a physical database close/reopen.
2. Receipt absent (`ethereum.NotFound`) on the first startup: preflight fails closed, signed evidence remains, no broadcast.
3. Ambiguous upstream timeout on a second physical startup: the same fail-closed invariants hold.
4. A third physical startup with a canonical successful receipt for the **original persisted hash**: preflight resolves the original transaction, records exactly one confirmation proof and leaves no unresolved journal.
5. Repeated preflight on the same handle and another physical restart after resolution: both remain idempotent, with no retransmission or duplicate proof.

No production RPC or payout authorization logic was changed in Iter894. The test extends previous unit-level and store-level scenarios to the worker's actual startup gate.

## Verification and limits

`bash scripts/verify-impl26-iter894.sh` runs the new test with `-race -count=10`, then all prior cumulative checks. Formatting, shell syntax and ZIP integrity are checked during packaging. Go 1.24+ is required and unavailable in the current execution environment; this test is **authored, not executed**, and must not be reported as passing. It does not simulate a SIGKILL during a live RPC call or substitute for on-chain E2E.

## Pending

Crash at the signed-journal/broadcast boundary, cross-process lease expiry, delayed provider responses, canonical reorg/finality, no-double-payout integration, and full Go 1.24+/race/E2E acceptance. Historical estimates X.5 97%, PhaseX 82% are not raised without functional evidence. Application remains deferred.
