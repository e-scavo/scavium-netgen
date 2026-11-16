# PhaseX implementation 26 — iterations 766–768

## Scope

This cumulative cycle adds a persistent SQLite fault-injection regression for the signed payout resolution path. The scenario prepares a real signed EVM transaction, persists its journal, injects a SQLite trigger that aborts transaction-row insertion, and attempts to resolve it.

The test then closes and reopens SQLite to verify the request remains `sending`, the signed journal remains unresolved, and no payout movement was committed. After removing the injected fault, it resolves the **same** journal evidence without signing or broadcasting a new transaction. A second close/reopen verifies exactly one confirmed movement, a resolved journal, and rejection of a duplicate resolution.

- **766:** rollback across an injected transaction INSERT failure and process-style reopen.
- **767:** recoverability using the same persisted signed attempt after fault removal, followed by a second reopen.
- **768:** idempotency assertion, formatting, audit and cumulative packaging.

## Validation limitations

The new Go test is authored but **not executed** in this environment. Per the agreed workflow, Go 1.24+ test, race and EVM E2E acceptance are deferred until the operator applies a selected cumulative cut. Structural ZIP checks and `gofmt` do not constitute runtime acceptance.

This test does not prove RPC reorg handling, cross-host signer exclusivity, or complete production E2E recovery. No implementation number change.
