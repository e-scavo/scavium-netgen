# SCAVIUM Faucet — Impl26 — HANDOFF corte 5399

**Base realmente aplicada 5225; ZIP acumulativo PENDIENTE 5226–5399. NO APLICAR. Próxima iteración 5400.**

5394: configuración de clave aprobadora de transición adicional, opt-in, validada. 5395: endpoint HTTP selecciona únicamente la clave pública con que se verificó la aprobación y la pasa a SQLite para preservar huella del firmante y nonce durable. 5396: matrices de rechazo de claves inválidas y duplicadas. 5397: eliminación de duplicación en la inicialización de `app.go`, E2E HTTP+SQLite con clave vieja/nueva, promoción, rechazo de firma retirada, reapertura y replay entre tokens. 5398: pruebas focales config/httpapi 3x PASS; sqlite/revocationauthority 2x PASS; compilación app PASS; go vet de 5 paquetes PASS. 5399: auditoría append-only, runbook, continuidad, SHA/CRC ZIP.

**Importante:** durante superposición ambas claves funcionan; retirar inmediatamente clave comprometida, no tratar este cambio como revocación automática. PX5.3 aún necesita custodia/rotación REAL, política de aprobación externa, aceptación desplegada. PX5.1 matriz/proxies; PX5.4 EVM externo/despliegue; PX6.1 finality/reorg; PX5.2 Flutter; PX1 aceptación; PX5.5 SQLite integral/race local diferidas; ~46 E2E. No hubo cambios fallback ni revocación ordinaria verificada. Global estimado 82%/18%; X.5 indeterminado.
