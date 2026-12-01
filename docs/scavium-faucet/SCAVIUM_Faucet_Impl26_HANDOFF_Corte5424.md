# SCAVIUM Faucet — Impl26 — HANDOFF corte 5424

**Última base aplicada 5225; ZIP acumulativo PENDIENTE 5226–5424. NO APLICAR. Próxima iteración 5425.**

5420: endpoint de revocación extraordinaria ahora rechaza alias de campo JSON únicos con mayúsculas, además de duplicados (previamente solo detectaba estos últimos); regresión HTTP con firma Ed25519 válida, ninguna solicitud no canónica llega a SQLite. 5421: misma política en inspector offline `approve`. 5422: misma política en inspector `receipt`. 5423: pruebas focales HTTP/inspectores y `go vet` PASS. 5424: auditoría append-only, docs, manifest y ZIP verificados.

Sigue pendiente aceptación externa de PX5.3 (claves y política), PX5.1 validación de topología de proxy (desde 5415 XFF toma el salto derecho de cadena válida), PX5.4 EVM externo, PX6.1 reorg/finality E2E, PX5.2 Flutter, PX1 snapshots, PX5.5 SQLite integral/race locales, ~46 E2E históricos. Fallback intacto y revocación ordinaria verificada prohibida. Global histórico 82%/18%, X.5 indeterminado.
