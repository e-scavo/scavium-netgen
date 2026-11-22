# Implementation 26 — iterations 1692–1694: terminal hash integrity

## Baseline and scope

Full installed baseline remains iteration 1619. This cumulative patch includes iterations 1620–1694; do not apply yet. Offline-only SQLite production fix, no blockchain calls.

## 1692 — reproduced production bug

The pending-transaction watcher validates canonical persisted hashes globally, but terminal confirmation APIs could bypass that inventory and finalize a sent request with a persisted hash containing uppercase `0X`, an all-zero hash, or non-hex characters. `TestTerminal1692RejectsMalformedPersistedHash` failed on all three examples before the fix.

`validateTerminalEvidence637` now validates the persisted transaction hash within the same terminal write transaction. It rejects missing/non-text, non-66-character, non-`0x`, non-hex, and zero hashes. Because the validator runs before commit, a rejection rolls back the request and transaction updates. The existing signed journal validation remains in force.

## 1693 — four-route atomicity

`TestTerminal1693AllRoutesRejectCorruptHashAtomically` checks receipt-bound confirmation, receipt-bound failure, legacy confirmation, and legacy failure. All reject corrupt hash evidence and preserve request and transaction in `sent`.

## 1694 — offline verification

PASS: `go test -race -count=2 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestTerminal169[023]|TestWatcher624|TestTerminal1689'`.

PASS: normal `go test -count=1 -timeout=120s` for `internal/config`, `internal/chain`, and `internal/frontend`.

Not certified in this iteration: full SQLite suite, global normal/race suite, offline acceptance 1576, real EVM/testnet. Historic estimate 82% implemented / 18% pending, 42/46 offline witnesses (not independently re-audited).

## Next priorities

Recovery/fencing across processes, SQLite/in-memory transactional parity, reorg/finality and on-chain authority, four remaining individual contract witnesses, global acceptance and complete suites.
