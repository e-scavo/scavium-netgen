# Iteracion 2578 — Integridad del envelope firmado

## Cambio de produccion
En `chain/sender.go`, antes de journal y RPC, se compara el GasTipCap y GasFeeCap y la lista de acceso de la transaccion firmada con la solicitud original. La comparacion anterior de GasPrice no detectaba un cambio aislado de GasTipCap en EIP-1559 ni alteraciones de listas EIP-2930.

## Evidencia local
- `go test ./cmd/scavium-faucet/internal/chain -run TestSameSignedEnvelope2578 -count=2 -timeout 90s`: PASS.
- `go test ./cmd/scavium-faucet/internal/chain -count=1 -timeout 120s`: PASS.
- `go test -race ./cmd/scavium-faucet/internal/chain -run 'TestSameSignedEnvelope2578|TestSender' -count=1 -timeout 120s`: PASS.
- `go vet ./cmd/scavium-faucet/internal/chain`: PASS.
- Entorno: Go 1.23.2, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local, GOMODCACHE=/mnt/data/impl26-offline-cache.

## Limites
No se ejecuto SQLite integral ni blockchain real. Sigue pendiente binding semantico firmado/reserva, multiproceso RPC-journal-ACK, puntos internos Commit, finality/reorg, PX1.1/1.2/1.3/6.1 y 46 E2E. Estimacion historica 82%/18%; 0/46 certificados. No aplicar aun.
