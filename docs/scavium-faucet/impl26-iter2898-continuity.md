# SCAVIUM Faucet Impl26 — continuidad iter2898

- Base aplicada: 2822. ZIP diferencial acumulativo: 2823–2898; **NO aplicar todavía**.
- 2897: prueba de ACK ordinario tardío tras finality canónica histórica v0, incluida reapertura de SQLite; ninguna transacción/prueba duplicada.
- 2898: ACK ordinario bloqueado durante fence activo en todas las etapas de incertidumbre RPC, reorg y finality, con reinicios.
- Validación: pruebas focalizadas PASS (`-count=3`); `go vet` SQLite PASS. Sin suite global, RPC real ni certificación externa.
- Pendiente: cierre transversal de finality/reorg/ACK con RPC real, PX1.1/PX1.2/PX1.3/PX6.1, E2E 0/46.
- Estimación histórica: 82% implementado, 18% pendiente; no recalibrada.
