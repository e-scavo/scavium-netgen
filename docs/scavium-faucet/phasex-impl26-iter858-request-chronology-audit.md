# PhaseX impl26 / iter858 — request chronology and pagination

## Scope

The cumulative 857 baseline normalizes admin audit timestamps but request listings and latest-claim lookups still sort RFC3339 timestamp strings lexically. Legacy rows with different offsets can reverse chronological ordering. This matters for latest-claim selection, administrative pagination, and queue inspection.

## Changes

- `ListClaimsByAddressPage`, `ListAdminClaims`: chronological `julianday(created_at) DESC` with deterministic ID tie-breaker.
- `ListAdminQueueClaims`: chronological `julianday(updated_at) DESC` with deterministic ID tie-breaker.
- `LastClaimByAddress`, `LastClaimByAddressAndToken`: chronological creation ordering with deterministic ID tie-breaker.
- Regression test `TestAdminChronology858ClaimListingsAndLatest` covers all five routes using mixed UTC offsets.

## Validation

`gofmt` and Bash syntax check; standalone SQLite ordering comparison PASS. Go compilation, unit tests, vet, and race tests not run successfully: available toolchain is Go 1.23.2, repository requires Go 1.24.0.

## Remaining risks

- Functional test suite must be run with Go >=1.24 and any regressions fixed before deployment.
- Legacy malformed timestamps have undefined chronology and require separate migration policy; this patch does not mutate historical rows.
- Production blockchain E2E remains deferred by project agreement.
