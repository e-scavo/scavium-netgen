# Implementation 26 — Iterations 610–612: watcher ownership gate

## Scope

The receipt watcher is an independent writer of terminal SQLite state, including when the payout worker is disabled. Previously only the worker preflight verified that the local signer lock, SQLite lock, and pinned SQLite inode remained intact. Iterations 610–612 add an optional safety callback to the watcher and wire all three checks in live application startup.

- Before the watcher starts and at each polling tick, failure of the callback terminates its Run loop and reports an error to application supervision.
- Immediately before a terminal receipt transition (success or revert), the watcher checks ownership again and refuses the write if ownership is lost. The next polling tick will fail-stop if the condition persists.
- The callback checks cancellation, the signer lock, the database lock, and the pinned SQLite inode.
- Dry-run and standalone watcher users without a callback preserve existing behavior.

## Limitations

No cross-host fencing is provided. A time-of-check/time-of-use window remains between the guard and the terminal write. These tests were added but not executed in the current environment, which has Go 1.23.2 while go.mod requires >=1.24.0. No automatic rebroadcast or nonce reuse is introduced.
