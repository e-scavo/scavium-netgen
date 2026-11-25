# Iteraciones 2584–2585 — inmutabilidad económica tras journal

Base: incremental 2583 desde 2404.

## Producción
Migración `022_signed_payout_economic_immutable.sql`: trigger para reservas versión 1 con journal firmado persistido. Impide cambios de destinatario, importe, tipo/identidad de token, contrato, decimales y símbolo. Compara valores con `IS NOT` (NULL-safe). Permite cambios de estado, actualizaciones idempotentes y reparaciones históricas de versión 0. No pretende impedir alteraciones anteriores al primer journal; ese intervalo permanece sujeto a la transacción de preparación.

## Pruebas
- `TestSignedEconomic2584ImmutableAfterJournalAndReopen`: siete columnas, reapertura, preservación de importe, estado y legado.
- `TestSignedEconomic2585CrossConnectionNoOp`: dos conexiones, intento contradictorio y actualización idempotente.
- Regresiones focalizadas PrepareSigned/Ack/versionado dos repeticiones PASS; pruebas focalizadas `-race` PASS; `go vet` SQLite PASS.
- Tres repeticiones focalizadas 2584–2585 y versionado PASS.

## Pendientes
Política de legado 0, recuperación RPC/journal/ACK multiproceso, Commit crash, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1 y 46 E2E. 82%/18%, 0/46 certificados. No aplicar todavía. No se ejecutó suite SQLite integral ni blockchain/Wallet/fondos reales.
