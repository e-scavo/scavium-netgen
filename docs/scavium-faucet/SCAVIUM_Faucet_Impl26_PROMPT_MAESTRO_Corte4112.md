# SCAVIUM Faucet - Implementacion 26 - Corte 4112

Base aplicada: 3974. ZIP acumulativo 3975-4112. No aplicar aun. SQLite integral y race general diferidos para ejecucion local.

## Iteraciones 4110-4112
- 4110: implementacion opcional de expected_updated_at en CampaignRequest; UpdateOwnerCampaignWithAuditCAS comprueba version persistida dentro de transaccion SQLite y en predicado SQL de actualizacion. Una version antigua devuelve ErrCampaignVersionConflict y no produce mutacion ni auditoria. La ruta sin version conserva compatibilidad historica.
- 4111: regresion real SQLite de version vigente, rechazo de version obsoleta sin audit, y actualizacion con version nueva. PASS x3.
- 4112: Admin y App PASS x2; go vet Admin/App/SQLite PASS. Integridad ZIP comprobada. No se corrio SQLite integral ni race general.

## Limites y pendientes
- CAS es opt-in; el cliente Wallet/API debe suministrar expected_updated_at para obtener proteccion contra lost updates. Pendiente mapear conflicto a HTTP 409 y extender pruebas API/cliente y concurrencia multiproceso. Pendiente clave persistente de idempotencia por solicitud para replays historicos.
- PX1.1/PX1.2: aceptacion documental formal; PX1.3: snapshots historicos originales.
- PX5.1/PX5.2: aceptacion integral API y Wallet externa.
- PX5.3: paridad SQLite/fallback restante y roles.
- PX5.4: rollback/recuperacion de restantes mutaciones y fallos post-commit.
- PX5.5: CAS transversal y obligatorio cuando corresponda, request keys persistentes, multiproceso y recuperacion de respuestas perdidas.
- PX6.1: RPC/EVM real, finality y reorganizaciones.
- Validacion final: 46 E2E externos, SQLite integral y race general diferidos.

Avance historico estimado 82%, pendiente 18%; no recalculado. X.5: 5/5 criterios con evidencia focal, 0/5 certificados integralmente.

## Proxima tarea 4113
Integrar respuesta HTTP 409 y contratos de version, ampliar pruebas de concurrencia multiproceso con CAS, evaluar idempotencia por request key, y cerrar un bloque general antes de indicar aplicacion.
