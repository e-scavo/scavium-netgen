# SCAVIUM Faucet — Implementación 26, iteraciones 2574–2575

## Alcance de producción

En `signed_attempts_iter77.go`, `PrepareSignedTransaction` rechaza una transacción firmada cuyo límite de gas no cubra el mínimo intrínseco conocido antes de abrir la transacción de journal. Iter2574 exige 21.000 gas de base para transacciones ordinarias. Iter2575 resta el costo mínimo de calldata (4 por byte cero y 16 por byte no cero) y de listas de acceso EIP-2930 (2.400 por dirección y 1.900 por clave). La resta progresiva evita desbordamientos aritméticos. El rechazo no escribe el journal ni autoriza RPC.

La validación es una cota inferior, no un simulador de ejecución EVM ni una garantía de gas suficiente para ejecutar ERC-20. La gasificación efectiva puede exigir más por código, forks y estado. No reemplaza la vinculación semántica del payload firmado con la reserva original.

## Pruebas ejecutadas

- `go test ./cmd/scavium-faucet/internal/store/sqlite -run 'Test(PrepareSigned|Signed|Ack|Journal)' -count=2 -timeout 180s`: PASS.
- `go test -race ./cmd/scavium-faucet/internal/store/sqlite -run 'TestPrepareSigned257[45]|TestPrepareSigned870' -count=2 -timeout 120s`: PASS.
- `go vet ./cmd/scavium-faucet/internal/store/sqlite`: PASS.
- Entorno: Go 1.23.2, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local, GOMODCACHE offline.
- No se ejecutó la suite SQLite integral ni pruebas reales de blockchain, Wallet o fondos.

## Pendientes

Validación de destino, importe y calldata ERC-20 contra reserva; adaptar fixtures sin debilitar reglas; cerrar RPC→journal→ACK multiproceso y límites internos de Commit; finality/reorg; PX1.1/PX1.2/PX1.3/PX6.1; 46 contratos E2E aún sin certificación formal. Estimación histórica: 82% implementado, 18% pendiente, sin aumento por este hito aislado.
