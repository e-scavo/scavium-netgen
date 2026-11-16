# Implementation 26 — iterations 598–600: disabled-worker recovery parity

## 598 — startup safety gate

Disabled live workers now run the same full read-only `verifyLiveRecoveryInventory592` as enabled workers after canonical reconciliation. This preserves inspection of the entire signed history, including detached unresolved attempts, historical replay risks and duplicate nonce/hash evidence, rather than relying solely on an unresolved count. No broadcast, retry, nonce release or journal mutation is authorized.

## 599 — regression

`TestDisabledStartupRejectsDetachedSignedJournal600` creates a confirmed request with an unresolved signed journal and verifies that disabling the worker cannot make the live startup accept it.

## 600 — regression integrity

Corrected the previous orphan-restart regression's timestamp fixtures to RFC3339 and removed the deferred second close of the same store, so it exercises the intended detached-journal invariant rather than failing early on malformed chronology.

## Acceptance boundary

Requires Go 1.24+ for actual tests, race/build and EVM integration. This is not proof of multi-host signer exclusivity or crash/restart acceptance. Do not deploy to production until the accumulated tests pass.
