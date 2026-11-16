# Implementation 26 — Iterations 661–663: sent signed cryptographic fence

- 661: In the same read transaction as global sent-inventory checks and pagination, scan every sent claim with a signed journal and verify its raw EVM signed transaction, chain ID, nonce, recovered sender and transaction hash. This applies beyond LIMIT.
- 662: Repeat cryptographic verification inside the terminal write transaction for both receipt-bound and legacy transitions. Corrupt evidence causes rollback, not a payout status change.
- 663: Add persistent restart regressions for raw bytes, nonce and chain mismatches, four terminal paths, and a valid control. No rebroadcast, automatic retry, or nonce recycling.

This is a fail-stop integrity barrier, not complete recovery or distributed signer fencing. The new tests still require Go >=1.24 and integration execution. The cryptographic scan scales with the number of sent journal records; monitor operational latency before production acceptance.
