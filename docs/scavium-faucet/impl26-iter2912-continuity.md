# SCAVIUM Faucet Impl26 — continuidad iter2912

- Base aplicada: **2822**. Incremental acumulativo no aplicado: **2823–2912**.
- 2911: revalidación de `broadcast_inflight` después de actualizar el fence en `AcquireReconciliationFence`, con rollback ante trigger adversarial.
- 2912: mismo contrato en `RenewReconciliationFence`, con prueba de reversión y renovación posterior.
- Regresiones focalizadas PASS en tres repeticiones y `go vet` SQLite PASS. Suite completa y `-race` no ejecutadas en este corte.
- Pendientes: cierre transversal recuperación multiproceso/finality/reorg/ACK externo, PX1.3 snapshots históricos, PX6.1 integral, RPC real y 46 E2E. Avance histórico 82%/18% sin recalibrar.
- **No aplicar aún.** Próxima prioridad: verificar escenarios de crash real entre adquisición, renovación, envío y recuperación, y completar los contratos funcionales restantes.
