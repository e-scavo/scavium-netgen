# SCAVIUM Faucet — Impl26 — HANDOFF corte 5451

**Base última aplicada 5225; ZIP acumulativo PENDIENTE 5226–5451. NO APLICAR. Próxima iteración 5452.**

5447: el endpoint extraordinario exige `Content-Type` explícito con JSON UTF-8; no afecta otros endpoints. 5448: compara cadena firmada con cadena configurada antes de llamar a SQLite. 5449: prueba HTTP Ed25519 válida con store observable para rechazos sin mutación, tres pasadas PASS. 5450: dos pasadas de HTTP focal y `go vet` PASS. 5451: auditoría append-only, manifiesto y acumulativo.

PX5.3 requiere custodia, rotación y aceptación desplegada; PX5.1 requiere topología real y matriz; PX5.4 nodo EVM externo y operación desplegada; PX6.1 E2E finality/reorg; PX5.2 Flutter, PX1 aceptación, PX5.5 SQLite integral/race del usuario y ~46 E2E. Fallback intacto y revocación ordinaria verificada prohibida. Global histórico 82%/18%; X.5 sin ponderación.
