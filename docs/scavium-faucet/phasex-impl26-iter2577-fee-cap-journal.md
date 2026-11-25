# Implementación 26 — iteración 2577

## Cambio de producción
`PrepareSignedTransaction` rechaza EIP-1559 con `GasTipCap > GasFeeCap` antes de escribir evidencia firmada en SQLite.

## Verificación
- Test nuevo `TestPrepareSigned2577RejectsImpossibleDynamicFee`: rechazo sin journal y aceptación de tarifa límite válida.
- `go test ... -run 'TestPrepareSigned257(6|7)|TestPrepareSigned2574' -count=2`: PASS.
- `go test -race ... -run 'TestPrepareSigned257(6|7)|TestPrepareSigned2574|TestPrepareSignedTransaction' -count=2`: PASS.
- `go vet ./cmd/scavium-faucet/internal/store/sqlite`: PASS.

## Estado
82% estimado, 18% pendiente, 0/46 contratos E2E certificados. No hay cierre multiproceso ni recomendación de aplicar aún. Suite SQLite integral diferida.
