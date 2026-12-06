# SCAVIUM Faucet — Prompt maestro de continuidad Impl26 — Corte 6545

Continuar desde el ZIP completo **6541 confirmado en DEV**, más el nuevo diferencial acumulativo **6542–6545**, una vez aplicado/verificado. TESTNET binario 6524 estable con admin/operator/viewer activos. Próxima iteración principal 6546.

**Prioridad:** cierre efectivo de PX6.1 usando los dos RPC **YA CONFIGURADOS**. NO solicitar otra VPS para hacer observación dual. La segunda VPS que falta es únicamente para **failover distribuido Faucet PX5.4**. Dos URLs RPC no bastan para afirmar independencia de operadores o finalidad QBFT.

Nuevo verificador protegido `scripts/impl26/accept_px61_configured_rpc_6542.py`; ejecutar primero `--plan` remoto (sin red, sin escribir), luego observación RPC real solo tras comprobar estado del plan y seguridad del transporte, almacenando JSON privado 0600. Ver `SCAVIUM_Faucet_Impl26_ACEPTACION_PX61_PX1_Corte6545.md`. No imprimir endpoints ni env secretos. El puente debe instalarse junto a `scripts/accept-impl26-px61-qbft-6500.py`.

PX1: inspector nuevo de SQLite legado offline, no reemplaza el rehearsal histórico con copia genuina. PX5.1: evidencia de tres roles autenticados; custodia del equipo sin cerrar. PX5.2: consulta web aceptada; MetaMask necesita red SCAVIUM Testnet. PX5.4: revisión histórica de dos paused **aceptada y no repetir**; conservar cuarentenas. Failover entre dos servidores Faucet diferido hasta segunda VPS; no ejecutar un reinicio o pago para forzar aceptación. PX5.3 hardware/custodios y PX5.5 suites integrales/race pendientes.

Protocolo obligatorio: varias iteraciones reales antes de entrega, revisión/pruebas/corrección por ciclo, ZIP acumulativo incremental, audit append-only, SHA256, prueba de reaplicación, documentos PROMPT_MAESTRO/HANDOFF/PROXIMA_TAREA. No suites integrales ni race salvo decisión explícita. No modificar nginx, SQLite viva, claves, sender ni generar transferencias. Histórico 82% completo, 18% pendiente, X.5 sin denominador ponderado. No falsear cierres por pruebas sintéticas.
