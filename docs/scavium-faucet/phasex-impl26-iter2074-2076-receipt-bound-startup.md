# PhaseX implementation 26 - iterations 2074-2076

## Problem
Production requires receipt-bound terminal persistence. Previously the watcher only checked the hash-bound store contract after RPC inspection, when a terminal receipt was about to be committed. An incompatible store could appear healthy until finalization.

## Change
A single `requireReceiptStore2074` check is invoked at watcher startup and direct polling entry, before pending inventory and RPC calls. The optional legacy path remains available for test and non-production configurations that do not call `RequireReceiptFence642`.

## Tests
- `TestWatcher2074RequiredReceiptStoreFailsAtStartup`: both `Run` and `watchReceipts` reject the legacy store.
- `TestWatcher2075ReceiptBoundStoreAccepted`: hash-bound store passes preflight.
- `go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/faucet`: PASS.
- `go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/faucet`: PASS.

## Limitations
This is fail-fast capability validation, not a proof of live ownership fencing or chain canonicality. Full SQLite, integration and E2E certification remain pending for the latest tree.
