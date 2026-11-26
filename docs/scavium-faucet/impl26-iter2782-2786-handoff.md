# SCAVIUM Faucet Implementación 26 — 2782–2786


## Corte 2786 — iteraciones 2782–2786 (2026-11-26)
Base aplicada: 2611. Incremental acumulativo no aplicado: 2786. No pedir aplicación todavía.
- 2782 (producción): nuevo preflight por lote `liveWorkerRecoveryPreflight2782` conectado en app.go; rechaza barrera RPC persistente, incluso después del callback, y verifica el inventario completo antes de permitir reservas nuevas.
- 2783: regresión de barrera introducida durante reconciliación; el lote no puede avanzar.
- 2784: regresión de callback fallido y ausencia de consultas RPC cuando el inventario está vacío.
- 2785: journal firmado pendiente para red correcta y RPC ChainID incorrecto: bloquea lote, preserva journal, no ejecuta reconciliador.
- 2786: journal firmado para otra red: rechazo local anterior a cualquier RPC.
- Comandos ejecutados: `go test ./cmd/scavium-faucet/internal/app -run 'TestWorker278|TestStartup27|TestLiveRecoveryBinding' -count=3 -timeout 180s` PASS; `go vet ./cmd/scavium-faucet/internal/app ./cmd/scavium-faucet/internal/store/sqlite` PASS, Go 1.23.2, GOPROXY=off, GOMODCACHE=/mnt/data/impl2734cache.
- Alcance: protecciones de preflight del worker en producción, no certificación E2E; no se ejecutaron suites generales ni blockchain real.
- Pendientes: SIGKILL y pérdida de respuesta RPC en servicio real, idempotencia integral y ACK externo, reservas históricas v0, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1, 46 E2E. Porcentaje histórico 82%/18%; E2E 0/46.
