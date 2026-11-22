# Implementation 26 — Iterations 1761–1763: transaction-history replay fence

## Scope

An unsigned-looking claim is not necessarily safe to requeue. Durable `transactions` rows can survive a missing signed-attempt journal. The old checks only joined `signed_transaction_attempts`, allowing corrupted `received` and `queued` states with existing payout transaction history to be re-authorized.

- **1761:** `RecoverReceivedClaims` rejects the entire received inventory if any received claim has a transaction record, before changing any status. This applies beyond the requested `limit`.
- **1762:** `DequeueBatch` rejects queueable claims (`received`, `validated`, `queued`, `paused`) with any transaction record, before reserving a new payout. This also applies beyond the requested batch size.
- **1763:** New atomicity regressions and race-enabled selected recovery/dequeue tests. Both guards run inside the existing SQLite transactions, preserving the reconciliation and signed-attempt fences.

## Verification

- Selected recovery and dequeue regression suite: PASS.
- Selected suite under `-race -count=2`: PASS.
- `config`, `chain`, `frontend` packages: PASS.
- Full SQLite package attempted but did not complete within available execution time; no full PASS claimed.
- Full repository and offline acceptance remain unverified for this cumulative revision.

## Operational impact

These are fail-closed safeguards. A damaged claim with conflicting transaction history requires investigation rather than automatic requeue. No migration, schema change, or production deployment was performed.
