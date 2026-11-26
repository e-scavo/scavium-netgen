# SCAVIUM Faucet — Impl26 corte 2856

Base aplicada por usuario: 2822. Entrega acumulativa diferencial 2823–2856. No aplicar todavía.

## Cambios de producción
- Endurecimiento de validación de `claimID` en tres entradas de inspección/resolución RPC: rechazar espacios al principio/final, sin normalización silenciosa. Ver `reconciliation_confirmed_rpc_iter313.go`, `sending_rpc_inspection_iter235.go`.
- Nueva prueba de regresión `reconciliation_claim_id_iter2856_test.go`.

## Evidencia
- `go test -count=2 -timeout 120s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery2856RejectsWhitespaceClaimBeforeRPC$'`: PASS.
- Suite focalizada recovery + reservas legacy: PASS.
- `go vet ./cmd/scavium-faucet/internal/store/sqlite`: PASS.
- Histórico corte 2855: 32/32 grupos SQLite PASS por lotes, no monolítico.

## Pendientes
- Reservas históricas v0, finality/reorg integral, PX1.1/PX1.2/PX1.3/PX6.1, blockchain real y ACK externo, 46 certificaciones E2E.
- Avance histórico 82% / pendiente 18%; no recalibrar por este endurecimiento aislado.
- Mantener auditoría append-only, ZIP diferencial acumulativo sobre 2822 y pruebas integrales diferidas hasta cierre de bloques.
