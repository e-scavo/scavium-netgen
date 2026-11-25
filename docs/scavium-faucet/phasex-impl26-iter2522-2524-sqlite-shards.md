# Iter2522–2524 — SQLite sharding and verified regression

- Base aplicada por usuario: 2404. ZIP incremental acumulativo anterior: 2521.
- Nuevo verificador `scripts/verify-impl26-iter2522-sqlite-shards.py`: descubre `Test*` en SQLite y asigna por SHA-256 de nombre a 32 shards; ejecución offline con deadline, evidencia JSON y parada ante FAIL. La ejecución parcial nunca se presenta como suite integral PASS.
- Ejecución 2522: shards 0 y 1 PASS, 48+53=101 tests.
- Ejecución 2523: shards 2, 3 y 4 PASS, 50+29+44=123 tests. Total 224 tests PASS en cinco shards.
- Shard 5 FAIL dos veces, siempre `TestRenewingBatch352SurvivesSlowReceipt` (reconciliación de receipt de 4 segundos, TTL 3 segundos): `inspect claim "rpc-inspection-235": reconciliation writer lost its fence`.
- Reproducción aislada `go test -count=1 -timeout 35s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRenewingBatch352SurvivesSlowReceipt$'` FAIL con mismo error.
- Hipótesis técnica NO resuelta: `pinnedRecoveryToken2228` compara la expiración previamente observada al reingresar luego de RPC lento; el heartbeat puede haber renovado en SQLite mientras tanto, pero el callback de token no fue consultado durante la espera. No eliminar esta protección sin demostrar ausencia de resurrección tras pérdida de autoridad y mantener las regresiones 2416/2417/2228/2232/2409. No se hizo un parche inseguro.
- Evidencias: `docs/scavium-faucet/evidence/iter2522/` con logs parciales. El shard 5 bloquea la certificación SQLite y PX6.1.
- No hubo modificaciones de producción en este corte; se identificó y reprodujo un fallo de integración que requiere solución de fencing demostrable.
- Estado: 42 testigos offline de contrato ejecutados anteriormente, 0/46 contratos formalmente E2E certificados; estimación histórica 82% / 18%, no recalibrada.
- Pendientes: resolver falla de lease con continuidad de heartbeat verificable, luego reejecutar shard 5 y restantes 6–31; PX1.3 baseline verificable; PX1.1/PX1.2 semánticos; PX6.1 integral; fencing RPC/journal/ACK, crash dentro de Commit, reorg/finality y E2E autorizado.
- No ejecutar blockchain real, Wallet ni fondos. Go 1.23.2 con cache offline de 166 módulos (`scavium-go123-dependencies-impl26-v2.zip`), `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOSUMDB=off`.
