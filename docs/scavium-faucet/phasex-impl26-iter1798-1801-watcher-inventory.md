# Impl26 iterations 1798-1801 — sent watcher inventory

Base: cumulative 1620-1797 over installed 1619. Do not apply until a broader release is requested.

## 1798 — SQLite chronology storage classes

`ListPendingTransactions` validates the original SQLite storage classes of request and transaction creation/update timestamps for the *entire* sent inventory before paging or receipt RPC. `database/sql` can coerce BLOB timestamp data to Go strings, so chronology parsing alone is insufficient. Four off-page regression cases cover the request/transaction timestamp fields.

## 1799 — Request token decimals

Sent request token decimals must have SQLite integer storage and lie within the EVM uint8 range [0,255]. The check is global and complements existing transaction-side decimals validation. Three off-page regressions cover negative, overflow and BLOB values.

## 1800 — Positive compatibility and race matrix

A positive regression ensures a sent request with 255 decimals remains accepted. `go test -race -count=2` on new and selected historical watcher cases passed. An attempt at the full SQLite suite timed out without a conclusive result; do not record it as passing.

## 1801 — Accumulation

Differential ZIP retains all 1620-1797 entries and overwrites `store.go`, adds the regression file and this documentation. Full repository acceptance, race, offline acceptance, and the four outstanding PhaseX witnesses remain pending.
