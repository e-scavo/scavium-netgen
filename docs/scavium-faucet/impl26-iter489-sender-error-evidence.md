# Implementation 26 — cumulative incremental 489 (487–489)

## Security boundary

The worker must never interpret an unclassified sender error as proof of non-broadcast if the sender also supplied a nonzero transaction hash. Likewise, if the caller was cancelled during the sender call, a generic error cannot justify `Fail`, which can requeue the claim. Both conditions now stop the batch with the claim retained in `sending` for hash-based/manual reconciliation. No automatic rebroadcast or nonce release is added.

## Internal iterations

- **487:** Treat a nonzero transaction hash returned alongside any sender error as possible broadcast evidence; do not call `Fail`.
- **488:** Treat a context cancelled during `Send` as uncertain regardless of the sender's error class; do not requeue or continue the batch.
- **489:** Add adversarial regression tests for both cases and a nil-worker recovery-builder safety test; review cumulative audit.

## Release gate

`gofmt` is available; local Go 1.23.2 cannot run the module requiring Go >=1.24. Run full tests, race tests, build, SQLite restart/reconciliation and live EVM fault injection before production application. No Git operations or implementation renumbering.
