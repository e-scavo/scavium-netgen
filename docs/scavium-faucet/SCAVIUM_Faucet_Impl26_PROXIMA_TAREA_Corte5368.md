# SCAVIUM Faucet — Impl26 — PRÓXIMA TAREA corte 5368

Desde iteración 5369, base aplicada 5225; pendiente acumulado 5226–5368. Prioridades: (1) PX5.3 pruebas de rotación y revocación de clave aprobadora en despliegue controlado, aceptación real, matriz HTTP y procedimientos de custodia independiente; (2) PX5.1 matriz endpoints/métodos/roles/proxies; (3) PX5.4 recuperación real EVM y concurrencia desplegada; (4) PX6.1 finality/reorg EVM E2E; (5) PX5.2 Flutter Wallet, PX1 aceptación/snapshots; PX5.5 integrales locales y ~46 E2E pendientes. No modificar fallback ni autorizar revocación ordinaria verificada.

Nueva herramienta offline `cmd/scavium-faucet/approve`: únicamente digest y verify; no genera/lee claves privadas. Auditoría extraordinaria muestra nonce_hex y reason_hex, ledger conserva nonce original. Seguir incrementales acumulativos 5226–N y auditar prefijo/CRC/SHA256/tres continuidad. Global estimado 82%/18%; X.5 no verificable. NO APLICAR todavía.
