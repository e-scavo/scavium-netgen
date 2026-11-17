# PhaseX implementation 26 — iteration 927 (cumulative since 904)

## Production change

The confirmed signed payout resolution now refuses to transition `sending` to `confirmed` when the same claim has any other signed journal entry, including resolved entries. It also refuses any existing payout transaction with a byte-equivalent `request_id`, including BLOB storage. Both checks run in the existing SQLite write transaction before the terminal state update. They do not broadcast, retry or repair an ambiguous payment.

## New regression tests

- `TestResolution927SameClaimResolvedHistory`: a resolved attempt plus a single unresolved attempt must not confirm.
- `TestResolution927BlobHistoricalPayout`: an existing transaction with a BLOB `request_id` must not be overlooked.
- Both assert the claim remains `sending` and the unresolved journal entry remains intact.

## Acceptance status

`gofmt`, Bash syntax and cumulative archive CRC are locally checked. Go test and race tests are NOT executed in this environment (Go 1.23.2 vs module Go 1.24). Run `bash scripts/verify-impl26-iter927.sh` in the Go 1.24 environment, and investigate any failures before applying. This is not an end-to-end EVM acceptance.

## Packaging

The 927 archive is cumulative over the last applied full 904 baseline, not a 926-only differential. Do not reset the cumulative baseline until the operator confirms applying it.
