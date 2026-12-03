# SCAVIUM Faucet - Implementacion 26 - HANDOFF corte 5944

**ULTIMA BASE APLICADA 5822. Base técnica previa 5930. Ultimo acumulativo GENERADO 5823-5944 NO aplicado. Siguiente 5945. NO APLICAR TODAVIA.** ZIP debe incluir todo el diferencial desde 5822. Auditoría append-only: prefijo de 5930 conservado sin cambios.

## Ejecución 5931-5944

- 5931-5932 RED: 8 escenarios de auditoría policy keyed ausente/alterada y 2 cambios silenciosos de filas; 5933 GREEN ×2: replay valida estado y evidencia auditoría en la misma transacción.
- 5934 RED adicional ×2 por detalle y timestamp; GREEN ×3: nuevos recibos con evidencia SHA256 vinculada a auditoría, sin reemplazar hashes antiguos.
- 5935-5936 pruebas compatibilidad receipt histórico y presupuesto/filas extra ×2 PASS; 5937 regresión multiproceso y política histórica ×2 PASS.
- 5938 RED por falta de índice IPv6 legacy; 5939 nuevo índice parcial migración 071 y consulta INDEXED BY; GREEN plan y upgrade de DB histórica ×3 PASS.
- 5940 SQLite 70 resultados PASS ×2; 5941 HTTP 10 resultados PASS ×2; 5942 vet seis paquetes + build Faucet + gofmt PASS. 5943-5944 docs y ZIP (no iteraciones funcionales).
- No se alteró el modelo de confianza proxy/XFF ni la política de revocación, `go.mod` o `go.sum`. SQLite integral/race/E2E prolongados DIFERIDOS.

## Limitaciones

Los recibos antiguos de política tienen huella de payload pero no vínculo al detalle de auditoría; la comprobación temporal solo acepta evidencia no ambigua y no suple un certificado criptográfico histórico. Migración 071 index-only pendiente de validación local con datos reales junto con 069/070. Medición de rendimiento productivo no realizada.

## Pendientes

PX1 snapshots/aceptación/migraciones reales; PX5.1 proxy/firewall/XFF/roles; PX5.2 Flutter Wallet/captcha/riesgo/proof-IP/E2E; PX5.3 Ed25519 independiente; PX5.4/PX6.1 RPC externo/finality/reorg; PX5.5 SQLite integral, race general, E2E prolongados a ejecutar localmente por usuario. Discrepancias históricas de hash/logs gitignore 5822 no se restauran especulativamente.

**Global histórico 82% implementado/18% pendiente (+0 pp), X.5 sin ponderación; 0 hitos generales cerrados. NO APLICAR TODAVIA.**
