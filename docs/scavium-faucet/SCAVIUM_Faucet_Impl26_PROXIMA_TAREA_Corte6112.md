# SCAVIUM Faucet - Implementacion 26 - PROXIMA TAREA corte 6112

**Base aplicada confirmada 5994, ultimo acumulativo generado 5995-6112, proxima iteracion 6113.** No asumir 6112 aplicado sin confirmacion. Si aplica: 6113-N desde 6112. Si no: 5995-N desde 5994. Auditoria append-only y 3 documentos de corte obligatorios.

## Pendientes autonomos siguientes

1. Auditar claves de reintento y de recuperacion de journal contra `UPDATE OR REPLACE` y colisiones por indices unicos no cubiertos, con RED antes de cambiar produccion. Distinguir version 0 historica y version 1 firmada.
2. Verificar que la validacion de estado de snapshots/claims sea resistente a escrituras SQL fuera de banda y que la recuperacion fail-closed rechace linajes historicos imposibles; no inventar evidencia para filas anteriores a 034.
3. Estudiar contencion focal multiproceso entre migracion de schema, claims, watcher y control administrativo con datos sinteticos. No ejecutar SQLite integral ni race general sin intervencion del usuario.
4. Continuar auditoria del proof-IP/trusted XFF e indices IPv6 canonico/legacy con datos sinteticos y EXPLAIN. No reescribir historicos.
5. Completar pruebas simuladas RPC/finality/reorg y preparar criterios de aceptacion sobre RPC real, sin declarar validaciones productivas.

## Dependencias externas y limitaciones

PX1: aceptar migraciones 069-101 sobre copia de SQLite REAL con backup/restore/rollback. PX5.1 proxy/firewall/XFF/roles desplegados. PX5.2 Flutter Wallet Web/Android y captcha/riesgo/proof-IP/adapters E2E. PX5.3 Ed25519 operacional independiente. PX5.4/PX6.1 RPC real finality/reorg. PX5.5 SQLite integral concluyente, race general, E2E largos DIFERIDOS POR ACUERDO. Los triggers no protegen contra administradores que controlan el schema.

Historico 82% global/18% pendiente (+0pp), X.5 sin denominador ponderado. Cierre focal de seis barreras de integridad; ningun hito general 100%. Decision recomendada: **APLICAR 5995-6112** directamente sobre 5994, respaldo SQLite previo, sin aplicar cortes intermedios por separado.
