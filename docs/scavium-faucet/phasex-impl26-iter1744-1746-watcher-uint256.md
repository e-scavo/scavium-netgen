# Impl26 iterations 1744-1746: sent claim uint256 inventory boundary

## Production change

`ListPendingTransactions` now rejects persisted sent-claim amounts whose bit length exceeds 256. This check runs against the full sent inventory in the existing read snapshot before selecting the limited watcher page, so off-page corrupt amounts cannot be hidden.

## Regression coverage

- `TestWatcher1744RejectsOffPageOversizedClaimAmount`: a second sent claim stores 2^256 and the watcher requests a single result; the entire inventory must fail closed.
- `TestWatcher1745AcceptsMaximumUint256`: 2^256-1 remains valid and is returned.
- Selected watcher chronology, transaction metadata, and storage-type regressions passed twice with the race detector.
- Config, chain and frontend package tests passed.

## Acceptance limits

The full SQLite package test was attempted but did not finish within the tool's execution time. No full SQLite, global normal/race or offline 1576 certification is asserted for this increment. Installed baseline remains iteration 1619; this is an unapplied cumulative delta.
