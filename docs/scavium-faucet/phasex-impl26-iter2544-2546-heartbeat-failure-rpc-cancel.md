# SCAVIUM Faucet Impl26 — Iteraciones 2544–2546

Base aplicada por usuario: 2404. Incremental acumulativo anterior: 2543. Este corte agrega una prueba adversarial focalizada; no cambia código de producción.

## Hito 2544: fallo real del heartbeat durante RPC bloqueado
Archivo: `cmd/scavium-faucet/internal/store/sqlite/reconciliation_heartbeat_failfast_iter2544_test.go`.
La prueba inicia un RPC de recibo que espera cancelación, cierra la conexión SQLite tras confirmar el inicio de RPC, y verifica cancelación del RPC, error de renovación y ausencia de broadcast. El cierre impide release durable; el test no lo confunde con cleanup exitoso.

## Hito 2545: regresión y detector de carreras
- `go test -count=1 -timeout 25s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestRenewingBatch2544HeartbeatFailureCancelsBlockedRPC|TestRenewingBatch352SurvivesSlowReceipt|TestPinnedContinuity2540'` => PASS.
- `go test -race -count=2 -timeout 50s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestRenewingBatch2544HeartbeatFailureCancelsBlockedRPC|TestRenewingBatch353CancelsBlockedReceiptAndReleases|TestPinnedContinuity2541'` => PASS.
- `go vet ./cmd/scavium-faucet/internal/store/sqlite` => PASS.
- Entorno: Go 1.23.2; GOPROXY=off; GOSUMDB=off; GOTOOLCHAIN=local; GOMODCACHE=/mnt/data/impl26-offline-cache.

## Hito 2546: consolidación
La nueva prueba acredita cancelación ante error de renovación; NO inyecta una renovación tardía que devuelva éxito después del vencimiento y NO demuestra cierre formal de RPC/journal/ACK ni 46 contratos. No se ejecutó SQLite integral (diferida para el servidor del usuario), blockchain/Wallet/fondos ni suite global.

Estado estimado conservador: 82% implementado / 18% pendiente; 0/46 certificados formalmente E2E. Próximos: prueba determinista de renovación tardía, integración multiproceso RPC/journal/ACK, puntos internos de Commit, finalidad/reorg y PX1.1/1.2/1.3/6.1. No aplicar aún: seguir acumulando hasta cierre funcional mayor.
