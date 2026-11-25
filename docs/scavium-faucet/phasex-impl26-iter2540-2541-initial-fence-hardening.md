# SCAVIUM Faucet Impl26 — Iteraciones 2540–2541

Base: 2404 + incremental acumulativo 2538. No se ejecutó SQLite integral por acuerdo con el usuario.

## Corrección de producción

`pinnedRecoveryToken2525` ahora rechaza desde su creación un token inicial con propietario vacío, generación no positiva o vencimiento inexistente/pasado, incluso si una función de continuidad informa `true`. La evidencia posterior de heartbeat no puede legitimar retrospectivamente autoridad inválida. Se preservan las renovaciones continuas legítimas y el latch irreversible.

## Pruebas reales

- `go test ./cmd/scavium-faucet/internal/store/sqlite -run 'TestPinnedContinuity(2526|2540)' -count=1 -timeout 90s`: PASS.
- `go test ... -run 'TestRenewingBatch35(2|3)|TestPinnedContinuity(2526|2540)' -count=1 -timeout 90s`: PASS.
- `go test ... -run 'TestPinnedContinuity(2526|2540|2541)|TestRenewingBatch35(2|3)' -count=2 -timeout 90s`: PASS.
- `go vet ./cmd/scavium-faucet/internal/store/sqlite`: PASS.

Go 1.23.2, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local, GOMODCACHE=/mnt/data/impl26-offline-cache.

## Pendientes

Cierre integral RPC/journal/ACK multiproceso; interrupciones dentro de SQLite Commit; aceptación semántica PX1.1/PX1.2/PX1.3/PX6.1; finality/reorg; certificación 46 contratos. Suite SQLite integral diferida al servidor del usuario. Pruebas reales de blockchain/wallet/fondos suspendidas. 82% estimado implementado, 18% restante; 0/46 E2E certificados. No aplicar todavía.
