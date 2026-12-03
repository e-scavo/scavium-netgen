# SCAVIUM Faucet - Implementacion 26 - PROXIMA TAREA corte 6011

**Base aplicada vigente: 5994. Incremental 5995-6011 generado, pendiente de confirmacion de aplicacion. Proxima iteracion 6012.** Si usuario confirma 6011 aplicado, nuevo diferencial 6012-N sobre 6011; si no, continuar 5995-N sobre 5994. Mantener la numeracion historica y auditoria append-only, no reescribir auditorias previas.

## Pendientes autonomos concretos

1. Inspeccionar otras familias de receipts administrativos (token update/disable, campañas, allowlist no-op historicos, registro/review) con RED reproducibles para cronologia, integridad de auditoria y vinculo a request original; preservar limites de recibos pre-migracion sin MAC.
2. Probar apertura/migracion 074 bajo concurrencia multiproceso y colision de schema migrations. Revisar si `Migrate` soporta simultaneidad de inicios de proceso con la misma BD; si se confirma defecto RED, corregir retry/idempotencia sin reescribir migraciones previas.
3. Medir proof-IP/adapters/antifraude y blocklist IPv6 amplio con datos sinteticos y query plans; priorizar costo de compatibilidad en consultas IPv4 sobre grandes conjuntos IPv6, sin perder equivalencias historicas ni alterar trust boundary de XFF.
4. Focalizar fallas tipadas de inspector RPC, receipt canonico/finality/reorg con clientes simulados y controles post-observacion; no declarar RPC real validado ni cambiar criterios de autoridad sin evidencia.
5. Profundizar la auditoria retrospectiva de pruebas y codigo historico, separar fixtures desalineadas de regresiones productivas; agregar pruebas de rollback y regresion basadas en resultados de RED. Mantener test focal antes de cada ZIP.

## Aceptacion externa y suites diferidas

PX1 upgrade **real** 069-074 con backup/restauracion, PX5.1 proxy/firewall/XFF/roles desplegados, PX5.2 Flutter Wallet Web/Android y proof-IP/captcha/riesgo end-to-end, PX5.3 Ed25519 custodios independientes y rotacion, PX5.4/PX6.1 RPC real finality/reorg, PX5.5 SQLite integral concluyente / `go test -race` general / E2E prolongados **DIFERIDOS POR ACUERDO**. No solicitar al usuario esas suites hasta cierre funcional suficiente.

**82% global historico, 18% pendiente (+0pp); X.5 y progreso funcional granular no cuantificables con pesos heredados. Ningun hito general cerrado. APLICAR** 5995-6011 sobre 5994 tras backup habitual de DB antes de migracion 074. Esperar confirmacion de aplicacion para actualizar la base.
