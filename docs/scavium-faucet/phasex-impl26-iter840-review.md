# PhaseX implementation 26 — cumulative 840

Baseline: full 827 + cumulative patch 839. Do not renumber implementation 26.

## Production fixes

The SQLite confirmation journal persists confirmation counts as signed int64. The 839 fix rejected an unrepresentable `minConfirmations` for the single-claim confirmed RPC path, but the operator batch, one-shot, renewing, and diagnostic observation entrypoints did not consistently reject the same input before opening leases or performing RPC. These entrypoints now reject thresholds greater than math.MaxInt64; the observation helper also rejects nil dependencies and canceled contexts before SQLite access.

## Regression and validation

New `TestFencedRecovery840InvalidFinalityAcrossEntryPoints` checks all four entrypoints, no observation/confirmation/payout broadcast on invalid input, and subsequent valid observation. Script `scripts/verify-impl26-iter840.sh` runs targeted regressions, go vet, complete tests and race tests.

Local validation: gofmt and bash -n pass; Go test cannot execute with installed Go 1.23.2 because go.mod requires >= 1.24.0. The code and test are **not certified**. Real-chain operational E2E remains explicitly deferred.

## Apply recommendation

Do not apply cumulative 840 yet. Last user-validated base is 827. Patch 840 is cumulative relative to 827, not relative to 839. Next priority is Go >= 1.24 full-suite execution, correction of any failures, then broader product audit for X.2/X.3/X.4/X.6/X.7.
