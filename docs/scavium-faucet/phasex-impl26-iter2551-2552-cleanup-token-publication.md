# SCAVIUM Faucet — iteraciones 2551–2552

## Hito 2551: publicación del token de limpieza

Se extrajo `publishRenewedCleanupToken2551` como punto único de publicación del token renovado. La función conserva el token anterior si la renovación es nula, tardía, cambia de generación o parte de una autoridad vencida. La publicación de una renovación continua válida permanece habilitada. El mutex del llamador protege la operación.

## Hito 2552: pruebas focalizadas offline

Comandos ejecutados con Go 1.23.2, `GOMODCACHE=/mnt/data/impl26-offline-cache`, `GOPROXY=off`, `GOSUMDB=off`, `GOTOOLCHAIN=local`:

- `go test -count=1 -timeout 90s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestCleanupToken2551|TestRenewingBatch2544|TestRenewalContinuity2547|TestRenewalContinuity2548|TestPinnedContinuity2526'` — PASS.
- Mismo comando con `-race` — PASS (1.683 s).
- `go vet ./cmd/scavium-faucet/internal/store/sqlite` — PASS.

No se ejecutó la suite SQLite integral por acuerdo con el usuario; se ejecutará en su servidor tras el cierre funcional. No se ejecutaron pruebas reales blockchain/Wallet/fondos. La aceptación formal E2E sigue en 0/46.

## Pendientes

Cierre multiproceso RPC/journal/ACK, interrupciones internas de Commit, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1, certificación 46 contratos. El porcentaje histórico 82%/18% no se modifica por este hito focalizado. No aplicar todavía.
