# PhaseX implementation 26 — incremental 532–534

## 532 — blocked sender precedence

The serialized sender checks both uncertain broadcast and uncertain journal
persistence latches before calling the external signer address provider. A
blocked sender therefore does not perform signer-dependent work on retries.

## 533 — cancellation after durable journal preparation

When a journal returns success but the request context is cancelled before
submission, the sender does **not** call `SendTransaction`. The signed attempt
remains reserved and the sender latches `JournalBlockedError` until explicit
reconciliation and sender reconstruction. The journal may have committed; no
automatic nonce release or retry is safe.

## 534 — regression checks

Added focused tests for post-commit cancellation, blocked retry, reserved nonce,
and successful-journal normal broadcast. Tests must be run with Go 1.24+ and
then validated against a real EVM node; this environment only provides Go 1.23.2.

## Remaining limitations

This in-process latch is not a distributed lock. Restart safety still depends
on canonical, fenced startup reconciliation and a single authorized writer.
