# PhaseX implementation 26 — iteration 851

## Finding

Both audited and unaudited administrative retry/cancel paths previously used
request status and rejection reason only. A request with a signed transaction
journal could therefore be moved to a new state by an administrative action.
The worker already refuses queueable signed-history requests, so these admin
transitions violated its safety invariant and could leave claims stranded.

## Change

The four atomic UPDATE statements now require `NOT EXISTS` on
`signed_transaction_attempts` for the target request, regardless of the
journal's `resolved_at` value. This preserves immutable payout history and
avoids a check/update race. Existing normal state-transition behavior remains.

## Regression

`TestAdminSignedHistory851RejectsRetryAndCancellation` covers retry/cancel,
audited/unaudited, and resolved/unresolved journal entries (8 cases). It
asserts no request mutation and no new audit records.

## Certification

Static format and archive checks only in this environment. Go 1.23.2 cannot
compile this repository (go.mod requires 1.24). Run
`scripts/verify-impl26-iter851.sh` with Go 1.24+ before applying.
Operational live-chain acceptance remains deferred.
