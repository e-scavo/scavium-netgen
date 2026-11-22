# PhaseX Impl26 — iterations 1757–1760

## Durable payout evidence parity

- 1757: the shared `validateSendingEvidence1685` guard now rejects amounts exceeding EVM uint256, token decimals outside uint8, and SQLite storage-class corruption of amount/retries/decimals. Both `Ack` and `ReleaseUnsentClaim` use this guard before committing their state changes. The regression covers six corruptions in both mutations and checks atomic rollback.
- 1758: `RecoverReceivedClaims` validates `token_decimals` value and SQLite storage class for every received claim, including candidates outside LIMIT, before changing any claim to queued. Three corruptions are tested with a healthy peer and atomicity checks.
- 1759: `ListStuckSending` validates the uint8 decimals range globally before applying the recovery page limit. Two off-page corruptions are tested.
- 1760: regression runs with `-race -count=2` passed for the new tests and selected historical recovery tests; config/chain/frontend packages passed. A complete SQLite package run was attempted with a 180-second timeout but did not complete, so **no full-suite PASS is claimed**. The global suite and offline acceptance 1576 remain unverified.

The ZIP is cumulative relative to installed baseline 1619; do not apply until an explicit subsequent recommendation. No live blockchain, funds, or deployment operations were performed.
