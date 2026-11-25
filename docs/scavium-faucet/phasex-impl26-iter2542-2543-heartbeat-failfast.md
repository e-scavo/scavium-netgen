# SCAVIUM Faucet — Impl26 — iteraciones 2542–2543

Base aplicada por el usuario: 2404. Acumulativo anterior: 2541.

## Cambio de producción 2542
En `reconciliation_batch_renewing_iter348.go`, si una renovación SQLite aparentemente exitosa no demuestra continuidad temporal/identidad de lease, el heartbeat ahora cancela `runCtx`, entrega error de autoridad perdida y termina inmediatamente, en lugar de esperar la siguiente comprobación del batch. La autoridad inválida sigue enclavada en `continuous=false`; los writes continúan protegidos por fencing independiente.

## Evidencia ejecutada
- Go 1.23.2, GOMODCACHE=/mnt/data/impl26-offline-cache, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local.
- `go test -count=1 -timeout 70s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestRenewingBatch(352|353)|TestPinnedContinuity(2526|2540|2541)'`: PASS (4.309s).
- Misma selección con `-race -timeout 90s`: PASS (5.830s).
- `go vet ./cmd/scavium-faucet/internal/store/sqlite`: PASS.

## Limitaciones y próximos trabajos
- No se ejecutó SQLite integral por acuerdo expreso: se difiere al servidor del usuario al cierre.
- No se ejecutaron pruebas reales blockchain/Wallet/fondos.
- Falta test adversarial determinista que inyecte renovación tardía y compruebe cancelación inmediata; no declarar certificado este comportamiento solo por regresiones.
- Cerrar RPC/journal/ACK multiproceso, interrupciones internas de Commit, finalidad/reorg, PX1.1/1.2/1.3/6.1 y certificación 46 contratos.
- Estado estimado conservador: 82% implementado / 18% pendiente; 0/46 E2E certificados.
- No aplicar aún el ZIP hasta cierre funcional mayor.
