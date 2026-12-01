# SCAVIUM Faucet — Impl26 — PRÓXIMA TAREA corte 5393

Próxima iteración **5394**, última base **5225** y ZIP pendiente **5226–5393**. Buscar cierres funcionales amplios, no prolongar herramientas auxiliares. PX5.3 aceptación desplegada, custodia y rotación fuera del Faucet, validación de roles; el inspector `receipt` ya verifica ledger/auditoría/estado y firma histórica opcional sin modificar SQLite, rechaza auditoría no canónica y hardlinks. PX5.1 roles/métodos/proxies; PX5.4 EVM externo/despliegue; PX6.1 finality/reorg; PX5.2 Flutter Wallet; PX1 aceptación/snapshots. SQLite integral/race diferidas para usuario, ~46 E2E externos pendientes.

Mantener auditoría append sin reordenar, ZIP acumulativo 5226–N, manifiesto SHA256, CRC y tres documentos. Distinguir `receipt_consistent=true` de `signature_verified=true`. Fallback intacto, revocación ordinaria de tokens verificados bloqueada. Global histórico estimado 82%/18%, X.5 sin nueva ponderación. NO APLICAR.
