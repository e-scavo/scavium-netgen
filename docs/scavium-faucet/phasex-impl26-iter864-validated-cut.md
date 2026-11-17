# PhaseX / implementación 26 / incremental 864 — corte de validación

## Evidencia aportada por el usuario (863 aplicado)

El usuario ejecutó `bash scripts/verify-impl26-iter863.sh` en su entorno Go 1.24+: regresión DSN/aislamiento 20 repeticiones PASS (26.771s); `go vet` PASS; suite `go test -count=1 ./... -timeout 300s` PASS (SQLite 162.855s); suite `go test -race -count=1 ./...` PASS (SQLite 310.724s). Estas son pruebas ejecutadas por el usuario, no por el entorno de empaquetado. El 863 es la nueva base completa confirmada.

## Cambios del 864

No se altera código productivo de pagos ni estado SQLite. Se añade una regresión de aislamiento real `TestSQLiteURI864SubtestIsolation` que crea subtests con nombres automáticos `#00` y rutas con `#`, `%` y espacios; abre bases SQLite distintas y verifica que las filas insertadas en cada base no aparezcan en otras. `scripts/verify-impl26-iter864.sh` ejecuta 30 repeticiones de regresiones relevantes, vet, suite completa y race. Este incremental es PARCIAL sobre 863 y no incluye archivos idénticos al ZIP completo del usuario.

## Límites

El entorno de empaquetado dispone de Go 1.23.2 y no puede descargar Go 1.24 por bloqueo DNS; no se ejecutó el test Go nuevo ni la suite completa aquí. El código nuevo debe validarse en el entorno del usuario antes de afirmar PASS. Las pruebas reales de cadena EVM controlada siguen diferidas. Los porcentajes de progreso históricos no representan aceptación formal.

## Próxima tarea

Después de validar 864, inspeccionar conjuntamente `DequeueOneForPayout`, `DequeueBatch`, `RecoverReceivedClaims`, la persistencia del journal firmado y las transiciones fenced ante crash/restart; documentar una matriz de invariantes de no doble payout, diseñar pruebas adversariales y resolver defectos reales en un único parche parcial 865 sobre 864 aplicado. Continuar cierre de X.2, X.3, X.4, X.6, X.7 sin renumerar implementación 26.
