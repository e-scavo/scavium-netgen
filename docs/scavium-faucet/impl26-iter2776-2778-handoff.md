# Corte 2778 — SCAVIUM Faucet Implementación 26

**Base aplicada por el usuario:** 2611. **Incremental acumulativo NO aplicado:** 2778. No pedir aplicación todavía.

## Hitos implementados 2776–2778
- **2776 (producción):** el arranque del worker exige evidencia local de journal firmado, pendiente, asociado a un reclamo `sending` y criptográficamente verificado ANTES de llamar al RPC de blockchain. Una barrera sintácticamente válida pero huérfana se conserva y bloquea el arranque.
- **2777 (producción):** la inspección de recuperación expone `JournalChainID` únicamente si el journal firmado supera la verificación criptográfica. El arranque exige coincidencia entre ese chain ID y la configuración antes de consultar RPC. Prueba con transacción Ethereum firmada y barrera persistente.
- **2778 (regresión):** bytes firmados corruptos bloquean el arranque antes de RPC; la barrera se conserva. Ajustada la expectativa de una prueba histórica de barrera huérfana para el nuevo contrato.

## Pruebas efectivamente ejecutadas
Go 1.23.2, GOMODCACHE=/mnt/data/impl2734cache, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local.
`go test ./cmd/scavium-faucet/internal/app ./cmd/scavium-faucet/internal/store/sqlite -run 'Test(Startup277[0-8]|Broadcast(2701|2702|2770|2767|2768))' -count=3 -timeout 180s`: PASS ambos paquetes.
`go vet ./cmd/scavium-faucet/internal/app ./cmd/scavium-faucet/internal/store/sqlite`: PASS.
No se ejecutaron suites generales ni certificación con blockchain real.

## Pendientes
- Reinicio integral del servicio worker con RPC blockchain real, caída durante transmisión y pérdida de respuesta, idempotencia y ausencia de rebroadcast.
- ACK externo integral; finality/reorg; reservas históricas v0; PX1.1, PX1.2, PX1.3, PX6.1; 46 E2E sin certificar.
- Avance histórico orientativo 82% implementado / 18% pendiente. Certificación E2E 0/46. No declarar cierre general.

---

