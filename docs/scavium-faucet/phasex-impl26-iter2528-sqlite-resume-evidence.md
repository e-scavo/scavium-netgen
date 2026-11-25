# SCAVIUM Faucet impl26 — iter2528 — SQLite reanudado

Base aplicada: 2404. Incremental acumulativo previo: 2527.

## Ejecuciones reales (Go 1.23.2; GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local)

- `go test -count=1 -timeout 45s -run ^TestRenewingBatch352SurvivesSlowReceipt$ ./cmd/scavium-faucet/internal/store/sqlite`: PASS, 4.031s.
- `verify-impl26-iter2522-sqlite-shards.py --start 5 --end 12 --timeout 100`: particiones 5, 6, 7 PASS (37+39+44 = 120 tests). La invocación fue interrumpida por timeout global antes de terminar particiones 8–11. No se declara PASS de las restantes.
- Inventario SHA256: `9e7063690112a32d5cc6ef09c0394708bbde47d4003e084c95c07958f78757f3`.

## Corte y pendientes

No se cambió código de producción en iter2528. Evidencia parcial, no certificación integral. Continuar particiones 8–31; ejecutar race de regresiones; verificar fencing RPC/journal/ACK multiproceso, commit SQLite, PX1.1–1.3 y PX6.1; 0/46 certificaciones E2E. Porcentaje histórico 82% / pendiente 18%, sin ajuste no sustentado. No ejecutar pruebas reales blockchain/Wallet/fondos. No aplicar todavía.
