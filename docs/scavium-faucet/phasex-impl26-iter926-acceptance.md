# PhaseX implementation 26 — iteration 926 acceptance

## Scope

This iteration shifts from manual-review inventory to the payout terminal-resolution barrier. `resolveConfirmedSignedAttemptTx` now checks historical and unresolved signed-attempt collisions through SQLite physical text representations, including BLOB-encoded hashes and sender identities. The collision barrier covers resolved and unresolved rows before any payout state transition. Historical `transactions` collisions also compare cast hash identities.

## Security invariants

- A transaction hash or sender/chain/nonce reused by another claim cannot authorize a second terminal payout.
- Corrupted SQLite physical storage classes cannot bypass the collision barrier.
- Failed resolution leaves request `sending`, journal unresolved, and transaction history unchanged.
- No rebroadcast, RPC assumption, or synthetic confirmation is introduced.

## Test matrix

`TestResolution926HistoricalJournalCollision`: unresolved BLOB hash, resolved BLOB hash, resolved BLOB sender/nonce; all must reject resolution and retain `sending`.

`bash scripts/verify-impl26-iter926.sh` runs repeated targeted tests, race tests and inherited verification. These tests require Go 1.24+ and must be executed in the target environment; local syntax and packaging checks do not establish functional acceptance.

## Remaining acceptance

Local EVM node integration, crash after signing before RPC, ambiguous RPC response, multi-process restart, reorg/finality, no-double-payout end-to-end, and cross-phase X.1–X.7 regression. No acceptance percentage is upgraded without execution evidence.
