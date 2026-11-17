# PhaseX / implementación 26 / iteración 865

Base: ZIP completo 864 aplicado. Incremental 865: parche parcial exclusivamente sobre esa base.

## Hallazgo

La ruta exclusiva `DequeueOneForPayout` ya verifica la elegibilidad temporal con `time.Time`, pero la ruta legada `DequeueBatch` seleccionaba por `julianday(next_attempt_at) <= julianday(now)` y podía reservar un retry unos microsegundos antes de su vencimiento debido al redondeo a milisegundos de SQLite.

## Cambio

Validar `NextAttemptAt` con precisión de Go antes de cambiar `queued` a `sending` dentro de la misma transacción. Si se detecta selección prematura, fallar cerrado y revertir toda la reserva. Se preservan los límites de lote y el bloqueo por estado `sending` o journal irresuelto.

## Validación y pendientes

`gofmt` y `bash -n` verificados en entorno de empaquetado. Ejecutar `bash scripts/verify-impl26-iter865.sh` con Go >= 1.24; compartir salida íntegra. No se ejecutaron tests Go localmente por toolchain 1.23.2. Próximo bloque P0: auditoría adversarial integral de journal firmado, nonce, fences, recuperación tras reinicio, RPC ambiguo y reorg.
