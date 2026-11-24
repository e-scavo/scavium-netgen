# SCAVIUM Faucet — Impl26 — WIP 2250

Base aplicada: 2242. ZIP diferencial acumulativo: 2243–2250. NO APLICAR.

2249: timestamp persistido de observación debe ser exactamente el generado por la invocación (no sólo parseable). 2250: cada INSERT genera exactamente una fila durable, impidiendo evidencia duplicada por triggers. Ambas condiciones se validan dentro de la transacción y fallan con rollback.

Tests focalizados normales PASS (incluye timestamp alterado, offset equivalente y observación duplicada). Race focalizado PASS antes de agregar caso de offset equivalente; suite global no ejecutada. No se ejecutaron pruebas blockchain/Wallet.

Próximo: recuperación X.7 multiproceso y crash/SIGKILL, signed journal/Ack, no doble payout; después finality/reorg, paridad de stores y testigos X.1–X.7. Auditoría acumulativa preservada append-only. Estimación histórica 82%/18%, no certificación.
