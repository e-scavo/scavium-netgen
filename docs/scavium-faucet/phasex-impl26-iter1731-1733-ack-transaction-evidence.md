# Implementation 26, iterations 1731-1733: Ack transaction evidence

## Scope

`Ack` already validates persisted `sending` claim evidence (iteration 1729). These iterations add a separate validation of the incoming transaction metadata before the claim is committed as `sent`.

- Iter1731: reject negative `ValueWei` and nonzero reversed transaction timestamps.
- Iter1732: reject nonzero `CreatedAt` and `UpdatedAt` in the future.
- Iter1733: add four atomicity regressions for these cases and run focused normal/race checks.

A transaction with no hash remains the existing dry-run path. For signed attempts with a hash, omitted (`zero`) timestamp fields and nil `ValueWei` retain historical compatibility. No chain submission or production database migration was performed.

## Validation

- Focused Ack and watcher regression selection: PASS.
- Focused selection `go test -race -count=2`: PASS.
- `config`, `chain`, `frontend`: PASS.
- Full SQLite package attempt: timed out at execution level; **not certified**.
- Global normal/race and offline acceptance 1576: **not certified**.

## Remaining work

Verify the full SQLite package and global test matrix under a sufficiently long execution window, then audit the other persistence transitions and PhaseX acceptance contracts. Do not apply this cumulative ZIP until an explicit application recommendation is issued.
