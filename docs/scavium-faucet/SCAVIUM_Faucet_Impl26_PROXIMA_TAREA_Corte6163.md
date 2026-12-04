# SCAVIUM Faucet — Implementación 26 — PRÓXIMA TAREA Corte6163

**Último aplicado confirmado 6143. Último diferencial generado 6144–6163 desde 6143 (aplicación aún no confirmada). Siguiente iteración 6164.** Si confirma aplicado 6163, avanzar 6164–N desde 6163. Si no, conservar 6144–N acumulativo desde 6143, sin perder 6152 ni 6163. Continuar con iteraciones de implementación RED/GREEN y QA real. Mantener el audit append-only y tres documentos de continuidad exactos.

## Pendientes autónomos prioritarios

1. Auditar otro conjunto acotado de invariantes SQLite fuera de las 32 guardas 021–068, 20 076–095, seis 096–101, índice 013 e índice 018; evitar comprobación de hash global incompatible con DB históricas. Alternativa: revisar integridad de claves/linaje y acciones de reconciliación bajo caída/cancelación.
2. Evaluar un **backfill acotado y seguro** de señales de abuso IPv6 históricas no canónicas (sin alterar SQL de migraciones 001–101 ni reescribir auditoría). Hasta ello, solo se garantiza equivalencia de eventos nuevos y coincidencia literal legada exacta.
3. Revisar `ALTER TABLE ADD COLUMN` con DEFAULT y CHECK compuestos adicionales; el reparador es deliberadamente léxico y fail-closed, no un parser SQL universal.
4. Fallos simulados RPC EVM (transporte, canonical receipt, reorg/finality, restart), journal/reconciliación y contención multiproceso sintética acotada; no ejecutar suites integrales largas.
5. Proof-IP / límites de confianza de XFF / IPv6 y adaptadores con tests E2E focales, sin confundir con despliegue real.

## Dependencias externas / pruebas diferidas

PX1 SQLite real 069–101, backup/restore; PX5.1 firewall/proxy/XFF/roles reales; PX5.2 Flutter/captcha/adapters/E2E; PX5.3 Ed25519/hardware/rotación; PX5.4/PX6.1 RPC EVM/finality/reorg reales; PX5.5 SQLite integral, race general y E2E prolongados **diferidos** según acuerdo. No declarar cierre general. Global histórico 82%/18%, X.5 sin denominador cuantificado, ningún hito general 100%.

Recomendación actual **APLICAR** 6144–6163 sobre 6143 aplicado, guardando backup DB por verificaciones nuevas de DDL. Próxima entrega diferir aplicación hasta nuevo bloque cerrado si usuario decide seguir acumulando.
