# Implementation 26 — cumulative iterations 526–528: ambiguous journal fail-stop

## Security finding

A durable signed transaction journal may commit a write and still return an error (for example a cancelled request after the commit, or an uncertain storage response). Prior to iteration 526, `EthSender.Send` called `nonceMgr.Reset()` and returned a generic error. The next invocation of the same sender could continue to allocate and sign new payouts without reconciling that potentially committed signed attempt.

## Changes

- **526:** latch any `PrepareSignedTransaction` error in the sender. No broadcast occurs; all later sends on the same instance return a typed `JournalBlockedError` without further RPC or journal calls. Preserve the reserved nonce high-water rather than resetting it.
- **527:** the latch survives replacing the journal and resetting the nonce manager. It can only be cleared by reconstructing the sender after operator reconciliation, never automatically.
- **528:** regression tests for uncertain commit, deadline propagation, latch persistence, and successful journal/broadcast path. `IsSenderBlocked` recognizes both broadcast and journal blockers.

## Operational limitations

This in-memory latch is **not** a substitute for persistent restart reconciliation. A restarted sender must still perform the existing canonical journal inventory and fenced recovery before accepting new payouts. Never automatically requeue or rebroadcast a signed attempt based solely on a journal error. Go >= 1.24 tests, race, build and live EVM integration remain unverified in this environment.

Functional estimates remain PhaseX 80% / X.5 97%, pending integrated acceptance.
