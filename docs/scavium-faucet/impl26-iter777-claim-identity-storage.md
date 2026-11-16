# PhaseX implementation 26 — iterations 775–777

Base: cumulative incremental 774. Deliverable: cumulative incremental 777.

- 775: Before resolving a signed payout, detect non-TEXT SQLite claim identities (including BLOB aliases) in requests, signed_transaction_attempts, and transactions. SQLite's ordinary equality does not match TEXT to BLOB with identical bytes. The check is inside the same write transaction and fails closed.
- 776: Require the selected unresolved journal's physical SQLite storage classes to match its schema (TEXT hash/sender/timestamp, BLOB signed bytes, INTEGER nonce/chain ID), rather than relying on sql.Scan coercion.
- 777: Add six adversarial regression cases covering BLOB request/journal/movement identity and malformed selected journal fields; assert no confirmation, journal resolution, or payout insertion.

These changes are defensive guards, not distributed signer exclusivity. Tests must be run on the operator's Go >=1.24 environment after the agreed application point. No claim of successful Go tests or EVM E2E is made here.
