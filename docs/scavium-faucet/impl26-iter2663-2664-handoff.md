# SCAVIUM Faucet — Implementación 26 — corte 2664

Base: ZIP acumulativo 2405–2662. Nuevo corte acumulativo 2405–2664.

## Hitos implementados

- 2663: dos procesos reales compiten por preparar transacciones firmadas para reclamos diferentes en una misma base SQLite; solo uno puede persistir el journal. ACK del ganador por hash persistido.
- 2664: tercer proceso reabre tras ACK y verifica ganador `sent`, perdedor `sending`, una transacción, ningún journal abierto.

Archivo nuevo: `cmd/scavium-faucet/internal/store/sqlite/journal_competing_process_iter2663_test.go`.

## Pruebas reales ejecutadas

Go 1.23.2, GOMODCACHE=/mnt/data/cache2612, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local.
- `go test ./cmd/scavium-faucet/internal/store/sqlite -run 'TestJournal(2659|2660|2661|2662|2663|2664)' -count=3 -timeout 120s`: PASS.
- `go test -race ./cmd/scavium-faucet/internal/store/sqlite -run 'TestJournal(2663|2664)' -count=2 -timeout 120s`: PASS.
- `go vet ./cmd/scavium-faucet/internal/store/sqlite`: PASS.

## Pendientes prioritarios

1. Integración emisor RPC → journal SQLite → ACK con recuperación tras SIGKILL y sin difusión duplicada.
2. Garantía durable de fencing entre la autorización y la difusión RPC real.
3. Política integral de reservas históricas versión 0; finality/reorg; PX1.1, PX1.2, PX1.3, PX6.1.
4. Certificación formal E2E 0/46.

Sin cambio de producción en 2663–2664; estimación histórica 82%/18%, no recalibrada. No aplicar el ZIP todavía; continuar iteraciones internas y pruebas focalizadas. Pruebas integrales reservadas para el usuario.
