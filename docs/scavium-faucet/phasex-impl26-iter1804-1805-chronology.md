# Impl26 PhaseX - Iteraciones 1804-1805 (trabajo incremental, NO APLICAR)

Base: ZIP completo 1801 y diferencial acumulativo 1802-1803. No se han realizado pruebas EVM reales.

## 1804 - Ventana administrativa de cola

`ListAdminQueueClaims` aplicaba `LIMIT` tras `julianday(updated_at)`, con redondeo submilisegundo. La seleccion de los N ultimos registros podia quedar determinada por el ID en lugar de la cronologia real. Se sustituye por segundo Unix + fraccion RFC3339 + desempate estable por ID. Se incorpora `TestAdminQueue1804NanosecondRecentWindow` con offset horario y tres instantes separados por nanosegundos.

## 1805 - Paginacion de campanas

`ListCampaigns` y `ListCampaignsByOwner` compartian el mismo redondeo en `created_at`. Se aplica orden cronologico de segundos + fraccion + ID. Se incorpora `TestCampaign1805NanosecondPagination` para el listado general; el listado por propietario requiere regresion adicional.

## Revision transversal 1802-1805

Las expresiones de fraccion ahora contemplan explicitamente timestamps RFC3339 sin punto decimal, evitando interpretar como fraccion un anio al evaluar `substr(...,0)`.

## Evidencia

- Inspeccion de codigo y migraciones: REALIZADA.
- `gofmt` en pruebas nuevas: REALIZADO.
- Go test focalizado 1802-1805: INTERRUMPIDO por limite temporal de ejecucion; no se recibio resultado PASS/FAIL.
- SQLite completa, race, aceptacion integral: PENDIENTES.
- Certificacion RPC real/Wallet/finality: DIFERIDA hasta completar implementaciones, por acuerdo con el usuario.
- Progreso funcional historico: 82% implementado, 18% pendiente, sin cambio justificado.

Este diferencial NO debe aplicarse hasta validar las pruebas y acumular cierres funcionales sustantivos de fencing, recovery, reorg y autoridad X.7.
