# Implementación 26 — iteraciones 2555–2556: limpieza segura de reservas repetidas

Base aplicada: 2404. Corte previo: 2554. Incremental acumulativo: 2556 (NO aplicar aún).

## Defecto de producción y corrección
Un adaptador de cola puede devolver un claim.ID ya enviado y ACKed en el mismo poll, esta vez en una respuesta parcial con error, una respuesta malformada con más de una reserva o una reserva que cancela el contexto. Las rutas de limpieza anteriores llamaban ReleaseUnsentClaim sobre el ID ya procesado, pudiendo deshacer o competir con el ACK. Se añadió barrera seenClaimIDs2553 en las tres rutas; no se libera el ID previamente procesado y se conserva error explícito de reconciliación. Se siguen liberando los IDs nuevos no enviados cuando es seguro.

## Evidencia real
- go test ./cmd/scavium-faucet/internal/worker -count=1 -timeout 90s: PASS.
- go test -race ./cmd/scavium-faucet/internal/worker -count=2 -timeout 120s: PASS.
- go vet ./cmd/scavium-faucet/internal/worker: PASS.
- TestWorker2555NeverReleasesPriorACKDuringReplayCleanup: tres subcasos error/malformed/cancel PASS.
- Go 1.23.2; GOMODCACHE=/mnt/data/impl26-offline-cache, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local.

## Límites y próximos pasos
Esta barrera es por lote y no sustituye la unicidad durable SQLite/journal multiproceso. Quedan RPC→journal→ACK entre procesos, fallos internos de SQLite Commit, finalidad/reorg, PX1.1/1.2/1.3/6.1 y certificación formal 46 contratos. 0/46 E2E; 82%/18% estimación histórica sin incremento. Suite SQLite integral diferida para servidor del usuario. Prohibidas pruebas reales blockchain/Wallet/fondos sin autorización.
