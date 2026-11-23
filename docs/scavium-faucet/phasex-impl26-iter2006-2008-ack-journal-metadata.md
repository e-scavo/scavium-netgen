# Impl26 Iter2006-2008 — Ack signed journal metadata

The signed journal's hash and chronology are insufficient by themselves to authorize `sending -> sent`. Iter2006 validates the signed bytes' storage class and presence, nonce, chain ID, and sender address before the acknowledgement mutation. The checks run inside the existing transaction and fail closed using `ErrUnresolvedSignedTransaction`.

Iter2007 exercises nine SQLite corruption variants and verifies no partial mutation, then successful repair. Iter2008 confirms a separate connection's committed corruption is detected. The focused offline tests PASS with Go 1.23.2. Race compilation exceeded the execution window, so race remains unverified for this block. No full suite or real-chain E2E claim is made.
