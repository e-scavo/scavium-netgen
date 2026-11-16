# PhaseX implementation 26 — internal iterations 727–729

## 727: full signed-envelope precommit validation

A precommit reconciliation formerly checked the global journal snapshot for duplicate claim IDs, transaction hashes and sender/chain/nonce combinations, but inspected only the selected claim's signed bytes. A different unresolved claim could have a malformed signed payload and remain undetected during this commit attempt.

`ValidateJournalEnvelopes729` now validates the complete journal's identities, sender, signed transaction encoding, signature, chain ID, nonce and transaction hash before RPC. Any malformed unrelated record fails closed.

## 728: independent byte ownership

The SQLite precommit snapshot copies the signed bytes for every record before validation, so the validation uses an independent immutable view of the journal read.

## 729: regression coverage and cumulative packaging

Added positive and adversarial chain validation tests, plus a SQLite regression that corrupts the signed bytes of a different unresolved claim and requires the selected claim to remain `sending` without RPC.

## Limits

No automatic resend or nonce reuse. This is an additional integrity gate, not a substitute for distributed signer exclusivity, end-to-end EVM recovery tests or a Go >=1.24 toolchain. The Go test suite cannot run in the available Go 1.23.2 environment.
