# PhaseX impl26 — iterations 2085–2088

## Production changes

Watcher rechecks the live safety guard immediately after each canonical inspection RPC: first canonical header, second receipt, second canonical header. A revoked lease stops the next RPC call rather than waiting until the terminal persistence fence.

## Regression

`watcher_ownership_rpc_iter2087_test.go` covers three revocation points and asserts no subsequent RPC is invoked.

## Verification

- `go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/faucet`: PASS.
- `go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/faucet`: PASS.
- Offline cache with `GOPROXY=off`, `GOSUMDB=off`, `GOTOOLCHAIN=local`.

## Remaining

Full SQLite verification, durable multiprocess acceptance, X.7 on-chain authority, finality/reorg and E2E X.1–X.7. Keep ZIP unapplied until broad closure.
