# Implementation 26: iterations 1681-1682

Base: complete iter1619 plus cumulative iter1620-1680. Differential ZIP contains all cumulative changes relative to 1619.

## 1681 - canonical payout amount decoding

A regression demonstrated that `DequeueBatch` accepted SQLite `amount_wei` TEXT `001` and `+1`, silently interpreting both as 1 wei. The `DequeueBatch` transaction now inspects the original SQLite TEXT representation for every queued amount, rejecting noncanonical decimal spellings, zero and negative amounts before any payout reservation can commit. The general `scanClaim` reader remains unchanged to preserve historical nil/zero idempotent replay and unsigned-reservation error semantics. Tests verify that neither the corrupt row nor an otherwise valid row is transitioned on failure.

## 1682 - focused validation

`go test` selected dequeue/recovery regressions PASS, and the selected matrix with `-race -count=2` PASS. The first full SQLite package run exposed regressions caused by an overly broad scanClaim validation; that change was reverted and the guard scoped to DequeueBatch. The focused old/new regression matrix passed, including -race -count=2. A subsequent full SQLite run did not yield a final result before the execution limit; do not claim full-suite PASS. Full global normal/race and acceptance1576 remain outstanding. No real chain operations were run.

Remaining: SQLite/in-memory parity, recovery/fencing, finality/reorg, global acceptance, four individual contract witnesses, EVM integration. Historical functional estimate 82%/18% is not recertified.
