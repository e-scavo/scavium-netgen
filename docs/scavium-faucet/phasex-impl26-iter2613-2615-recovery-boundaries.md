# SCAVIUM Faucet PhaseX impl26 — iteraciones 2613–2615

Base: ZIP acumulativo 2405–2612, sobre base aplicada 2404.

## 2613 — cancelación postcommit y traspaso de fence
Nueva regresión `reconciliation_postcommit_handover_iter2613_test.go`: tras cancelar el contexto en el checkpoint postcommit, se reabre SQLite, se libera el fence, se adquiere una generación nueva y se rechazan replays tanto del propietario viejo como del sucesor. Se verifican estado terminal `confirmed`, reserva versión 1, una prueba y cero journals pendientes. El fixture inicial esperaba `sent` y falló; se corrigió a `confirmed` según la transición real.

## 2614 — cancelación precommit y recuperación del sucesor
Nueva regresión `reconciliation_precommit_successor_iter2614_test.go`: cancelación antes de commit revierte prueba y deja journal pendiente. Se cierra y reabre SQLite, el nuevo dueño obtiene generación superior, el dueño viejo es rechazado y el sucesor confirma una sola vez sin retransmisión. Un replay posterior se rechaza.

## 2615 — regresiones y consolidación
Go 1.23.2 offline (`GOMODCACHE=/mnt/data/cache2612 GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`):
- `go test ./cmd/scavium-faucet/internal/store/sqlite -run 'TestVersionedReconciliation261[01234]' -count=5 -timeout 120s`: PASS.
- `go test -race ./cmd/scavium-faucet/internal/store/sqlite -run 'TestVersionedReconciliation261[234]' -count=2 -timeout 120s`: PASS.
- `go vet ./cmd/scavium-faucet/internal/store/sqlite`: PASS.

No hubo cambios de producción: se ampliaron pruebas de recuperación de la ruta existente. No se corrió suite SQLite integral, blockchain real, Wallet ni fondos. Estas pruebas no certifican todo RPC→journal→ACK multiproceso. Estado histórico conservador 82% implementado / 18% pendiente; 0/46 contratos E2E formalmente certificados.

Pendientes prioritarios: cierre funcional RPC→journal→ACK entre procesos y escenarios RPC ambiguos, política explícita de reservas versión 0, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1 y certificación integral autorizada. No aplicar todavía.
