# Implementation 26 — iterations 655–657: signed journal metadata fail-stop

## Iteration 655 — SQLite storage-class guards

The watcher now rejects `sent` transaction hashes and signed-journal hashes whose SQLite storage class is not TEXT. Hash-looking BLOBs must not be silently coerced into authoritative EVM evidence.

## Iteration 656 — signed journal metadata inventory and terminal guards

The pending-inventory snapshot checks all sent claims (not only the selected page) for malformed signed payload storage, empty signed bytes, invalid nonce or chain ID, malformed sender representation, and invalid timestamp storage classes. The same metadata checks run inside the SQLite transaction before any terminal state is committed, including legacy and receipt-hash-bound methods. This is a *metadata* check; it is not cryptographic validation of every resolved journal in the watcher loop. The operator's direct unresolved-attempt lookup performs full signed-byte cryptographic verification.

## Iteration 657 — persistent restart regression

A table-driven regression reopens a real SQLite file and exercises malformed signed payload, nonce, chain ID, sender and timestamps, including an invalid claim outside the first page. It also checks all four terminal methods roll back and preserve `sent` state. Tests were added but could not be executed in the authoring environment because the installed Go toolchain is 1.23.2 and the project requires Go >= 1.24.

## Safety and residual risks

No automatic broadcast, requeue, nonce reuse or journal resolution is introduced. Existing legacy fixtures with intentionally synthetic signed bytes remain compatible; end-to-end cryptographic validation of resolved sent journals and multi-host signer fencing remain open. This patch is not production-acceptance evidence without Go tests, race checks and RPC/reorg integration tests.
