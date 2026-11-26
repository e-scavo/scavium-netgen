# Implementación 26 — corte 2812


## Corte 2812 — regresiones historicas SQLite (2811–2812)
Base aplicada: 2611. Incremental acumulativo 2611→2812, NO APLICAR todavía.
Cuatro fallos heredados de shard 1 corregidos sin modificar triggers de producción: TestFencedBatchRejectsMissingJournal339 ahora crea reserva sending huérfana legítima sin borrar journal inmutable; TestSendingRecoveryEvidenceReadOnly114 y TestDequeueReplayBarrierSurvivesReopen151 insertan journal unresolved y lo resuelven mediante UPDATE permitido; TestSender947PhysicalCrashCompetingSuccessors prepara una reserva native coherente y libera barrera durable tras SIGKILL mediante evidencia canónica estricta antes de reconciliar.
Validación real: cuatro regresiones PASS x3; las mismas PASS -race x1; go vet SQLite PASS. Suite SQLite completa intentada pero excedió timeout de ejecución; no declararla PASS. No cambios de producción en este corte.
Estimación histórica 82% implementado / 18% pendiente; E2E reales 0/46. Pendientes: suite SQLite global por shards, cierre PX1.1/PX1.2/PX1.3/PX6.1, finality/reorg transversal, reservas v0 integral y E2E blockchain real. Próxima tarea: ejecutar shards SQLite con logs y reparar defectos concretos; ampliar aceptación funcional PX6.1.
