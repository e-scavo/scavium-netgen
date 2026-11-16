# PhaseX implementation 26 — cumulative iteration 759

Base: incremental 756. Internal passes 757–759.

- **757**: Direct SQLite signed resolution checks all *other unresolved journal entries* for duplicate transaction hashes and signer/chain/nonce collisions in the same write transaction as resolution. It fails closed before changing requests, transactions or signed journal.
- **758**: The same transaction checks historical `transactions` rows belonging to other requests to prevent double attribution of one mined hash, including already terminal history. Tightens stored hash syntax (`0x` plus 64 hex digits).
- **759**: Adds adversarial rollback regression scenarios for cross-claim journal collisions and historical transaction hash reuse. The tests are authored but intentionally not claimed as executed; Go 1.24+ suite remains reserved for the user's application environment.

The direct resolution API still requires the caller to supply independently verified canonical receipt evidence; this work does not convert it into a standalone chain verifier. It never rebroadcasts signed bytes, retries a claim or reuses a nonce.

Acceptance outstanding: restart/recovery E2E, ambiguous RPC and reorg integration, multi-host signer coordination, complete Go/race/EVM tests. No production deployment recommendation.
