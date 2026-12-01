# SCAVIUM Faucet — Impl26 — HANDOFF corte 5404

**Base aplicada 5225; ZIP acumulativo PENDIENTE 5226–5404. NO APLICAR. Próxima iteración 5405.**

5400: cambio productivo SQLite exige paridad de símbolo, tipo y decimales del activo con registro aprobado verificado, además de propietario y contrato. 5401: rechazo de evidencia ambigua con múltiples registros aprobados contradictorios; rollback y reutilización de aprobación tras reparación. 5402: E2E HTTP/SQLite 409 para mismatch sin consumir nonce, 200 tras corrección, 409 replay. 5403: tres pasadas focales SQLite y HTTP PASS, go vet SQLite/HTTP/revocationauthority PASS. 5404: auditoría append-only, manifiesto SHA256, CRC y continuidad.

PX5.3 queda pendiente de aceptación desplegada, política de aprobación externa y custodia/rotación real; PX5.1 permisos/proxies; PX5.4 recuperación externa; PX6.1 finality/reorg; PX5.2 Flutter; PX1 aceptación; PX5.5 SQLite integral/race diferidas (usuario), ~46 E2E externos. Fallback intacto, revocación ordinaria verificada prohibida. Global histórico 82%/18%, X.5 indeterminado.
