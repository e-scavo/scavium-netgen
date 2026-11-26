# SCAVIUM Faucet — Impl26, continuidad 2870

- **Base aplicada:** 2822. El incremental 2823–2870 es diferencial acumulativo desde 2822, no debe aplicarse todavía.
- **Hito 2869:** salidas directas de reservas unsigned verifican UTF-8 de metadatos TEXT en la misma transacción que las validaciones de evidencia, antes de liberar o fallar. El rechazo mantiene `sending`.
- **Hito 2870:** prueba positiva de Unicode legítimo y corrección de error de aridad de `Scan` detectado durante las iteraciones.
- **Pruebas ejecutadas:** `TestSendingExit(2867|2868|2869|2870)` PASS 3 repeticiones, `go vet` SQLite PASS; Go 1.23.2 y dependencias offline.
- **No ejecutado:** suite integral SQLite ni E2E blockchain/ACK; se reservan para validación del usuario tras un corte funcional suficiente.
- **Estado:** SQLite 32/32 grupos con PASS históricos por lotes; global 82% implementado / 18% pendiente (estimación histórica no recalibrada); E2E 0/46.
- **Próxima tarea:** cerrar transiciones de reservas históricas v0 y finality/reorg transversal, contratos PX1.1/PX1.2/PX1.3/PX6.1 y ACK externo. Evitar convertir cada validación puntual en un supuesto cierre funcional.
