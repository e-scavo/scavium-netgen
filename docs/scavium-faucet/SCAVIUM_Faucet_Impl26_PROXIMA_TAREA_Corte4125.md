# SCAVIUM Faucet - Implementacion 26 - Corte 4125

Base aplicada: 3974. ZIP acumulativo 3975-4125. NO APLICAR AUN. SQLite integral y race general diferidos para ejecucion local.

## Iteraciones 4124-4125
- 4124: correccion de produccion en `authority_activation.go`: el timestamp de una mutacion efectiva de campana de propietario avanza estrictamente respecto de la version persistida, incluso si retrocede el reloj. Regresion SQLite `TestOwnerCampaign4124CASVersionMonotonicUnderClockRollback`: version adelantada dos horas, CAS valido, rechazo de version obsoleta, nueva actualizacion y dos auditorias exactas. Focales 4111/4119/4124 PASS x3.
- 4125: Admin/App PASS x2; HTTP PASS x2; vet Admin/App/HTTP/SQLite PASS. Se corrigio un error de invocacion de ruta inexistente `transport/http` y se reejecuto usando el paquete real `httpapi`. No se corrio SQLite integral ni race general.

## Pendientes concretos
- PX1.1/PX1.2: aceptacion documental formal; PX1.3: snapshots historicos originales.
- PX5.1/PX5.2: aceptacion integral API y Wallet externa.
- PX5.3: paridad SQLite/fallback restante y roles.
- PX5.4: rollback/recuperacion de restantes mutaciones y fallos post-commit.
- PX5.5: CAS transversal y adopcion por cliente Wallet, request keys persistentes, recuperacion de respuestas perdidas, concurrencia restante.
- PX6.1: RPC/EVM real, finality y reorganizaciones.
- Validacion final: 46 E2E externos, SQLite integral y race general diferidos.

Avance historico estimado 82%, pendiente 18%; no recalculado. X.5: 5/5 criterios con evidencia focal, 0/5 certificados integralmente.

## Proxima tarea 4126
Priorizar idempotencia persistente por clave de solicitud en actualizaciones de campanas, reintentos post-commit y adopcion del CAS por cliente Wallet. Mantener el incremental acumulativo desde 3974 sin pedir aplicacion hasta cierre mas amplio.
