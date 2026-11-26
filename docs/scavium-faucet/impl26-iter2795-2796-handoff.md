# Iteraciones 2795-2796

Base aplicada: 2611. Incremental acumulativo: 2796, no aplicar.

2795: compatibilidad version 0, journal firmado durable y rechazo de replay tras reinicio SQLite.

2796: exclusividad global de journal version 0 contra otro reclamo version 1 tras reinicio.

Pruebas: `go test ./cmd/scavium-faucet/internal/store/sqlite -run "TestLegacyReservation279[56]|TestPrepareSigned2626|TestPrepareSigned2581" -count=3 -timeout 120s` PASS; `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS.

No se modifico produccion. Resta certificacion de reconciliacion legacy, finality/reorg y E2E. Estimacion 82/18, E2E 0/46.
