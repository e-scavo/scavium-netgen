# Iter2009–2012 — Signed journal payload integrity at Ack

Subsystem: SQLite signed transaction journal / acknowledgement.

The previous Ack validation checked the hash string and metadata storage types, but did not re-decode the persisted signed bytes. A changed nonempty BLOB could pass the type check. The new validator runs in the same transaction and checks the signed transaction hash, nonce, protected chain ID and recovered sender against the persisted journal.

Regression cases: alternate signed transaction with a different nonce (2010); alternate signer with same nonce/chain (2011); replacement committed from a second SQLite connection (2012). Each case checks rejection and repair. Targeted tests and targeted race PASS. Full general suites and real-chain E2E remain pending.
