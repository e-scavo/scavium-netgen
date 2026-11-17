# PhaseX — Implementación 26 — Iteración 887

## Objetivo

Cerrar la diferencia entre el inventario operador de recuperación y las barreras de integridad del journal firmadas introducidas en las iteraciones 883–884. La inspección `InspectSendingRecoveryEvidence` podía devolver inventario vacío aunque dos registros **resueltos** compartieran emisor/chain/nonce o un emisor histórico fuera inválido.

## Cambio

`inspectSendingRecoveryEvidenceWithCount886` ahora aplica `rejectMalformedSignedHistoricalIdentity883` y `rejectDuplicateSignedNonce884` **dentro de su misma transacción SQLite de lectura**, antes de clasificar reservas. La interfaz pública, las transiciones de estados y el código de emisión RPC no cambian. La inspección sigue siendo de solo lectura y falla cerrada.

## Regresiones

- `TestRecoveryPreflight887RejectsResolvedNonceCollision`: dos claims históricos resueltos con mismo emisor/chain/nonce y hashes distintos, sin claims `sending`. Se rechaza el inventario y el preflight; el contador de salida permanece intacto.
- `TestRecoveryPreflight887RejectsMalformedResolvedSender`: emisor cero en un journal resuelto; se rechazan la inspección pública y el preflight.

## Verificación y límites

Ejecutar `bash scripts/verify-impl26-iter887.sh` con Go 1.24+ y posteriormente race. En el entorno de generación solo está disponible Go 1.23.2: las pruebas Go **no están ejecutadas**. Estas comprobaciones no prueban por sí mismas la seguridad de RPC ambiguo, crash/restart ni E2E blockchain.
