# SCAVIUM Faucet — corte 2722 (implementación 26)

Base aplicada por usuario: 2611. Delta acumulativo 2611→2722; no aplicar aún.

## Iteraciones internas verificadas
- 2720: prueba multiproceso de SIGKILL en checkpoint precommit de ResolveConfirmedSignedAttemptFenced; SQLite conserva sending, journal pendiente y cero confirmaciones.
- 2721: SIGKILL en checkpoint postcommit; reapertura muestra confirmed, journal resuelto y exactamente una confirmación durable.
- 2722: recuperación tras precommit; verifica que un lease vigente no se puede robar, simula vencimiento del lease, adquiere nueva generación y realiza una única confirmación durable. Segunda resolución rechazada.

## Evidencia ejecutada
Go 1.23.2, GOMODCACHE=/mnt/data/cache2612, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local.
`go test ./cmd/scavium-faucet/internal/store/sqlite -run 'TestBroadcast(2712SIGKILLRetains|2718SIGKILL|2720SIGKILL)' -count=5 -timeout 120s`: PASS.
`go vet ./cmd/scavium-faucet/internal/store/sqlite`: PASS.
No se ejecutaron suites generales ni blockchain real. Iteraciones 2720-2722 son pruebas de integración; no hay cambio de producción.

## Límites y siguientes tareas
La prueba usa una evidencia blockchain simulada y una manipulación explícita de vencimiento de lease exclusivamente en test. Falta certificar flujo externo ACK, idempotencia y RPC real; versiones históricas v0, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1, 46 contratos E2E (0 certificados). Porcentaje histórico 82% implementado / 18% pendiente, no recalibrado. Mantener auditoría append-only y entrega diferencial desde 2611.
