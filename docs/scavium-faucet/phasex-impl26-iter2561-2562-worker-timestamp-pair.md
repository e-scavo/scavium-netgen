# Implementacion 26 - Iteraciones 2561-2562

## Produccion
- `worker.go`: `validateSenderPayoutEvidence2557` rechaza marcas de tiempo parciales (CreatedAt presente sin UpdatedAt o viceversa) antes de ACK.
- Los adaptadores hash-only siguen admitidos cuando ambas marcas estan ausentes.
- Una evidencia parcial posterior a Send mantiene `sending` para reconciliacion; no Fail/requeue ni nuevo envio en ese lote.

## Pruebas reales locales
- Go 1.23.2, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local, GOMODCACHE=/mnt/data/impl26-offline-cache.
- `go test ./cmd/scavium-faucet/internal/worker -count=2 -timeout 120s`: PASS.
- `go test -race ./cmd/scavium-faucet/internal/worker -count=2 -timeout 120s`: PASS (dos ejecuciones).
- `go vet ./cmd/scavium-faucet/internal/worker`: PASS.
- SQLite integral no ejecutada, conforme al acuerdo. No hay pruebas reales de blockchain ni Wallet.

## Limites
- No se certifica el circuito RPC -> journal -> ACK entre procesos.
- No se modifica la estimacion historica 82% / 18%; 0/46 E2E certificados.
