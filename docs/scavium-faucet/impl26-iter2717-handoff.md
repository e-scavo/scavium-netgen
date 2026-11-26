# Iteraciones 2716-2717


## Corte 2717 - 2026-11-25 - iteraciones internas 2716-2717
Base aplicada: 2611. Este corte es acumulativo y NO debe aplicarse todavia.
2716 PRODUCCION: ReleaseVerifiedBroadcastBarrier2705 revalida en la misma transaccion SQLite el marcador broadcast_inflight, sus tipos de almacenamiento y la identidad exacta del claim y hash, antes de eliminarlo.
2717 TEST: regresion multiproceso SIGKILL: un claim_id convertido a BLOB en el marcador no permite liberar la barrera; al restaurarlo se conserva la recuperacion normal.
Pruebas focalizadas TestBroadcast(2713|2705|2706|2712|2710|2709) count=4 PASS; go vet SQLite PASS. No se ejecutaron suites generales ni blockchain real.
Pendientes: SIGKILL -> reconciliacion canonica -> ACK durable sin rebroadcast, reservas version 0, finality/reorg, PX1.1 PX1.2 PX1.3 PX6.1, certificacion E2E 0/46. Estimacion historica 82%/18%, sin recalibracion.
Siguiente tarea: integrar reconciliador con traspaso de barrera y ACK durable, probar interrupciones antes y despues del commit y duplicados; no autorizar retransmision por ausencia de recibo.
