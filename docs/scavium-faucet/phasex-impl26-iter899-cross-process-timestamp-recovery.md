# PhaseX implementation 26 / incremental 899

## Scope

Adds a real OS subprocess regression for the strict signed-journal chronology guard introduced in iterations 895-897. It extends the SQLite physical reopen scenario of iteration 898 without modifying production behavior.

## Invariants

- An unrelated resolved signed journal entry with `resolved_at` one nanosecond before `prepared_at` must block recovery even when a separate, legitimate sending claim is pending.
- Two independent child processes must each inspect the durable database and reject the historical inconsistency, including the actual startup preflight inventory callback.
- An inspection failure must not publish a new unresolved count.
- After repairing the timestamp, a new child process must accept the inventory and report exactly one pending signed attempt.
- Neither the rejected nor the repaired read-only inspections may confirm the active claim or insert reconciliation proof.

## Acceptance status

The regression has been formatted and structurally packaged, but was not run here because the available Go toolchain is 1.23.2 while go.mod requires Go 1.24+. Run `bash scripts/verify-impl26-iter899.sh` with Go 1.24+ and review all results. Do not interpret a successful read-only preflight as authorization to rebroadcast. No change to the historical X.5 97% or PhaseX 82% estimates; defer application pending accumulated functional validation.
