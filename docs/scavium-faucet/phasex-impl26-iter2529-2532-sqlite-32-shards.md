# Iter2529–2532 — SQLite offline: 32/32 shards PASS

Base aplicada: 2404; overlay acumulativo anterior 2528. Go 1.23.2, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local.

- Iter2529: shards 8–9 PASS (86 tests).
- Iter2530: shards 10–16 PASS (301 tests).
- Iter2531: shards 17–23 PASS (314 tests).
- Iter2532: shards 24–31 PASS (359 tests); la ejecución 24–31 fue interrumpida por timeout externo después del shard 30; shard 31 fue ejecutado por separado y PASS.
- Shards 0–4: reejecutados en iter2532 sobre inventario 1405 y PASS (225 tests); shards 5–7: PASS en corte 2528 (120 tests).
- Inventario común: 1405 tests, SHA-256 `9e7063690112a32d5cc6ef09c0394708bbde47d4003e084c95c07958f78757f3`. Los 32 shards cubren 1405 tests sin solapamiento por asignación hash.
- Regresión `-race` focalizada `TestPinnedContinuity2526|TestRenewingBatch352SurvivesSlowReceipt`: PASS (5.573s).

**Límites:** las ejecuciones fueron separadas, no equivalen a una única suite integrada; la cobertura `-race` es focalizada; PX6.1 y los 46 contratos no están formalmente certificados. No se ejecutaron pruebas reales de blockchain/Wallet/fondos. No hubo cambios de código de producción en este corte.

**Pendiente:** `go test` SQLite sin sharding, `-race` ampliado, fencing RPC/journal/ACK multiproceso, interrupciones internas de SQLite Commit, PX1.1/PX1.2/PX1.3/PX6.1, finality/reorg y E2E autorizada.
