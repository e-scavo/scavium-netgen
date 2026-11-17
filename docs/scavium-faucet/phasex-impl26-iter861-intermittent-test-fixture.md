# PhaseX implementation 26 — iteration 861: intermittent test fixture failure

## Reported reproduction

The user observed an intermittent `UNIQUE constraint failed: requests.id (1555)` in `TestAdminCancel852CannotBeRetriedThroughCustomReason`, sometimes only during full suites launched by verification scripts. The failure happens at the test fixture `CreateClaim`, **before** exercising cancellation or retry logic. No evidence from the failure alone establishes a production payout bug.

## Change

Each reason subtest now uses a distinct request ID derived from `t.Name()` instead of sharing `cancel-reason-852`, and checks that its fresh fixture has no pre-existing row for that ID before insertion. This prevents accidental reuse of a primary key across subtest cases and makes fixture contamination explicit if it recurs. The production cancellation/retry logic is unchanged.

## Limitations and next steps

This is a defensive fixture correction, not a proven root-cause analysis of the intermittent error. The fresh SQLite database creation and schema-image cache should be examined if the issue recurs. The new script repeats the failing test 20 times before vet, full and race suites. Go tests could not be executed in the packaging environment (Go 1.23.2 versus module requirement 1.24). Do not mark the cumulative incremental as verified until these tests pass in the user's Go 1.24 environment.
