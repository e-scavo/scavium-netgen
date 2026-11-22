# PhaseX impl26 — iteraciones 1953–1955: regresiones de journal firmado

## Diagnóstico reproducido

La suite integral SQLite rechazaba entradas legítimas con `invalid signed attempt preparation chronology` tras el endurecimiento de `validateStoredSignedAttempt` (iter1846). `SignedTransactionAttempt` y `validateSentSignedPayloads661` invocaban el validador sin hidratar `PreparedAt` desde `signed_transaction_attempts`, por lo que el campo tenía valor cero. El lector de inventario sí lo hidrataba. Los logs de Go normal y race tenían el mismo patrón.

## 1953 — Lectura directa

`SignedTransactionAttempt` selecciona y comprueba la clase SQLite de `prepared_at`, interpreta RFC3339Nano y pasa la fecha real al validador. Se conserva el rechazo de evidencia ausente, corrupta o anterior a 2000.

## 1954 — Validación watcher/terminal

`validateSentSignedPayloads661` recupera y verifica `prepared_at` antes de validar la firma. No se desactiva ninguna validación criptográfica, cronológica, de nonce o hash.

## 1955 — Regresión de cronología y pruebas

Se agrega `TestSignedReader1953PreparedChronologyParity`, que compara el inventario y la consulta directa y exige rechazo de una preparación anterior a 2000. Se actualiza `TestSendingRecoveryEvidenceResolutionBeforePreparation121` para exigir el diagnóstico específico de `resolution chronology` que ya devuelve la validación Go (no la etiqueta antigua `resolution timestamp`).

## Validaciones de esta entrega

PASS: conjunto focalizado de tests que fallaron en los logs (incluidos Watcher 630/639/648/651/663/666, Lookup654, Snapshot882, DurableFailClosedAndAck y ResolutionBeforePreparation121); PASS con `-race` para ese conjunto; PASS nueva regresión. La suite SQLite completa fue intentada pero no concluyó dentro del tiempo disponible: no se certifica `go test ./...` ni `go test -race ./...`.

## Próxima validación requerida en el repositorio del usuario

```bash
go test -count=1 -timeout=900s ./...
go test -race -count=1 -timeout=900s ./...
```

Este ZIP es **diferencial sobre la base 1952 ya aplicada**, no una base independiente.
