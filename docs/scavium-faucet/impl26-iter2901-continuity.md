# SCAVIUM Faucet Impl26 — continuidad iter2901

- Base aplicada: 2822; ZIP diferencial acumulativo: 2823–2901. NO aplicar todavía.
- Iter2899: recibo reverted, aunque sea canónico y maduro, no resuelve el intento v0.
- Iter2900: ChainID equivocado impide reconciliación.
- Iter2901: hash del recibo distinto al hash firmado impide atribución.
- Escenario integrado con reaperturas SQLite y ACK bajo fence; `go test -count=3` focalizado PASS.
- No hubo modificación de producción ni certificación RPC real.
- Pendiente: cierre transversal finality/reorg/ACK real; PX1.1/1.2/1.3, PX6.1; E2E 0/46.
- Estimación histórica 82% implementado / 18% pendiente, no recalibrada.
