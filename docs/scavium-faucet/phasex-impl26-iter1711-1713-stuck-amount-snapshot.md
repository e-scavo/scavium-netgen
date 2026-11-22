# Impl26 / 1711-1713: unsigned sending inventory, canonical amounts and snapshot

Base installed: 1619. Cumulative incremental: 1620-1713; do not apply until broader acceptance.

## 1711: fail-closed persisted amount inspection

`ListStuckSending` previously used `scanClaim`, which parses the persisted decimal
amount into `big.Int`. This erases noncanonical spellings (`001`, `+1`, spaces).
The recovery inventory now checks every unsigned `sending` amount as raw decimal
text, rejecting nonpositive and noncanonical values before returning any page.
The inspection and returned page use a single SQLite read transaction.

## 1712: historical compatibility and positive regression

Historical 1056 tests require the established `invalid unsigned sending reservation`
error category; the new check preserves it. A new positive regression verifies
that a canonical amount much larger than 64-bit remains recoverable.

## 1713: verification and limitations

The new tests and selected historical stuck-sending regressions passed twice
with the Go race detector. Config, chain and frontend package tests passed.
Full SQLite and global normal/race acceptance remain unverified; this is not
an end-to-end or chain acceptance claim. No external chain was contacted.

## 1714-1715: integration findings and repairs

A completed full SQLite package run reported two historical failures:
`TestFailTransactionCannotCloseUnsentReservationIter106` and
`TestStuckPrecision1050ExcludesFutureSubmillisecond`.

1714 restores the sent-only `ErrNotFound` contract in `FailTransaction`
after checking unresolved signed attempts and before sent chronology.
1715 updates the historical future-timestamp fixture to assert the current
fail-closed recovery contract, then repairs it to test deterministic selection.
Both selected regressions passed twice under `-race`. A second full package
run did not yield a verified PASS in the available execution window.
