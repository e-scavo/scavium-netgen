# PhaseX implementation 26 — iterations 2029–2031

## Scope
Observed receipt terminal transitions (`ConfirmObservedTransaction642` and `FailObservedTransaction642`) in SQLite. This block is part of receipt finality/reorg persistence, **not** a certification of on-chain finality or X.7.

## Iter2029 — SQLite signed integer boundary
The receipt-bound confirmation path previously accepted `uint64` block number and gas used without checking whether SQLite signed INTEGER can represent them. It now rejects either field exceeding `math.MaxInt64`, matching the legacy `ConfirmTransaction` path. Regression exercises block overflow, gas overflow, both overflow, unchanged `sent` rows, and successful retry.

## Iter2030 — receipt hash SQLite storage class
`terminalObserved642` previously scanned `transactions.tx_hash` into a Go string, which silently accepted ASCII-equivalent SQLite BLOB values. The receipt fence now reads `typeof(tx_hash)` in the same transaction and requires `text` before comparing against the observed hash. Regressions cover both confirmation and reverted-receipt transitions, rejection without mutation, and recovery after repair.

## Iter2031 — cross-handle persistence
Two independent SQLite handles exercise committed BLOB corruption and the repaired TEXT state, proving the receipt transition revalidates the authoritative persisted type rather than trusting a stale snapshot.

## Verification
- `go test -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run 'Test(ObservedTerminal|Watcher642)'`: PASS.
- `go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run 'Test(ObservedTerminal|Watcher642)'`: PASS.
- Go 1.23.2, offline module cache; no RPC or blockchain required.
- Full SQLite, full Go, general race, finality/reorg E2E, X.7 authority and acceptance suite **not certified** by this block.

## Next
Broaden terminal receipt integrity (signed journal, receipt reorg and multi-process fencing), verify full suites and cross-subsystem X.1–X.7 acceptance. Do not apply cumulative WIP ZIP yet.
