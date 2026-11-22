# Implementation 26, iterations 1754-1756: received recovery evidence

## Production changes

`RecoverReceivedClaims` now rejects noncanonical SQLite storage classes for `amount_wei` and `retry_count`, and rejects amounts above EVM uint256. Checks apply to the entire `received` inventory before any transition, including records outside the requested limit. Existing transaction fencing and rollback remain in force.

## Regression evidence

`TestRecovery1754RejectsStorageAndEVMOverflowAtomically` covers oversized amounts and BLOB-typed amount/retry values, including an unaffected healthy peer. `TestRecovery1755AcceptsMaximumUint256` confirms the upper boundary is accepted.

Focused Go SQLite recovery/fence tests passed twice under `-race`. Config, chain and frontend tests passed normally. Full SQLite package, global normal/race and offline acceptance 1576 are **not certified** by this iteration.

## Deployment

This is part of the cumulative 1620-1756 incremental relative to installed baseline 1619. Do not apply until the project-wide cumulative acceptance decision.
