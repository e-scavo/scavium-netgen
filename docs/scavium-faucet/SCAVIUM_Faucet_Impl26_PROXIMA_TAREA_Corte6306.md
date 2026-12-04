# SCAVIUM Faucet - Implementacion 26 - PROXIMA TAREA Corte6306

**Base APLICADA confirmada 6143; ZIP generado acumulativo 6144-6306 NO confirmado aplicado. Siguiente iteracion 6307.** No perder codigo, pruebas ni corte historico; auditoria append-only y tres documentos. Si el usuario confirma aplicado 6306 iniciar 6307-N; de lo contrario seguir 6144-N sobre 6143.

## Pendientes autonomos a priorizar

1. Revisar mas escenarios de linaje en `InspectDurableAck2749`: ownership hash entre tablas/ventanas, journal y recuperacion, manteniendo compatibilidad legacy y precedencia de errores definida. Tests RED-GREEN reales, incluyendo reapertura y cancelacion cuando sea util.
2. Revisar mantenimiento opt-in: escritura sobre SQLite existente, verificaciones de secuencia y cursores bajo estados historicos; probar cancelacion y contencion multiproceso sinteticas. No introducir reparaciones implicitas ni prometer snapshot ante concurrencia de escritores.
3. Auditar riesgos restantes en proof-IP/IPv6 historica, adaptadores y DDL de otras migraciones sin endurecimiento general incompatible.
4. Inspeccion RPC/canonical receipt/reorg/finality mediante fallos simulados bien tipados y aislamiento de side effects. RPC EVM real requiere entorno externo.

## Bloqueos / pruebas diferidas

PX1 upgrade 069-101 real con backup/restore/rollback. PX5.1 proxy, firewall, XFF y roles. PX5.2 Flutter/captcha/proof-IP/adapters/E2E, backfill en copia. PX5.3 independencia custodios/aprobadores Ed25519, rotacion y hardware. PX5.4/PX6.1 RPC real, fallos de transporte/finality/reorg. PX5.5 suites largas, race general, SQLite integral y E2E **diferidas** por acuerdo. Transversal multiproceso sostenido y linaje/drift residual. Avance historico 82%/18%, X.5 sin ponderacion, ningun hito general 100% cerrado.

Corte6306: corregido ACK pendiente con propietario de broadcast RPC ajeno y mismo hash; secuencia sqlite_sequence alterada/ambigua bloqueada en preflight; CLI `--verify-only/--preview/--apply` sin mutar ante contador invalido. Pruebas focales ACK+CLI x2, vet y builds PASS. **Recomendacion APLICAR** 6144-6306 directamente sobre 6143, con backup SQLite, sin ejecutar backfill productivo ni suites integrales.
