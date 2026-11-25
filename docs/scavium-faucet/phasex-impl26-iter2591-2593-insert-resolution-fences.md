# Iteraciones 2591–2593 — inserción y resolución del journal

## Corte 2593 — validaciones de inserción y resolución del journal versionado
- Iter2591: migración 028 impide INSERT directo de intento firmado versión 1 con `resolved_at` preestablecido. El journal debe nacer pendiente, visible para recuperación tras crash.
- Iter2592: migración 029 impide INSERT versión 1 con `prepared_at` no TEXT, vacío, con espacios laterales o no interpretable por SQLite. La validación RFC3339Nano canónica sigue en Go.
- Iter2593: migración 030 impide UPDATE de resolución versión 1 con fecha no interpretable o espacios laterales; preserva precedencia de barreras 2589–2590 para vacíos/no TEXT.
- Test nuevo: `signed_insert_fences_iter2591_test.go`, `TestSignedInsert2591And2592AcrossReopen` y `TestSignedResolution2593RejectsMalformedNonemptyTimestamp`.
- `go test .../sqlite -run 'TestSignedInsert2591|TestSignedResolution2593|TestSignedResolution2589|TestSignedResolution2590|TestSignedJournal2586|TestSignedEconomic258|TestReservationVersion258|TestPrepareSigned|TestAck' -count=2 -timeout 120s`: PASS.
- `go test -race .../sqlite -run 'TestSignedInsert2591|TestSignedResolution2593|TestSignedResolution2589|TestSignedResolution2590' -count=2 -timeout 90s`: PASS. `go vet .../sqlite`: PASS.
- Alcance: estas son barreras de integridad SQL para versión 1; no constituyen certificación RPC→journal→ACK multiproceso ni interrupción interna de SQLite Commit. Históricos versión 0 no se modifican. Sin suite SQLite integral ni blockchain/Wallet/fondos. 82%/18%, 0/46 E2E; NO aplicar todavía.
