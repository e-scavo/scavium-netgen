# Impl26 — iterations 1734–1736: Ack EVM metadata integrity

Baseline: installed 1619; cumulative differential ZIP 1620–1736. Do not apply yet.

## Production changes

- Iter1734: reject nonnegative transaction values exceeding 256 bits; reject token decimals outside 0..255. Ethereum amounts are uint256 and ERC-20 decimals use uint8. Preserve nil/zero legacy transaction metadata.
- Iter1735: reject explicit transaction statuses other than `sent` at Ack; preserve empty legacy status for signed-attempt replay.
- Iter1736: broaden the atomicity regression matrix for invalid metadata (oversized amount, invalid decimals, failed/confirmed status). Invalid metadata must not transition the request or insert a transaction row.

## Evidence

- Focused Ack and watcher regressions PASS with `go test -race -count=2`.
- Config, chain and frontend package tests PASS.
- Full SQLite package attempted but timed out in this execution environment; no full-suite PASS is claimed for this cumulative version.
- Global normal/race and offline acceptance 1576 remain unverified.

## Outstanding

Multiprocess recovery/fencing, SQLite/in-memory parity, finality/reorg, on-chain authority, four individual PhaseX witnesses, and comprehensive acceptance remain open. Functional estimate remains 82% implemented / 18% pending, not certified.
