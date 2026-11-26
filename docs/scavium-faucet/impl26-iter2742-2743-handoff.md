# SCAVIUM Faucet Impl26 - Handoff 2743


## Corte 2743 - Iteraciones 2742 y 2743 (2026-11-26)

**Base aplicada por el usuario:** 2611. **Ultimo ZIP acumulativo no aplicado:** 2743. No solicitar aplicacion aun.

- 2742: `ReleaseVerifiedBroadcastBarrier2705` comprueba `ChainID` frente al `chain_id` del intento firmado cuando el lector RPC ofrece `ChainID(context.Context) (*big.Int,error)`. Una red distinta, un error o un valor nulo conservan `broadcast_inflight`.
- 2743: segunda lectura de `ChainID` tras las consultas finales de recibo, altura y cabecera; protege ante failover de red durante la inspeccion. No se retransmite ni se confirma el claim.
- Nueva regresion `broadcast_chain_switch_iter2742_test.go`: rechazo de red equivocada y de cambio de red entre lecturas; recuperacion valida tras corregir la red.
- Verificaciones reales: `go test` SQLite focalizado x3 PASS; conjunto de regresiones focalizadas ampliado x2 PASS; `go vet` SQLite PASS. No se ejecutaron suites generales, race global ni E2E blockchain real.
- **Limite:** esta comprobacion es condicional. Los lectores que solo cumplen la interfaz minima de lectura no exponen ChainID y mantienen el contrato previo. No afirmar cierre de identidad de red para todos los adaptadores.
- **Pendientes prioritarios:** ACK externo de punta a punta con perdida de respuesta y recuperacion idempotente; RPC blockchain real y no retransmision; reservas historicas v0; finality/reorg; PX1.1/PX1.2/PX1.3/PX6.1; certificaciones E2E 0/46.
- **Estimacion historica sin recalibracion:** 82% implementado / 18% pendiente. Proximo trabajo: inspeccionar integracion real del ACK externo y cerrar un flujo funcional completo antes de agregar endurecimientos aislados.
