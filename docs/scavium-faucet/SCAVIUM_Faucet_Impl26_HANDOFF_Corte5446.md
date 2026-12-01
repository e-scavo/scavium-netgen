# SCAVIUM Faucet — Impl26 — HANDOFF corte 5446

**Base última aplicada 5225; ZIP acumulativo PENDIENTE 5226–5446. NO APLICAR. Próxima iteración 5447.**

5441: `revocationauthority.validate` rechaza controles Unicode invisibles y bidireccionales en campos Ed25519 firmados; prueba PASS. 5442: `config.Validate` detecta credenciales duplicadas entre roles administrativos antes de iniciar; prueba PASS. 5443: integraciones HTTP con firma Ed25519 y `FromEnv` PASS. 5444: se corrigió fixture de auditoría XFF que esperaba primer salto, obsoleto después de 5415; PASS. 5445: dos pasadas completas de config/autoridad, HTTP focal, app compile y `go vet` PASS. 5446: auditoría append-only, manifiesto y ZIP acumulativo.

PX5.3 requiere custodia, rotación y aceptación desplegada; PX5.1 requiere topología real y matriz; PX5.4 nodo EVM externo y operación desplegada; PX6.1 E2E finality/reorg; PX5.2 Flutter, PX1 aceptación, PX5.5 SQLite integral/race del usuario y ~46 E2E. Fallback intacto y revocación ordinaria verificada prohibida. Global histórico 82%/18%; X.5 sin ponderación.
