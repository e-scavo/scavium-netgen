# PhaseX Impl26 — Owner campaign authority and historical access — iter3988

## Effective contract (local implementation)

| Operation | Wallet proof | Recorded campaign owner | Current token owner | Token enabled | Audit mutation |
|---|---|---|---|---|---|
| Wallet list | required | must match signer | source token must match signer | not required | none |
| Wallet create | required | new record = signer | destination token must match signer | required | one on success |
| Wallet update | required | must match signer | both source and destination tokens must match signer | both required | one on success |
| Wallet disable | required | must match signer | source token must match signer | required | one on success; repeat rejected |
| Admin list | privileged bearer | not filtered | not filtered | not required | none |

## Historical ownership

Token transfers do not silently transfer campaign ownership. A transferred historical campaign remains visible to the privileged administrative listing, while Wallet list and mutations require current token authority. A later return of the token can restore Wallet access to the original recorded owner. The admin bearer is privileged, **not** a distinct read-only historical role.

## Boundaries still open

- Product acceptance of differentiated administrative roles, if required, is not implemented by this contract.
- External Wallet interoperability and complete API acceptance remain outstanding.
- Multi-process and rollback certification, 46 external E2E cases, real RPC/EVM finality/reorg, and historical PX1.3 snapshots remain outstanding.
- SQLite integral and general race are deferred to the user's local environment.

This matrix records observed code behavior and is not an external certification.
