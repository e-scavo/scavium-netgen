# Implementación 26 — Corte 2803


## Corte 2803 — iteraciones 2801–2803
Base aplicada 2611; ZIP acumulativo 2611–2803, NO APLICAR todavía.
- 2801: prueba integrada de reserva histórica v0, observación durable y reorg entre observación y commit; rechazo sin confirmar.
- 2802: cierre/reapertura SQLite y rechazo de recibo canónico con status reverted; conserva journal y reserva.
- 2803: recibo nuevo canónico exitoso confirma una sola vez; versión histórica permanece 0 y no se llama SendTransaction.
- Durante la primera ejecución se detectó que la prueba conservaba un fence de reconciliación al reiniciar; se corrigió liberándolo explícitamente.
- Pruebas focalizadas `TestLegacy(2801|2797)` x3 PASS; `go vet` SQLite PASS. No se ejecutaron pruebas E2E blockchain real ni suites completas. No hay cambios de producción en este corte.
- Avance histórico sin recalibrar: 82% implementado / 18% pendiente, 0/46 E2E. Pendientes: cierre transversal finality/reorg, contrato reservas v0, ACK externo real, PX1.1/PX1.2/PX1.3/PX6.1. Próxima tarea: completar bloques funcionales de producción, no reiterar solamente regresiones.
