# Implementation 26 — iteration 1024: wallet challenge creation contract

## Productive change

`Store.CreateWalletChallenge` rejects malformed challenges before persistence:
blank ID/nonce/message, zero wallet address, missing created/expiration timestamps,
non-increasing validity window, or pre-consumed challenge. The rejection uses
`domain.ErrWalletChallengeInvalid` and has no database side effects.

The creation method deliberately does not enforce wall-clock expiration because
expired challenges are intentionally inserted by existing regression fixtures;
read/consume/commit paths enforce wall-clock validity. This remaining asymmetry
should be assessed at the service boundary rather than silently changing fixtures.

## Evidence

- `TestWalletChallenge1024RejectsMalformedCreationWithoutWrites`: nine invalid
  inputs, no persisted rows, valid creation/read still works.
- Five-run focused regression, two-run adjacent SQLite regression, full chain,
  faucet and httpapi packages, and focused race detector.
- Global `go test ./...` and full SQLite package have **not** been certified.
- No live EVM tests or deployment.

## Next acceptance targets

- Consolidate X.7 role/proxy authorization transitions and canonical evidence
  at the activation boundary.
- Cross-process SQLite worker/finality recovery and idempotency acceptance.
- Complete X.1–X.7 acceptance matrix, full SQLite/global and race suites.
