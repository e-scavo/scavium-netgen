# Implementation 26 / iterations 628-630: cross-page EVM evidence consistency

## Iteration 628: unique on-chain hash across all pending claims

`ListPendingTransactions` now checks all `sent` claims for transaction hashes reused by different claims before applying the watcher's `LIMIT`. The comparison normalizes hex case; the watcher fails closed rather than attributing one receipt to multiple payouts.

## Iteration 629: signed journal is authoritative

For `sent` claims with a persisted signed attempt, the transaction row must contain the same hash as the signed journal (case-insensitive). A mismatch anywhere in the full pending inventory fails the read, including outside the selected page. Legacy claims with no signed journal remain supported.

## Iteration 630: regression coverage and limits

Added tests for duplicate hashes on separate pages, journal mismatch outside the selected page, and matching journal evidence. These tests are included but **not executed** in the available Go 1.23.2 environment; `go.mod` requires Go >= 1.24.0.

These checks are sequential reads rather than a single SQLite snapshot. They do not replace the distributed signer lock, complete crash/restart acceptance, RPC ambiguity/reorg tests, or a full Go 1.24+ race/build test pass. They never trigger automatic rebroadcast, retry, or nonce reuse.
