# SCAVIUM Faucet Impl26 - Corte 3018


## Corte 3018 - iteraciones 3016 a 3018 (26 noviembre 2026)
- Iter3016: en `AuditConfirmedCanonicalPage2939`, una respuesta RPC con TxHash distinto del solicitado se clasifica `rpc_unavailable`, no `changed_receipt`; el cursor no avanza y no se generan alertas falsas.
- Iter3017: respuesta contradictoria `(receipt != nil, ethereum.NotFound)` se clasifica `rpc_unavailable`; se conserva el cursor.
- Iter3018: regresion de `ethereum.NotFound` sin recibo; permanece `missing_receipt` con alerta durable.
- Evidencia: `go test -count=3` sobre los tests nuevos y regresiones focalizadas PASS; `go vet` SQLite PASS; `scripts/verify-impl26-iter3014-acceptance.sh` 5/5 PASS.
- Limitaciones: suite SQLite integral y 46 contratos E2E NO certificados. Sin pruebas sobre nodo EVM externo. No se considera cerrado PX1.3/PX6.1.
- Base aplicada 2822; incremental acumulativo 2823-3018, NO APLICAR. Estimacion historica 82%/18%, no recalibrada.
- Siguiente: priorizar PX1.3 snapshots historicos y PX6.1 aceptacion integral, certificacion E2E y finality/reorg en nodo controlado, con autorizacion antes de pruebas reales con fondos.
