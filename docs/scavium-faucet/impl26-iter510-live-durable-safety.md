# Implementation 26 — cumulative internal iterations 508–510

## Iteration 508: require signed journal in live sender

Production startup now calls `RequireDurableLiveSafety` after wiring the SQLite journal. A live sender without the journal fails before RPC or nonce reservation. Standalone sender test fixtures preserve their existing opt-in behavior.

## Iteration 509: require pending nonce in live sender

Production no longer silently falls back from `PendingNonceAt` to confirmed `NonceAt` when the pending capability is unavailable. This prevents reusing a nonce occupied by an unconfirmed transaction. Lightweight test clients may still use confirmed nonce unless strict live safety is enabled.

## Iteration 510: reset and regression coverage

The pending requirement persists across `NonceManager.Reset`. Added tests for absent journal, pending capability absence and pending re-seeding. No automatic rebroadcast or retry of uncertain transfers was introduced.

## Validation and release gate

`gofmt` and cumulative ZIP integrity are checked. Go tests and race tests remain unverified in this environment until a Go 1.24+ toolchain and dependencies are available. Do not apply to production before these checks pass.
