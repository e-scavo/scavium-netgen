# PhaseX implementation 26 — iteration 868

Base: full iteration 864 with cumulative patches 865–867. Delivery is cumulative against full 864, not against 867.

## Finding

`scanClaim` previously passed persisted `requests.address` to `common.HexToAddress` without validating syntax. The conversion can silently map malformed input to an unintended address. Iteration 868 rejects malformed stored claim recipient addresses before returning a claim, including during legacy `DequeueBatch` full-inventory scan. The transaction must fail without reserving any payout when a later queued row contains a malformed recipient.

## Regression

`TestClaimRecipientIntegrity868FailsClosedBeforeReservation` checks malformed, short, empty and nonhex addresses in a later queued row. Verification script repeats focused regressions, then runs vet, full suite and race.

## Validation status

Go tests not executed in the packaging environment: local Go 1.23.2 is below go.mod minimum 1.24.0. `gofmt`, `bash -n`, and ZIP integrity checked. User validation required. This does not certify full payout recovery, nonce, finality, fencing, or blockchain E2E.
