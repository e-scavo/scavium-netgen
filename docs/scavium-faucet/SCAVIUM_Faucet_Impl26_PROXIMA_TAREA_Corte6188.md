# SCAVIUM Faucet — Implementación 26 — PRÓXIMA TAREA Corte6188

**Aplicado confirmado: 6143; generado acumulativo: 6144–6188; no confirmado aplicado. Siguiente iteración 6189.** Mantener prefijo de auditoría byte a byte; conservar todos los cambios históricos y documentos de cortes anteriores, e incluir tres documentos de continuidad en cada ZIP.

## Pendientes autónomos prioritarios

1. **Journal, reconciliación y cancelaciones**: reforzar con nuevos casos límite RED/GREEN en recuperación parcial, commits/cancelación y snapshots, sin suites integrales; la regresión seleccionada ACK 2437/2438/2440/2450/2272/2273 PASS x2 en 6188, no implica cierre de integrales.
2. **Backfill y evidencia IP forense**: el CLI ya tiene verificación read-only y escritura explícita, pero todavía carece de plan/ejecución en copia real, captura de resultados previos y auditoría de aliases que no sean IP válidas. Considerar mecanismo de preview/reportes sin mutación, curso de cursor y ventana exclusiva, con pruebas acotadas.
3. **Reparación SQLite y drift**: revisar otras expresiones de DEFAULT (no convertir el analizador en evaluador SQL), compatibilidad de `CREATE TABLE`, restricciones históricas y casos de cancelación de actualizaciones transaccionales. No reescribir migraciones 001–101.
4. **RPC/reorg/finality**: simular fallos de transporte/identidad y canonical receipt, sin atribuir pruebas EVM reales.
5. **Proof-IP / confianza proxy/XFF**: validar escenarios IPv6, adaptadores y equivalencia de clientes; contraste con una red real está pendiente.

## Bloqueos y pruebas diferidas

PX1 SQLite real 069–101/backup/rollback/restore; PX5.1 proxy/firewall/XFF/roles; PX5.2 Flutter/captcha/proof-IP/E2E y backfill controlado real; PX5.3 custodios Ed25519/rotación/hardware; PX5.4 y PX6.1 RPC EVM real y reorg; PX5.5 SQLite integral concluyente, `go test ./...`, race general, E2E largos diferidos. No ejecutar suites prolongadas. Histórico global 82%/18%, X.5 sin denominador ponderado, cero hitos generales cerrados.

Recomendación de este corte: **APLICAR** acumulativo 6144–6188 directamente sobre el ZIP 6143 aplicado, luego hacer validación local cuando se acuerde. No ejecutar el backfill automáticamente. Actualizar base solo al confirmarse aplicación.
