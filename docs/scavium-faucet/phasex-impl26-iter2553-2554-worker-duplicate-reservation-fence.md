# SCAVIUM Faucet Impl26 — iteraciones 2553–2554

## Producción

En `internal/worker/worker.go`, `seenClaimIDs2553` rechaza una segunda reserva del mismo ID durante un poll antes de invocar al sender. El hash único por lote no impedía que un adaptador de cola devolviera el mismo ID con hashes distintos. Ante repetición se detiene el lote sin `Fail`, `Ack` ni nueva emisión, preservando el estado para reconciliación.

## Pruebas reales

- `go test ./cmd/scavium-faucet/internal/worker -count=1 -timeout 120s`: PASS.
- `go test -race ./cmd/scavium-faucet/internal/worker -count=1 -timeout 120s`: PASS.
- `go vet ./cmd/scavium-faucet/internal/worker`: PASS.
- Dos casos: reserva repetida después de ACK y reserva repetida después de Fail pre-broadcast.
- Go 1.23.2, GOPROXY=off, GOSUMDB=off, caché offline.

## Límites

No demuestra cierre RPC → journal → ACK multiproceso, SQLite integral ni certificación E2E. La prevención de doble envío es local al lote; la unicidad durable interprocesos sigue a cargo del almacenamiento.

## Próximo paso

Verificar unicidad de identidad y ACK bajo dos procesos y fallos internos de commit, sin ejecutar la suite integral ni pruebas reales de fondos hasta autorización.
