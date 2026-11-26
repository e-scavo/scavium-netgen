# SCAVIUM Faucet Impl26 — handoff 2712


## Corte 2712 — correccion de regresion y SIGKILL multiproceso (2026-11-25)
- 2711: se detecto FAIL real en TestBroadcast2705FinalizedRecoveryReleasePreservesJournal al ejecutar junto con 2710. Close() rechaza correctamente el cierre con RPC activo. Se corrigio la simulacion de crash en el test, sin cambiar produccion.
- 2712: nuevo test multiproceso Linux: proceso hijo mantiene flock y barrera SQLite, proceso padre verifica exclusion; SIGKILL libera flock, pero preserva barrera durable y no habilita reconciliacion sin evidencia.
- Evidencia: go test sqlite -run 'TestBroadcast(2705|2710|2712)' -count=3 PASS. No se realizaron suites generales.
- Base aplicada por el usuario: 2611. Corte acumulado: 2712. No aplicar todavia.
- Pendientes: conectar recuperacion SIGKILL a evidencia blockchain -> reconciliacion -> ACK exactamente una vez; reservas historicas v0; finality/reorg; PX1.1, PX1.2, PX1.3, PX6.1; 0/46 E2E certificados. Avance historico 82/18 sin recalibrar.
