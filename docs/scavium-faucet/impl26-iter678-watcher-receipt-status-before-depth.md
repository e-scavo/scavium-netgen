# PhaseX impl26 — internal passes 676–678

- 676: Validate EVM receipt status before the confirmation-depth early exit. A malformed status must fail closed even if the transaction is not yet sufficiently confirmed.
- 677: Validate the second receipt as independent RPC evidence: negative/missing block number, wrong transaction identity, empty block hash, and invalid status fail closed. Legitimate changes of valid receipt data (reorg) remain pending without a terminal write.
- 678: Add regression tests for malformed first and second receipts and a positive unconfirmed receipt. Preserve no-auto-rebroadcast/no-nonce-reuse policy.

Tests must run on Go >=1.24 before production use. This is a cumulative partial ZIP; do not use it as a full repository replacement.
