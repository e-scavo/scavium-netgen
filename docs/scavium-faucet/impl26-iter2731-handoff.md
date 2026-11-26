# SCAVIUM Faucet Impl26 — corte 2731


## Corte 2731 — iteraciones 2730 y 2731 (acumulativo sobre 2611)

- Hito 2730: `EndSignedBroadcast` ahora revalida dentro de la misma transacción que elimina `broadcast_inflight` que el reclamo permanezca en `sending` y que exista exactamente un intento firmado sin resolver para el hash. Ante contradicción conserva el marcador y el lock, requiriendo investigación/recuperación.
- Hito 2731: regresión adicional de `resolved_at` no nulo, independiente de la mutación de `requests.status`; se rechaza la liberación hasta restaurar journal coherente.
- Evidencia: `go test ./cmd/scavium-faucet/internal/store/sqlite -run 'TestBroadcast(2730|2728|2720|2712|2718|2723)' -count=4 -timeout 120s` PASS; `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS; Go 1.23.2, módulos offline.
- Pendientes: ACK externo de extremo a extremo, reservas históricas v0, finality/reorg, PX1.1/1.2/1.3/6.1, E2E real 0/46. Estimación conservada: 82% / 18%. NO APLICAR todavía; base aplicada 2611.
- Esta iteración NO certifica RPC blockchain real ni ACK externo.
