# SCAVIUM Faucet — continuidad iter2879

- Base aplicada: 2822. Incremental acumulativo pendiente: 2823–2879. No aplicar aún.
- Iter2877–2879: `ReleaseUnsentClaim` verifica dentro de la misma transacción la persistencia del estado `queued`, `updated_at`, ausencia de evidencia firmada y conservación de `reason`, `retry_count`, `next_attempt_at` antes del commit. Tests de triggers adversariales y camino positivo PASS, 3 repeticiones; go vet SQLite PASS.
- No se ejecutaron suites completas ni E2E externos; estimación histórica 82% implementado, 18% pendiente, 0/46 E2E.
- Próximo foco: reservas históricas v0 completas, finality/reorg transversal, PX1.1/PX1.2/PX1.3/PX6.1, RPC y ACK externos. Evitar microvalidaciones aisladas; priorizar cierre funcional.
