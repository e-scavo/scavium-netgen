# SCAVIUM Faucet — Impl26 — HANDOFF corte 5368

**Base aplicada:** 5225. **Incremental pendiente:** 5226–5368. **Próxima iteración:** 5369. **NO APLICAR** todavía.

5363–5364: comando offline `cmd/scavium-faucet/approve` para digest/verify Ed25519 sin private key, con validación JSON estricta. 5365–5366: evidencia auditada extraordinaria con nonce_hex/reason_hex no ambiguos, preservando ledger del nonce original. 5367: focales inspector/SQLite/HTTP tres pasadas PASS, go vet cuatro paquetes PASS. 5368: consolidación, CRC, manifiesto, docs. Ninguna prueba integral/race general/EVM externo.

PX5.3 aún requiere custodia y rotación fuera de banda, aceptación desplegada y matriz permisos/proxies; PX5.1 matriz/proxies; PX5.4 recuperación EVM real y despliegue; PX6.1 reorg/finality EVM; PX5.2 Flutter Wallet; PX1 aceptación/snapshots; PX5.5 SQLite integral/race locales diferidos y ~46 E2E externos. Fallback intacto, revocación ordinaria verificada prohibida. Estimación global heredada 82%/18%; X.5 sin dato verificable.
