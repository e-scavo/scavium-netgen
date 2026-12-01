# SCAVIUM Faucet — Impl26 — HANDOFF corte 5373

**Base aplicada:** 5225. **Incremental pendiente:** 5226–5373. **Próxima iteración:** 5374. **NO APLICAR** todavía.

5369: migración 067 y huella SHA256 de clave pública Ed25519 verificadora en ledger + auditoría extraordinaria; legacy receipts con huella vacía. 5370: inspector offline incluye huella solamente cuando firma válida. 5371: tests SQLite de key mismatch, inmutabilidad, legacy y rotación tras reapertura; fixture INSERT por posición corregido. 5372: focales SQLite 3x, HTTP 2x, CLI/verificador 3x PASS, go vet cuatro paquetes PASS. 5373: runbook, auditoría, manifiesto y paquete acumulativo.

La clave privada nunca entra al Faucet; solo una clave pública activa en configuración. Falta custodia/rotación humana, aceptación de despliegue y matriz permisos/proxies PX5.3/PX5.1; PX5.4 EVM externo; PX6.1 reorg/finality EVM; PX5.2 Flutter; PX1 aceptación; PX5.5 integrales locales y ~46 E2E históricos diferidos. Fallback y prohibición de revocación ordinaria intactos. Global histórico 82%/18%; X.5 no recalculable.
