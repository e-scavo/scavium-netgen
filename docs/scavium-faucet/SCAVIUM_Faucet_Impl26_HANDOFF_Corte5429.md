# SCAVIUM Faucet — Impl26 — HANDOFF corte 5429

**Última base aplicada 5225; ZIP acumulativo PENDIENTE 5226–5429. NO APLICAR. Próxima iteración 5430.**

5425: cuando XFF está presente pero inválido, `iputil.RealIP` ya no acepta una dirección alternativa desde X-Real-IP; usa peer inmediato. X-Real-IP todavía se admite cuando XFF no está presente. Pruebas históricas 1487/5415 actualizadas conscientemente a esta política. 5426: integración HTTP real de roles y proxy conflictivo. 5427: `Config.Validate` rechaza trusted proxy no literal, CIDR, host:port o listas. 5428: loader real `LoadFromEnv` y pruebas repetidas PASS, `go vet` PASS. 5429: auditoría append-only, docs, manifest y ZIP verificados.

Importante: validar topología real antes de despliegue; 5415 eligió salto derecho de cadena XFF válida para **un solo** proxy confiable. No se incorporó soporte multiproxy. Resta PX5.1 matriz/topología; PX5.3 aceptación y custodia externa; PX5.4 EVM externo; PX6.1 reorg/finality E2E; PX5.2 Flutter; PX1 snapshots; PX5.5 SQLite integral/race locales, ~46 E2E históricos. Fallback intacto y revocación ordinaria verificada prohibida. Global histórico 82%/18%, X.5 indeterminado.
