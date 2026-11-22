# Impl26 iterations 1716-1719 — SQLite and global sent watcher evidence

## Baseline

Installed baseline remains iteration 1619. This handoff accompanies a cumulative overlay starting at 1620; do not apply without an explicit deployment decision.

## Iter1716 — complete SQLite verification

On the cumulative 1620-1715 tree, `go test -count=1 -timeout=115s ./cmd/scavium-faucet/internal/store/sqlite` completed successfully in 53.176s with offline modules. This confirms historical fixes 1714-1715 against the entire SQLite package at that point.

## Iter1717 — global immutable amount validation

A new test `TestWatcher1717RejectsGlobalCorruptSentAmounts` reproduced six failures before the fix: a corrupt sent claim outside LIMIT did not prevent the watcher from returning a healthy page. `ListPendingTransactions` now checks the canonical positive decimal amount of every sent claim inside its existing read transaction before returning a page.

## Iter1718 — identity and retry integrity

`TestWatcher1718RejectsCorruptSentIdentityAndRetries` reproduced a negative retry counter accepted by the watcher. The same snapshot check now rejects empty/noncanonical IDs and negative retries, in addition to malformed amounts. Malformed IDs were already caught by other inventory consistency checks in some fixtures.

## Iter1719 — verification and limits

Focused watcher regression suite including iterations 1705-1706 and 1717-1718 passed twice with `-race`. A subsequent full SQLite run after 1717-1718 did not return a conclusive result within the tool execution budget. Do not claim full-package or global race acceptance for the final overlay. No EVM/testnet/deployment tests performed.

## Next

Obtain a full SQLite and global Go normal/race result for the final cumulative tree; run acceptance 1576; address outstanding PX1.1/PX1.2/PX1.3/PX6.1 witnesses and multiprocess fencing, SQLite/memory parity, finality/reorg and on-chain authority.
