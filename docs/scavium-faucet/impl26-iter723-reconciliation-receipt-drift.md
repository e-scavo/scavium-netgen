# PhaseX / implementation 26 / incremental 721-723

## Scope

- **721:** The persisted signed-transaction reconciliation orchestrator now compares `GasUsed` and `ReceiptStatus` between its initial journal inspection and its independent pre-commit inspection, in addition to the transaction hash, block identity and confirmation depth. Both inspections already perform internal double-reads of the canonical receipt. This closes a gap in the cross-inspection consistency check: RPC views can be individually stable yet mutually inconsistent.
- **722:** Reject missing or canceled contexts at the entry of `ReconcileConfirmedSignedTransactions` before accessing the store or RPC client.
- **723:** Add adversarial and positive regression tests covering four receipt observations, gas drift between otherwise stable canonical inspections, preservation of an unresolved journal on drift, a stable confirmation path, and a nil context.

## Safety properties

The recovery path remains read-only until canonical confirmation is rechecked; no automatic rebroadcast, nonce reuse or retry permission was added. A mismatch between the two inspections aborts resolution. These tests are source-level additions and **have not been executed** in this environment: installed Go 1.23.2 is below the project's required Go 1.24.

## Remaining acceptance blockers

Full durable restart/rollback and ambiguous-RPC integration tests; distributed signer exclusivity; reorganization E2E; Go 1.24+ unit, race and build validation. Do not deploy this incremental to production until these gates are verified.
