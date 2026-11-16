# Implementation 26 — iterations 523–525: unbroadcast nonce recovery

- 523: Introduced `NonceManager.ReleaseUnbroadcast`, which can roll back only the latest local nonce reservation before a transaction is signed/journaled/submitted. Production still refreshes the pending RPC nonce before the next reservation.
- 524: Sender now invokes this operation for pre-journal signing, signature-integrity, cancellation, and encoding failures. This avoids nonce gaps that could otherwise stall subsequent transactions after a safe local failure.
- 525: Added regression tests for safe reuse, rejection of older/future nonce rollback, nil manager, and reset behavior.

**Important:** A journal persistence error is not eligible for rollback: the journal may have committed despite reporting an error. Broadcast errors remain uncertain and are never released. No automatic rebroadcast or nonce reuse after possible submission.

Go tests are not certified in this environment: installed Go is 1.23.2; go.mod requires 1.24+.
