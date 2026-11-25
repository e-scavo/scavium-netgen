# Iteraciones 2582-2583 — protección persistente de versión

Base: incremental acumulativo 2581 desde 2404.

## Cambios
- Migración 021: trigger SQLite `requests_signed_reservation_version_immutable_2582`, prohíbe cambiar 0 a 1 o 1 a 0 después de INSERT.
- El ejecutor de migraciones incorpora `-- migration:single-statement` para admitir cuerpos de trigger con punto y coma, sin cambiar el procesamiento de migraciones históricas.
- Pruebas de escritura directa, persistencia, reapertura, migración registrada y actualizaciones ajenas a la versión.

## Verificaciones
- `go test .../sqlite -run 'TestReservationVersion258|TestPrepareSigned2581' -count=2`: PASS.
- `go test .../sqlite -run 'TestReservationVersion|TestPrepare|TestAck|TestSigned' -count=1`: PASS.
- `go test -race .../sqlite -run 'TestReservationVersion258|TestPrepareSigned2581' -count=1`: PASS.
- `go vet .../sqlite`: PASS.
- No se ejecutaron pruebas integrales SQLite ni blockchain/Wallet/fondos reales.

## Pendientes
- Definir tratamiento seguro de reservas versión 0, auditar modificaciones posteriores de campos económicos, completar RPC->journal->ACK multiproceso, crash interno de Commit, finality/reorg y PX1.1/PX1.2/PX1.3/PX6.1; 0/46 contratos E2E certificados.
- Mantener 82% implementado / 18% pendiente hasta cierre medible. No aplicar todavía.
