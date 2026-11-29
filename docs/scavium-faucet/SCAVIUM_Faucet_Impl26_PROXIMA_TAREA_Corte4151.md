# SCAVIUM Faucet - Implementacion 26 - Corte 4151

Base aplicada 3974. ZIP incremental acumulativo 3975-4151. NO APLICAR AUN. SQLite integral y race general diferidos para validacion local.

## Iteraciones verificadas 4145-4151
- 4145: migracion 043_owner_campaign_request_results.sql y metodo SQLite UpdateOwnerCampaignWithAuditCASKey; ledger persistente en la misma transaccion que la actualizacion y auditoria; fingerprint de owner, actor, payload y version CAS; replay tras respuesta perdida y conflicto por clave reutilizada con distinto contenido.
- 4146: fingerprint excluye cronologia generada por el servidor y canoniza la version; replays validan propiedad vigente de campana y token para no revivir autoridad despues de transferencia.
- 4147: campo opcional request_key en CampaignRequest; integracion administrativa CAS; validacion anticipada de clave, longitud y version; adaptadores sin soporte rechazan clave sin degradar a escritura no versionada.
- 4148: prueba SQLite de reapertura y replay persistente, sin nueva auditoria.
- 4149: HTTP 409 campaign_request_key_conflict; rechazo anticipado de request_key en creacion, que aun no soporta idempotencia por clave.
- 4150: prueba concurrente con dos conexiones SQLite independientes; un unico commit y auditoria, y recuperacion por retry despues de BUSY; PASS x10. NO equivale a multiproceso OS.
- 4151: validacion: regresiones focales 4145/4148 PASS x3; Admin/App/HTTP completos PASS x2; go vet Admin/App/HTTP/SQLite PASS; ZIP acumulativo e integridad verificados.

## Limites y pendientes de la implementacion por clave
- Solo actualizaciones CAS de campanas de propietario; no aplica a creacion, deshabilitacion ni mutaciones administrativas restantes.
- No se implemento TTL, limpieza ni limites de volumen del ledger; definir retencion y operacion antes de certificar produccion.
- No se verifico aun el caso de multiproceso OS ni la adopcion real del campo request_key en Wallet externo.
- El replay exige que propietario actual conserve autoridad sobre campana y token. Reintento requiere nueva prueba Wallet si el desafio previo fue consumido.

## Pendientes para cerrar hitos generales
- PX1.1/PX1.2: aceptacion documental formal; PX1.3: snapshots historicos originales.
- PX5.1/PX5.2: aceptacion integral API y Wallet externa.
- PX5.3: paridad SQLite/fallback restante y roles.
- PX5.4: rollback/recuperacion de restantes mutaciones y fallos post-commit.
- PX5.5: ampliar request keys a otras operaciones, multiproceso, adopcion por cliente Wallet, CAS transversal y concurrencia restante.
- PX6.1: RPC/EVM real, finality y reorganizaciones.
- Validacion final: 46 E2E externos, SQLite integral y race general diferidos.

Avance historico estimado 82%, pendiente 18%, no recalculado. X.5: 5/5 criterios con evidencia focal, 0/5 certificados integralmente.

## Proxima tarea 4152
Probar request_key entre procesos OS, manejo de respuestas perdidas con Wallet firmado, rollback si falla la escritura del ledger, y persistencia de replays en rutas HTTP; definir retencion y ampliar a otras mutaciones. Mantener el incremental acumulativo desde 3974 sin pedir aplicacion hasta cierre general mas amplio.
