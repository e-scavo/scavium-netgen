# SCAVIUM Faucet — Implementación 26 — corte 2297

Base aplicada inmutable: 2242. ZIP acumulativo: 2243–2297. NO APLICAR.

## Implementado y probado
- 2295: rollback de Ack si falla la transición a sent tras crash previo SIGKILL.
- 2296: rollback de Ack si falla la inserción de la transacción.
- 2297: rollback de Ack si falla la resolución del journal firmado.
- Tres casos de prueba con triggers RAISE(ABORT), reapertura SQLite, un único Ack legítimo y rechazo/no duplicación al reintentar.
- Tests focalizados y regresiones seleccionadas 2289–2294 con -race: PASS.
- Sin modificaciones productivas en 2295–2297; no extrapolar los fallos SQL inyectados a SIGKILL dentro de la instrucción.

## Próxima tarea 2298
Instrumentar SIGKILL real exactamente en los límites entre prepare journal, transición sending, persistencia de transacción y resolución de Ack, con dos procesos, reapertura y conteos de evidencia. Corregir cualquier defecto reproducido. Seguir con paridad SQLite/in-memory, finality/reorg, benchmarking snapshots y aceptación X.1–X.7. Blockchain/Wallet real E2E diferido.

## Estado
82% completado / 18% pendiente (estimación histórica no certificada). Mantener implementación 26, audit append-only y ZIP diferencial solo de archivos intervenidos frente a 2242.
