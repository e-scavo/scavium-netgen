# SCAVIUM Faucet - Implementacion 26 - PROXIMA TAREA corte 5994

**Base aplicada actual: 5982. Corte 5983-5994 generado, NO aplicado sin confirmacion. Siguiente iteracion 5995.** Si usuario aplica 5994, diferencial siguiente 5995-N desde 5994; si no, incremental nuevo acumulativo 5983-N desde 5982.

## Pendientes autonomos concretos

1. Continuar auditoria de receipts keyed de mutaciones administrativas restantes y su trazabilidad de audit/estado/version bajo cambios fuera de banda. No reclamar MAC/firma inexistentes ni reescribir evidencia vieja. Seleccionar nuevo flujo con RED y GREEN reales antes de declarar cobertura.
2. SQLite multiproceso focal: apertura de dos stores, escrituras administrativas conflictivas, receipts concurrentes y `SQLITE_BUSY` recuperable; incluir caso de fallo tras commit/claim control. No ejecutar SQLite integral/race general unilateralmente.
3. Revisar proof-IP/adapters, contencion antifraude y XFF bajo IPv4/IPv6 extremo (sintetico y query plan); mantener proxy trust boundary sin cambios no aprobados.
4. RPC inspector, canonical receipt, finality/reorg: introducir casos tipados de fallos de red/reorg y pruebas con mocks; no confundir con RPC real.
5. Auditar viejas suites integrales: distinguir test desalineado de defecto productivo. Ejecutar nuevos tests en arbol reconstruido desde ZIP antes de entregar. Inspeccionar cualquier nueva regresion y documentar causa, no ocultarla.

## Validaciones externas y diferidas

PX1: upgrade real 069-073 + backup y rollback; PX5.1: proxy, XFF, firewall y roles desplegados; PX5.2: Flutter Web/Android, captcha, riesgo, proof-IP/adapters y E2E; PX5.3: Ed25519 independiente y rotacion; PX5.4/PX6.1: RPC EVM en cadena real con reorg/finality; PX5.5: SQLite integral, `go test -race` general y E2E extensos **DIFERIDOS POR ACUERDO**. Requiere pruebas en entorno local de usuario para cierre general.

## Estado y politica

Global 82% / 18%, +0 pp frente 5982, X.5 y funcional granular sin ponderacion verificable. Ningun PX general cerrado. **APLICAR** como correctivo focal de seguridad de replay; los tests no acreditan aceptacion de toda PhaseX. Mantener 3 documentos de corte y auditoria append-only en cada siguiente entrega, con manifest SHA256 ZIP y diff desde base aplicada.
