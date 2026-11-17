# Implementación 26 — iteración 869 — integridad de cola legacy

Base: ZIP completo 864 + acumulativo 868. Este corte continúa sin cambiar la implementación 26.

La reserva legacy `DequeueBatch` ya validaba decodificación, destinatario y precisión del reintento. La revisión 869 agrega validación de ID canónico, importe estrictamente positivo, contador de reintentos no negativo y cronología updated_at >= created_at para **todas** las solicitudes en cola, incluidas las diferidas. Un registro inválido aborta la transacción sin pasar otra solicitud a `sending`.

Prueba `TestLegacyDequeue869RejectsCorruptQueuedEvidence`: importe cero/negativo, retry negativo e ID no canónico. Script `scripts/verify-impl26-iter869.sh`: regresiones repetidas, vet, suite completa y race.

Validación local: `gofmt`, `bash -n` e integridad del ZIP; suites Go 1.24+ pendientes de ejecución por el usuario. E2E real de blockchain diferido. El bloque P0 completo (journal, nonce, fencing, crash/restart, reorg, doble payout) sigue abierto. No aplicar en producción.
