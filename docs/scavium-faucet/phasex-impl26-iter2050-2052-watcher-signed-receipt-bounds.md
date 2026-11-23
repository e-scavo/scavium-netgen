# Impl26 — Iter2050–2052: watcher signed receipt bounds

## Scope

- **2050**: Reject receipt `BlockNumber` or `GasUsed` greater than `math.MaxInt64` at the watcher RPC boundary, for success and revert receipts, before the confirmation-depth shortcut. This prevents unrepresentable EVM `uint64` metadata from reaching the SQLite terminal writer.
- **2051**: Independently reject overflow in the second RPC receipt observation before persistence; the first valid observation is not sufficient.
- **2052**: Verify `math.MaxInt64` is accepted and `math.MaxInt64+1` is rejected.

## Executed checks

- `go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/chain` — PASS.
- `go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/chain -run 'TestWatcher2050|TestWatcher2051|TestWatcher2052'` — PASS.
- `go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/chain -run 'TestWatcher2050|TestWatcher675|TestWatcher684'` — PASS.

Go execution used `GOMODCACHE=/mnt/data/scavium-work/gomod`, `GOPROXY=off`, `GOSUMDB=off`, `GOTOOLCHAIN=local`.

## Open acceptance

No general `./...` or full race suite was executed in this cut. SQLite batch inventory 1210/1210 was certified in Iter2049 on the prior tree; these changes are confined to `internal/chain` and have not been rerun through the full cross-package suite. X.7 authority, finality/reorg, multiprocess fencing, in-memory parity and E2E remain open. Do not apply this WIP package yet.
