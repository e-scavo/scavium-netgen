# PhaseX implementation 26 — internal iterations 652–654

## Iteration 652: operator read is not merely a string hash lookup

`SignedTransactionAttempt` now reads the persisted signed bytes and the full nonce/sender/chain metadata, rather than returning bytes on the basis of a syntactically valid `tx_hash` alone. It remains a read-only, unresolved-attempt lookup and never rebroadcasts transactions.

## Iteration 653: cryptographic and SQLite type validation

The read requires exact SQLite storage classes, a nonzero canonical-length hash, a valid sender address, a nonnegative nonce, and a positive chain ID. It reuses `validateStoredSignedAttempt` to decode the EVM transaction and verify its hash, nonce, protected chain ID, and recovered signer. Errors fail closed; no repair or automatic retry is performed.

## Iteration 654: persistent corruption regressions

`TestSignedAttemptLookup654PersistentCryptographicIntegrity` checks a valid read, corrupts the persisted journal (signed bytes, nonce, chain, sender, hash, or SQLite storage classes), closes SQLite, reopens the same database, and verifies the direct operator read fails. Additional tests reject missing context and claim ID.

## Limits and remaining acceptance

This strengthens the direct operator reconciliation API. It does not by itself verify every historical *resolved* signed payload during watcher polling; the existing watcher integrity checks validate hashes and journal resolution. Cross-host signer fencing, RPC ambiguity acceptance, chain reorganization tests, Go 1.24+ tests/build/race, and end-to-end integration remain outstanding. No production rollout is authorized by this change alone.
