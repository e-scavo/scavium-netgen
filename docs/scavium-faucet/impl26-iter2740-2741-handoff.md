# Implementacion 26 — Corte 2741


## Corte 2741 — iteraciones 2740–2741 (acumulativo sobre 2611)
- Iter2740 PRODUCCION: la inspeccion blockchain conserva `ReceiptGasUsed` y `ReceiptTxIndex` como parte de la evidencia de inclusion. La liberacion de barrera compara ambos valores en su segunda lectura RPC, ademas de hash, altura, status y encabezado canonico.
- Iter2741 REGRESIONES: `TestBroadcast2740ReceiptExecutionIdentityBetweenReads` prueba cambio de `GasUsed` y de `TransactionIndex`; cada cambio retiene el marcador, y la restauracion permite recuperacion.
- Verificacion focalizada: `go test ./cmd/scavium-faucet/internal/store/sqlite -run 'TestBroadcast(2740|2736|2737|2738|2739)' -count=2 -timeout 120s` PASS (Go 1.23.2, cache offline).
- Pendiente: ACK externo completo con RPC real y reinicios; reservas historicas v0; finality/reorg integral; PX1.1/PX1.2/PX1.3/PX6.1; 46 E2E sin certificar. Avance historico no recalibrado: 82% / 18%. No aplicar todavia.
- Nota de alcance: se verifica consistencia entre dos respuestas RPC, NO prueba inmutabilidad ni finalidad de la blockchain.
