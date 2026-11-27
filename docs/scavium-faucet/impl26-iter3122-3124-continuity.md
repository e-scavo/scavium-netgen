# Impl26 — continuidad iteraciones 3122–3124

## Impl26 iteraciones 3122-3124 — revision durable de reservas
- 3122: `signedReservationIDs2638` detecta snapshots duplicados del mismo ID con `UpdatedAt` distinto y preserva esa identidad para reconciliacion, evitando liberar una revision potencialmente obsoleta. Se amplian pruebas adversariales con ambos ordenes y con/sin error del adaptador.
- 3123: `go test -count=1 ./cmd/scavium-faucet/internal/worker` PASS; `go test -race -count=3 ./cmd/scavium-faucet/internal/worker` PASS; `go vet ./cmd/scavium-faucet/internal/worker` PASS (Go offline 1.23.2).
- 3124: documentacion y empaquetado acumulativo. Base aplicada 3020, incremental 3021-3124 no aplicado. SQLite integral normal/race acordada para el entorno del usuario al autorizar aplicacion.
- Pendiente: PX6.1 integral, PX1.3 snapshots autenticos, PX1.1/PX1.2 semantica, EVM finality/reorg real, 46 E2E. Global historico 82%/18%; X.5 sin medicion validada. No afirmar cierre integral.

Proxima iteracion: 3125. Priorizar contratos funcionales y PX6.1; no aplicar aun.
