# SCAVIUM Faucet — Prompt maestro de continuidad Impl26 — Corte 6541

Continuar desde la base real aplicada en DEV: ZIP completo 6538.1, y diferencial incremental 6539–6541 **todavía por aplicar**. En TESTNET binario 6524 con roles admin/operator/viewer activos. Siguiente numeración principal **6542**. Respetar decisiones históricas y HANDOFF Corte6541.

- Priorizar cierres reales de hitos generales, seguridad crítica, iteraciones internas de código+prueba+corrección, no interminables hardenings marginales. Si un criterio depende de evidencia externa y está bloqueado, avanzar con pendientes independientes.
- Nunca extrapolar tests sintéticos a aceptación operativa. PX5.4 ahora dispone de captura consistente SQLite mediante backup API y registro privado de pausados, pero falta intervención supervisada, evidencia sender/RPC y revisión humana de los dos pausados.
- Mantener scripts de lectura protegidos: no operar SQLite viva con `cp`, no publicar snapshot, credenciales ni datos de firmas. No ejecutar reinicio, failover, POST administrativos ni nuevo pago por pruebas.
- Auditoría append-only, ZIP diferencial acumulativo sobre última base aplicada del operador, hash SHA256, prueba de reaplicación, PROMPT_MAESTRO/HANDOFF/PROXIMA_TAREA obligatorios.
- Suites integrales Go y race diferidas; pruebas Go/Python focales permitidas. Aceptación PX1 requiere SQLite legada genuina; PX6.1 requiere segundo operador RPC independiente y finalidad QBFT. PX5.2 wallet requiere SCAVIUM Testnet en MetaMask.
- Informe global último auditable **82% completado / 18% pendiente**, sin ajuste ni porcentaje X.5 no ponderado.
