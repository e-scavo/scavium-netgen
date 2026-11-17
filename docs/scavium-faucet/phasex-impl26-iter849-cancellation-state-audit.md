# PhaseX implementation 26 — cumulative iteration 849

## Baseline and scope

Source of truth: complete iteration 827 plus cumulative 848. This change remains implementation 26 and cumulative relative to complete 827.

## Finding: cancellation of terminal rejected requests

Both `AdminCancelClaim` and `AdminCancelClaimWithAudit` used a SQL exclusion (`NOT IN (sending, sent, confirmed)`). This allowed `rejected` rows to be updated again, and the audited route appended a second cancellation audit despite no meaningful lifecycle transition. An unknown future status would also be implicitly cancellable.

## Fix

Both paths now use the same explicit allowlist of cancellable states: `received`, `validated`, `queued`, `failed`, `paused`. `sending`, `sent`, `confirmed`, `rejected`, and any unknown state are not cancellable. Repeated cancellation returns false; the audited route writes no second audit. The change preserves the existing atomic SQL conditional update, so racing transitions cannot bypass the eligibility predicate.

## Regression

`TestAdminCancellation849StateTransitions` tests both administrative entrypoints, all nine currently declared statuses, expected state, audit count, and idempotent second cancellation of eligible requests (18 primary subtests plus repeated cancellations).

## Verification limits

Go format and shell syntax checked. Local Go is 1.23.2 while go.mod requires >=1.24.0; Go compile, vet, full tests and race tests could not run in this environment. Run `bash scripts/verify-impl26-iter849.sh` under Go >=1.24 before applying. Live-chain operational E2E remains deferred.

## Recommendation

Do not apply until Go 1.24+ tests are executed successfully and remaining functional hardening is reviewed. No new implementation number is authorized.
