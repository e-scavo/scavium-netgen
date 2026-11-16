# Implementation 26 — cumulative increments 442–444 (unapplied)

Baseline: user-supplied full iter421. This partial cumulative delivery includes all changes from 422 through 444.

## 442 — replay protection for recoverable lifecycle states

The read-only SQLite recovery inventory previously rejected signed history attached to `queued` claims but not to `received`, `validated` or `paused` claims. Those states may enter the payout queue through normal recovery, validation or operator action. The inspector now fails closed for **any** signed history on these four states, including entries with `resolved_at` set. It does not mutate journal entries, retry, broadcast or release reservations. Updated the earlier queued-replay regression assertion to match the generalized error.

## 443 — physical restart regression

Added a regression that persists resolved signed history on a `validated` claim, closes the SQLite handle, reopens the same file and requires the worker preflight to reject the replay risk without broadcasting or changing status.

## 444 — independent handle regression

Added a regression that opens two independent SQLite handles on the same file containing resolved signed history on a `received` claim. Both preflight invocations must fail closed without modifying status or broadcasting.

## Validation and limits

`gofmt` and ZIP integrity/relative-path diff are checked. **Go tests, race tests and build are not certified**: the environment has Go 1.23.2, while go.mod requires 1.24.0; dependencies may also be unavailable. No real process restart, chain reorg, EVM integration or RPC failure injection has been certified. These tests must be executed and failures fixed before applying. The preflight remains opt-in, and existing reservation exclusivity remains the authoritative safety barrier.

## Next priorities

Execute all Go/race/build checks with Go >=1.24; integrate and validate the preflight at production startup; cover real multi-process and service restart; audit nonce/reorg/RPC ambiguity; finish X.5 P0, then X.7/X.4/X.6/X.3/X.1–X.2. Historical estimates remain PhaseX 70%, X.5 88% (not a measured completion percentage).
