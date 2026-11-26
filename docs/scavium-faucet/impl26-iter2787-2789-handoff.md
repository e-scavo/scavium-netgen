# Implementacion 26 — iteraciones 2787-2789

## Corte 2789 — iteraciones 2787–2789 (2026-11-26)
Base aplicada: 2611. Incremental acumulativo no aplicado: 2789. No solicitar aplicación todavía.
- 2787 (producción): si un ciclo de worker detecta barrera RPC durable, invoca `liveStartupRecovery475` para recuperación estricta, con evidencia canónica, ChainID y reconciliación protegida; ante fallo se conserva la barrera y se detiene el lote. Si se recupera, no ejecuta dos veces el reconciliador.
- 2787 (regresión): barrera real con journal firmado de red distinta se rechaza localmente, sin RPC, sin callback ni eliminación de evidencia.
- 2788 (regresión): cancelación de contexto impide cualquier recuperación o reconciliación.
- 2789 (regresión): ciclo limpio ejecuta el callback canónico exactamente una vez.
- Pruebas reales: `go test ./cmd/scavium-faucet/internal/app -run 'TestWorker278[2-9]|TestStartup277[6-9]' -count=3 -timeout 180s` PASS; `go test ./cmd/scavium-faucet/internal/app -count=1 -timeout 180s` PASS; regresiones SQLite 2767-2770 PASS; `go vet ./cmd/scavium-faucet/internal/app` PASS. Offline Go 1.23.2.
- Alcance: recuperación estricta durante el ciclo del worker, sin reinicio manual en el caso recuperable. No probado aún el ciclo E2E con blockchain real ni la retransmisión en entorno real; no declarar cerrado el ACK externo.
- Pendientes: integración E2E SIGKILL + RPC real + continuación de worker sin duplicados; idempotencia integral; reservas v0; finality/reorg; PX1.1/PX1.2/PX1.3/PX6.1; certificación 0/46. Estimación histórica 82%/18%.
