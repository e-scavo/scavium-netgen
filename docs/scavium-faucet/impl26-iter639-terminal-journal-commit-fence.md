# Implementation 26 — Iterations 637–639: terminal journal commit fence

## Iteration 637 — terminal write-transaction evidence

`ConfirmTransaction` now checks signed-attempt hash agreement with its associated transaction inside the same SQLite write transaction as the request and transaction state changes. A mismatch rolls back both changes. Existing legacy transactions without a signed journal remain compatible.

## Iteration 638 — reverted receipt path

`FailTransaction` uses the same terminal journal check. Its existing unresolved-signed-attempt guard remains in effect. A mismatch rolls back the failure transition; no retry, rebroadcast, or nonce reuse is performed.

## Iteration 639 — regression and persistent restart

Regression tests first read a valid pending inventory, mutate the transaction hash, close and reopen SQLite, then verify both confirmation and reversion refuse to commit and preserve `sent` status. Additional tests cover matching journal and legacy no-journal confirmation.

## Limitations and acceptance gates

The watcher store interface still identifies terminal transitions by claim ID, not the exact hash observed in the canonical receipt. This fence verifies journal/transaction consistency but cannot independently bind a terminal write to the RPC-observed hash for legacy records. A future change must thread the expected hash through the watcher store interface and use a compare-and-swap predicate. Cross-host signer fencing, real process crash tests, RPC ambiguity and reorg integration tests remain P0.

Go tests could not be run in this build environment (Go 1.23.2, module requires Go >=1.24). Do not deploy before running the full suite, race detector and integration acceptance on Go 1.24+.
