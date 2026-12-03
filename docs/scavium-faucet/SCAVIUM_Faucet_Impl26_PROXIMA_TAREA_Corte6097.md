# SCAVIUM Faucet - Implementacion 26 - PROXIMA TAREA corte 6097

**Base aplicada confirmada 5994, ultimo corte generado 5995-6097, proxima iteracion 6098.** Si confirma aplicada 6097, siguiente incremental 6098-N diferencial desde 6097; si no confirma, continuar desde 5994 con ZIP 5995-N. No olvidar 3 documentos de corte ni auditoria append-only.

## Pendientes autonomos propuestos

1. Auditar replays keyed restantes y lineage de timestamps en campanas importadas/recibos anteriores a 075, distinguiendo aquello que puede probarse de la informacion historica ausente. RED reproducible antes de modificar produccion; no dar garantia retroactiva.
2. Revisar interacciones entre BEFORE INSERT de migrations 080-095 y escrituras administrativas en contencion multiproceso sostenida con datos sinteticos. Incluir WAL, conflictos claim control, watcher y rollback. NO ejecutar suites SQLite general/race por acuerdo.
3. Revisar consulta de IP canonical vs legacy IPv6 grande y XFF trusted/untrusted con cardinalidad sintetica (no inferir performance real de EXPLAIN basico).
4. Continuar RPC inspector/canonical receipt/finality/reorg con fallos simulados bien tipados. Validar RPC externo y cadena real unicamente en entorno del usuario cuando corresponda.
5. PX1: aceptar migraciones 069-095 en copia de BD REAL con backup/restore/rollback verificados cuando el usuario aplique el paquete.

## Dependencias y riesgos

PX5.1 depende de proxy/firewall/XFF/roles desplegados; PX5.2 depende Flutter Wallet Web/Android captcha/proof-IP/adapters E2E; PX5.3 Ed25519 custodios/aprobadores independientes; PX5.4/PX6.1 RPC real finality/reorg; PX5.5 SQLite integral concluyente, race general y E2E prolongados **DIFERIDOS POR ACUERDO**. Un actor con privilegios para retirar triggers puede eludir la inmovilidad de los receipts; no afirmar resistencia a control total del esquema.

Global historico 82%/18%, variacion +0pp. X.5 no cuantificable. Ningun hito general 100%. Decision **APLICAR** 5995-6097 directamente sobre 5994 con backup SQLite (incluye 074-095); no instalar cortes intermedios por separado.
