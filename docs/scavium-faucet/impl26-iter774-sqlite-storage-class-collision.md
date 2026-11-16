# PhaseX / implementation 26 / incremental 774

## Iteration 772: signed journal collision storage classes

`resolveConfirmedSignedAttemptTx` now rejects conflicting journal rows where SQLite has stored `tx_hash`, `sender_address`, `chain_id`, or `nonce` with an unexpected storage class. SQLite `LOWER(BLOB)` comparisons do not reliably match the existing `LOWER(TEXT)` collision barrier; `CAST(... AS TEXT)` detects the alias, and the malformed row causes fail-closed resolution.

## Iteration 773: historical movement collision storage classes

The same fail-closed barrier applies to historical `transactions.tx_hash` rows stored as BLOB. A transaction already attributed to a different request must not be reusable solely because the storage type differs.

## Iteration 774: adversarial regression and packaging

`TestResolution774RejectsBlobEncodedHistoricalIdentities` exercises both BLOB collision paths against real SQLite and verifies that failed resolution does not confirm the request, resolve its signed journal, or insert a payout movement.

No rebroadcast, nonce release, schema migration or change to implementation number is introduced. Tests require the agreed Go 1.24+ environment; static formatting and ZIP checks alone do not establish functional acceptance.
