# PhaseX implementation 26 — Iter2053–2054

## Iter2053 — Receipt cumulative gas consistency

The watcher now rejects receipts with a nonzero `CumulativeGasUsed` smaller than `GasUsed`. This is a fail-closed check performed before confirmation-depth shortcuts for both successful and reverted receipts. A zero cumulative value remains compatible with legacy providers/fixtures that omit the field; it does not certify cumulative gas consistency.

Regression `TestWatcher2053RejectsContradictoryCumulativeGas` covers both statuses and both prefinal/final confirmation depths.

## Iter2054 — Independent second RPC read

`TestWatcher2054RejectsRecheckCumulativeGasContradiction` covers a valid first receipt followed by an internally inconsistent second RPC receipt for both statuses. No terminal store transition may occur.

## Validation

- `go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/chain`: PASS.
- `go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/chain -run 'TestWatcher205[0-4]'`: PASS.
- Full SQLite suite, full project suite and E2E were **not rerun** in this cut.

## Outstanding

Finality/reorg end-to-end acceptance, X.7 authority acceptance, multiprocess fencing, SQLite/in-memory parity, X.1–X.7 integration, 46 formal E2E cases. Do not apply the cumulative patch yet.
