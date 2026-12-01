# SCAVIUM Faucet — Impl26 — HANDOFF corte 5409

**Base aplicada 5225; ZIP acumulativo PENDIENTE 5226–5409. NO APLICAR. Próxima iteración 5410.**

5405: vulnerabilidad reproducida de `INSERT OR REPLACE` que eludía inmutabilidad de recibos extraordinarios cuando `recursive_triggers=OFF`. Migración 068 con BEFORE INSERT y rechazo de nonce existente, más regresión con FAIL previo y PASS posterior. 5406: REPLACE/UPSERT probados con conexión independiente y `recursive_triggers=OFF/ON`, nonce nuevo admitido. 5407: migración de base histórica con recibo preexistente, reapertura y recibo intacto. 5408: suites focales extraordinarias SQLite/HTTP PASS dos pasadas, `go vet` tres paquetes PASS. 5409: auditoría append-only, manifiesto, CRC y continuidad.

PX5.3 pendiente de aceptación desplegada, custodia/rotación de claves y aprobación externa; PX5.1 roles/proxies; PX5.4 RPC real/despliegue; PX6.1 finality/reorg; PX5.2 Flutter; PX1 aceptación; PX5.5 integrales/race diferidas (usuario), ~46 E2E externos. Fallback intacto, revocación ordinaria verificada prohibida. Global histórico 82%/18%, X.5 indeterminado.
