# SCAVIUM Faucet — Impl26 — HANDOFF corte 5440

**Base última aplicada 5225; ZIP acumulativo PENDIENTE 5226–5440. NO APLICAR. Próxima iteración 5441.**

5436: `requireJSONContentType` rechaza Content-Type ambiguo/repetido en variantes case-insensitive; prueba PASS. 5437: el endpoint extraordinario Ed25519 sólo admite contenido sin codificación o `identity`, evita transformaciones y cabeceras duplicadas; prueba PASS. 5438: router HTTP real con firma independiente válida y fake durable verifica que solicitudes rechazadas HTTP 415 jamás llegan a mutación; prueba PASS. 5439: regresiones de revocación/roles y `go vet` PASS. 5440: auditoría append-only, manifiesto y ZIP acumulativo comprobados.

PX5.3 sigue requiriendo custodia/rotación real, política y aceptación operativa externa. PX5.1 topología real y matriz; PX5.4 nodo EVM externo y recuperación desplegada; PX6.1 E2E finality/reorg; PX5.2 Flutter, PX1 aceptación, PX5.5 SQLite integral/race del usuario y ~46 E2E. Fallback intacto y revocación ordinaria verificada prohibida. Global histórico 82%/18%, X.5 sin ponderación.
