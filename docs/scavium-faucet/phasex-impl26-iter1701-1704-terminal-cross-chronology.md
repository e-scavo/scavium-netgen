# Impl26 iterations 1701-1704: terminal reference and cross-record chronology

Operator-installed baseline remains complete 1619. The cumulative differential artifact includes all 1620-1704 changes and is **not** approved for application yet.

## 1701: one terminal reference instant

`validateTerminalEvidence637` formerly called `time.Now()` independently after the terminal mutation, despite `validateTerminalChronology1698` already capturing the operation's reference time. The evidence helper now accepts that same `terminalNow` argument from all three call sites (observed terminal, compatibility confirm, compatibility fail). A direct helper regression asserts that evidence future relative to the supplied reference cannot pass simply because wall-clock time subsequently advanced.

## 1702: cross-record chronology

A sent transaction's creation timestamp must not predate its parent claim's creation. The earlier validations independently checked both records' timestamps, allowing mutually contradictory records. `validateTerminalChronology1698` now rejects `txCreated.Before(created)` within the same transaction. Four route-specific regressions verify rejection and atomic preservation of `sent` statuses for observed confirm/fail and legacy confirm/fail.

## 1703: focused regression and race

`Test(Terminal|Watcher624|Watcher627|Watcher630|Watcher648|Watcher666)` passed with Go race detector (`-count=2`). Config, chain, and frontend normal tests passed. The complete SQLite package was attempted but did not finish before the tool timeout; do **not** infer full package PASS. Global normal/race and offline acceptance 1576 remain unverified.

## 1704: cumulative handoff

The cumulative ZIP contains only modified/new paths relative to 1619. Do not apply until a later, broader milestone gate. Remaining: multi-process recovery/fencing, in-memory/SQLite parity, reorg/finality, on-chain authority, four individual PhaseX witness gaps, full package/global suites, and offline acceptance.
