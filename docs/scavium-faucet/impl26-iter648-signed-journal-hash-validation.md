# Implementation 26 — iterations 646–648: signed-journal hash validity

## 646 — global read-side validation
The pending watcher inventory now checks the **entire** `sent` request set for malformed signed-attempt hashes before pagination, including missing prefix, incorrect length, nonhexadecimal bytes, NULL and the zero hash. A matching but malformed pair of persisted hashes cannot be considered sufficient evidence.

## 647 — terminal commit-side validation
`validateTerminalEvidence637` now checks both the transaction and signed-attempt hash shape and nonzero value, in addition to hash equality, inside the terminal write transaction. This also protects legacy terminal methods when a signed journal exists.

## 648 — regression matrix
`watcher_journal_hash_iter648_test.go` exercises malformed journal hashes beyond page one across SQLite close/reopen, terminal rollback and a valid case-insensitive journal hash. No automatic requeue, nonce reuse or broadcast retry was introduced.

## Limitations
These are corruption/integrity fences, not a substitute for cryptographic signed transaction decoding, multi-host signer fencing, RPC ambiguity reconciliation, or full integration tests. Go tests must run on Go 1.24+ before deployment.
