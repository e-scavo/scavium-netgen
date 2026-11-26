# Impl26 iter2710 — Close RPC seguro


## Corte 2710 — Close seguro durante RPC activo
- Produccion: Store.Close rechaza el cierre si esta instancia posee el bloqueo de proceso de una difusion RPC activa. No libera flock ni cierra sql.DB en ese estado; EndSignedBroadcast debe concluir primero. Un SIGKILL libera flock por el kernel, pero conserva el marcador SQLite para recuperacion basada en evidencia.
- Regresion: TestBroadcast2710CloseCannotAbandonLiveRPC, dos conexiones SQLite, cierre rechazado, fencing concurrente bloqueado, End y cierre permitidos despues. PASS x3 junto a 2709.
- Pendiente: SIGKILL multiproceso real, recovery -> reconciliacion -> ACK sin rebroadcast, finality/reorg, reservas v0, PX1.1/1.2/1.3/6.1 y 0/46 E2E.
- Base aplicada 2611, ultimo corte 2710, entrega diferencial acumulativa. Estimacion historica 82/18 sin recalibracion. No aplicar aun.
