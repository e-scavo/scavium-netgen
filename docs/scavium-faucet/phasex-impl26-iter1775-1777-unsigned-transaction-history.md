# Impl26 — iterations 1775–1777: unsigned cleanup transaction-history barrier

## Root cause

`ReleaseUnsentClaim` and `Fail` checked `signed_transaction_attempts` before
moving a `sending` reservation back to `queued` or into `failed`. A durable
`transactions` record without a corresponding signed attempt was not checked.
Such historical/partially migrated data is already treated as payout evidence
by `RecoverReceivedClaims`, `Enqueue`, and `DequeueBatch`; unsigned cleanup must
not erase the sending reservation in that situation.

## Implementation

Both conditional UPDATE statements now require the absence of any
`transactions` row for the claim, in addition to the existing signed-attempt
barrier. This condition is evaluated inside the same SQLite transaction as
fencing, evidence validation, and mutation. The failure leaves the reservation
and retry counter unchanged.

## Regression witnesses

- `TestUnsignedCleanup1775RejectsTransactionHistory`: release, retry and
  terminal failure paths with transaction-only evidence.
- `TestUnsignedCleanup1776CrossConnectionHistory`: independent SQLite
  connections to the same file, with the evidence inserted by one connection
  and cleanup attempted by another.
- Selected historical release, failure, recovery and dequeue regressions run
  twice under the race detector.

## Remaining work

Full SQLite suite, global normal/race suite and offline acceptance require
conclusive independent certification. PhaseX multiprocess fencing, in-memory
parity, finality/reorg, on-chain authority and missing contract witnesses are
not closed by these changes.
