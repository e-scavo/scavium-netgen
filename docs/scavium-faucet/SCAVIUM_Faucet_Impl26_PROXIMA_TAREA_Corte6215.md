# SCAVIUM Faucet — Implementación 26 — PRÓXIMA TAREA Corte6215

**Base aplicada confirmada: 6143. Último generado acumulativo: 6144–6215, no confirmado aplicado. Próxima iteración 6216.** No perder los anteriores. Si usuario confirma aplicado 6215, nueva base 6215 y paquete 6216–N; si no, seguir acumulando 6144–N sobre 6143. Auditoría append-only.

## Pendientes autónomos priorizados

1. Journal/reconciliación/cancelación: RED/GREEN en recuperación parcial tras commit, timeout, escrituras duplicadas y linaje; ACK seleccionados 2272/2273/2437/2438/2440/2450 PASS x2, no prueba integral.
2. SQL histórico: comprobar drift restante de migraciones con estrategia compatible (no hashes indiscriminados), UPDATE/DELETE y constraints de otras tablas. Test de índices de destino 003 no certifica el esquema completo.
3. Antifraude IP: conteos históricos canónicos antes de backfill y valores inválidos; prueba operativa en copia, preview, backup y opción explícita --apply bajo ventana. No mutar automáticamente, mantener evidencia forense.
4. Proxy/XFF/Proof-IP/adapters: revisión de límites de confianza, identidades IPv6, roles, casos sintéticos; despliegue real pendiente.
5. RPC/reorg/finality: fallos simulados bien tipados, recuperación y recibos canonical, antes de validación EVM real del usuario.

## Pendientes externos / diferidos

PX1: upgrade DB real 069–101, backup/restore/rollback. PX5.1: firewall/proxy/XFF/roles desplegados. PX5.2: Flutter Web/Android/captcha/proof-IP/E2E, backfill real. PX5.3: custodios/aprobadores Ed25519 independientes, rotación/hardware. PX5.4/PX6.1: RPC EVM/reorg/finality reales. PX5.5: SQLite integral/race/E2E largos diferidos por acuerdo. Transversal: contención multiproceso sostenida, journal/lineage, IP legacy inválida. Histórico 82%/18%; X.5 no cuantificable, ningún hito general 100%.

**Recomendación de este corte: APLICAR** 6144–6215 sobre 6143 con backup previo; no ejecutar backfill todavía y no pedir integrales hasta validación local acordada. Ver auditoría y guía Corte6215.
