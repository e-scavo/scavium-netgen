# SCAVIUM Faucet - Implementacion 26 - PROXIMA TAREA corte 6055

**Base aplicada confirmada: 5994; ultima generada: 5995-6055; siguiente iteracion: 6056.** Si el usuario confirma 6055 aplicado, generar incremental 6056-N; sin confirmacion mantener acumulativo 5995-N desde 5994. No asumir aplicacion por silencio. Auditoria append-only.

## Pendientes autonomos siguientes

1. Auditar replays owner updates sobre filas importadas sin evidencia de creacion original; buscar un invariante comprobable contra alteraciones de `created_at` aun dentro de cronologia valida. No inventar prueba criptografica para recibos antiguos ni frente a DB totalmente reescrita.
2. Revisar autoridad y contencion multiproceso focales de claim/administracion/watcher, con RED reproducibles antes de cambiar reglas. Mantener deferidas integrales/race general.
3. Investigar planes de consulta bajo cardinalidades IPv6 sinteticas mas grandes y XFF trusted/untrusted; pruebas actuales son solo query plans e IP focales sin cargas extensas.
4. Profundizar RPC inspector/canonical receipt/finality/reorg con fallos simulados bien tipados; validacion cadena EVM real separada.
5. PX1: validar upgrade real 069-076, restauracion/backup en copia del entorno del usuario al aplicar, sin ejecutar SQLite integral ahora.

## Criterios de validacion y cierre

Ningun hito general PX se declara terminado. PX5.1 proxy/XFF/firewall/roles reales; PX5.2 Flutter Web/Android, captcha/riesgo/proof-IP E2E; PX5.3 custodios Ed25519 independientes y rotacion; PX5.4/PX6.1 RPC real y reorg/finality; PX5.5 SQLite integral concluyente, race general, E2E prolongados **DIFERIDOS POR ACUERDO**. Falta acceptance de hardware/operacion real. Estimacion historica 82% global/18% pendiente (+0pp), X.5 no cuantificable con ponderacion fiable.

**APLICAR** 5995-6055 sobre base 5994 previa copia de seguridad SQLite (migraciones nuevas 075 y 076, ademas de 074 no aplicado). Sin aplicar individualmente 6038. Las pruebas focales, inmutabilidad y upgrades sinteticos pasaron, pero no equivalen a suite integral ni deployment real.
