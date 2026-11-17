# PhaseX implementation 26, cumulative iteration 852

## Finding

`AdminCancelClaim` accepted an arbitrary `reason`, while both retry paths only protected the canonical `cancelled by admin` rejection marker. Direct callers could cancel with a custom reason and then requeue the rejected claim, bypassing administrative cancellation. The public admin handler currently supplies the canonical reason, but the store API did not enforce this invariant.

## Correction

The direct cancellation path now always persists the canonical cancellation marker, matching `AdminCancelClaimWithAudit`. Both direct paths reject invalid stores, nil/cancelled contexts and empty IDs before SQL. The existing reason argument remains for interface compatibility but no longer changes the durable cancellation marker. Regression tests cover custom/empty reasons, retry protection and invalid boundaries.

## Validation and limitations

Run `bash scripts/verify-impl26-iter852.sh` with Go 1.24+. Local Go 1.23.2 cannot compile the module; no Go test success is claimed. This is cumulative on the last fully user-applied 827 baseline and retains implementation 26. Operational live-chain acceptance remains deferred.
