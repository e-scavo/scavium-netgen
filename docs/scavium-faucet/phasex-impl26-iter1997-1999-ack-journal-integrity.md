# PhaseX implementation 26 — Iterations 1997–1999

## Scope

Strengthen the SQLite signed-transaction journal boundary of `Ack`, without changing network, Wallet, nonce or EVM execution behavior.

- **1997**: require a TEXT `tx_hash` with a complete, valid, roundtripping 32-byte hexadecimal representation. The existing case-insensitive comparison with the caller's transaction hash is preserved. A journal BLOB that database/sql could coerce into a Go string is not accepted as durable acknowledgement evidence.
- **1998**: prove the BLOB mutation is rejected with claim and unresolved journal unchanged, then prove repair allows acknowledgement.
- **1999**: reject malformed prepared hashes before any claim mutation.

## Offline evidence

- `TestAck1998RejectsBlobJournalHashAndRecoversAfterRepair`: PASS.
- `TestAck1999RejectsMalformedJournalHashWithoutMutation`: PASS.
- `TestSignedAttemptDurableFailClosedAndAck`: PASS.
- Historical `TestFailRequiresSendingAndIncrementsOnceIter62`: PASS.

## Deferred

Full SQLite, general Go, race and PhaseX acceptance suites; real RPC/Wallet testing; finality/reorg and X.7 authority certification. No E2E certification or overall percentage increase.
