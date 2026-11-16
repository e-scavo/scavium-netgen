# PhaseX implementation 26 — iterations 643–645

## 643 — receipt-bound terminal cardinality

`terminalObserved642` now requires exactly one **total** transaction row per claim, not just one row with status `sent`. A second row already marked `failed` or `confirmed` is still evidence of an ambiguous transaction history. It must not be ignored when finalizing a payment.

## 644 — legacy terminal consistency

The same complete-history cardinality requirement now applies to `ConfirmTransaction` and `FailTransaction`. Both checks run inside the write transaction; any earlier request/transaction updates roll back on failure. Production watcher still requires the receipt-bound interface.

## 645 — persistent restart regression

Four regression scenarios close and reopen a real SQLite database containing one `sent` transaction and one additional `failed` transaction, then attempt receipt-bound and legacy confirmation/reversion. Each must reject the transition and preserve both the request and original sent transaction states.

## Limits and acceptance

This is a defensive consistency fence, not a complete signed-journal reconciliation or a multi-host distributed signer lease. It does not retry, rebroadcast, or recycle nonces. Go tests, race tests, EVM reorg/RPC ambiguity acceptance, and multi-host coordination remain required before production deployment.
