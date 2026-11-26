# SCAVIUM Faucet — Implementación 26 — continuidad 2919

- Base aplicada por usuario: **2822**. Diferencial acumulativo no aplicado: **2823–2919**. No solicitar aplicación todavía.
- Cambios 2917–2919: cierre transaccional del marcador `broadcast_inflight` tanto en `EndSignedBroadcast` (trigger de reinserción después del borrado) como en `BeginSignedBroadcast` (trigger de eliminación después de la inserción). Los errores preservan el rollback y evitan liberar/adquirir incorrectamente la autoridad RPC.
- Nuevas regresiones: `broadcast_end_trigger_iter2917_test.go` y `broadcast_begin_trigger_iter2919_test.go`; pruebas focalizadas PASS x3; `go vet` SQLite PASS.
- Conservar auditoría estática de forma append-only; ZIP acumulativo debe incluir todas las intervenciones desde 2823 sobre la base 2822.
- Pendientes prioritarios: cierre transversal de recuperación firmada multiproceso + finality/reorg/ACK; PX6.1 integral; PX1.3 evidencia histórica; RPC externo y 46 certificaciones E2E. Estimación histórica 82%/18% sin recalibrar.
- Mantener pruebas focalizadas offline durante el desarrollo y reservar la suite integral SQLite y pruebas reales de red para el entorno del usuario cuando corresponda.
