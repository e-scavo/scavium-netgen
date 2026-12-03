# SCAVIUM Faucet - Implementacion 26 - HANDOFF corte 5956

**Última base APLICADA 5822. Último incremental GENERADO 5823-5956 NO aplicado; próxima iteración 5957.** Mantener diferencial completo desde 5822, nomenclatura, auditoría append-only y tres documentos de continuidad. **NO APLICAR TODAVIA.**

## Cambios efectivos 5945-5956

- 5945-5946: RED de cuatro replays de cancel/retry con historial firmado o transacción posterior al commit sin `updated_at`; GREEN productivo en la misma transacción.
- 5947-5949: RED de doce cambios silenciosos de metadatos; migración 072 aditiva para snapshot SHA256 en recibos nuevos. Primer GREEN falló por SELECT de cuatro columnas; corregido a cinco; GREEN x3 PASS.
- 5950-5951: RED de retroceso cronológico con `updated_at` futuro, corregido a timestamp estrictamente creciente; GREEN x3 PASS.
- 5952-5953: compatibilidad de recibos históricos sin digest y simulación de actualización de DB pre-072 con recibo persistido, sin reescribir datos; PASS x2.
- 5954: regresión focal dos repeticiones: 114 resultados (principales y subpruebas) PASS; vet seis paquetes, build, gofmt PASS. Go 1.23.2 offline.
- 5955-5956: documentación, auditoría append-only, manifiesto, CRC/SHA256 y reconstrucción del ZIP contra base aplicada 5822.

## Pendientes y límites

PX1 snapshots/aceptación y migraciones 069-072 con datos locales; PX5.1 proxy/firewall/XFF/roles; PX5.2 Flutter Wallet/captcha/riesgo/proof-IP/E2E/adaptadores; PX5.3 Ed25519 independiente; PX5.4/PX6.1 RPC externo/finality/reorg; PX5.5 SQLite integral, race general y E2E prolongados **DIFERIDOS POR ACUERDO**. Los recibos pre-072 carecen de snapshot de metadatos y conservan solo sus evidencias históricas. Discrepancias SHA/logs gitignore de 5822 documentadas sin sobreescritura especulativa. No se alteraron go.mod/go.sum ni modelo proxy o revocación verificada.

**Histórico global 82% implementado/18% pendiente (+0 pp), X.5 sin ponderación; 0 hitos generales nuevos cerrados. NO APLICAR TODAVIA.**
