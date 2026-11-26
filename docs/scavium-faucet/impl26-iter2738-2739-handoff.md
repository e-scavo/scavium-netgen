# SCAVIUM Faucet Implementación 26 — Handoff iteraciones 2738–2739

Base aplicada por usuario: 2611. Corte incremental acumulativo: 2739. No aplicar todavía.

## Cambios de producción
- 2738: `InspectBroadcastChainEvidence2703` conserva el hash y la altura de inclusión canónica de la primera inspección. `ReleaseVerifiedBroadcastBarrier2705` exige que la segunda inspección de recibo coincida en ambos campos antes de borrar `broadcast_inflight`. Una transacción que se mueva entre bloques por reorg no autoriza liberar la barrera en esa ventana.
- 2739: prueba `TestBroadcast2738ChangedCanonicalInclusionRetainsBarrier` con lector de cadena que responde encabezados canónicos para ambas inclusiones diferentes. Se verifica rechazo con marcador intacto y liberación posterior cuando la evidencia se estabiliza.

## Validaciones reales
- Go 1.23.2; GOMODCACHE=/mnt/data/impl2734cache; GOPROXY=off; GOSUMDB=off; GOTOOLCHAIN=local.
- `go test ./cmd/scavium-faucet/internal/store/sqlite -run 'TestBroadcast(2738|2736|2737|2712|2718|2720|2732)' -count=4 -timeout 120s` PASS.
- `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS.
- No se ejecutaron suites generales ni blockchain real.

## Próxima tarea y pendientes
1. Certificar ACK externo e idempotencia integral con reinicio y pérdida de respuesta, sin retransmisión.
2. Recuperación y no-rebroadcast con RPC blockchain real; finality/reorg integral.
3. Reservas históricas v0; PX1.1, PX1.2, PX1.3 y PX6.1.
4. Certificación E2E: 0/46.

Porcentaje histórico orientativo: 82% implementado, 18% pendiente. No se incrementa sin certificación funcional amplia. Mantener auditoría histórica append-only y ZIP diferencial acumulativo sobre 2611.
