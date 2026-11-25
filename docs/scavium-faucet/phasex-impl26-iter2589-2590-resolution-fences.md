# Iteraciones 2589–2590 — resolución durable

## Corte 2590 — journal firmado: resolución irreversible y no vacía
- Iter2589: migración 026 impide borrar o cambiar `resolved_at` de un intento ya resuelto para reservas versión 1; permite repetir exactamente el valor previo y conserva versión 0.
- Iter2590: migración 027 impide resolver un intento versión 1 con cadena vacía, espacios o datos no TEXT. `NULL` sigue representando intento pendiente.
- Pruebas: `TestSignedResolution2589MonotonicAcrossRestart` y `TestSignedResolution2590RejectsEmptyMarker`.
- `go test .../sqlite -run 'TestSignedResolution2589|TestSignedResolution2590|TestSignedJournal2586|TestSignedEconomic258|TestReservationVersion258|TestPrepareSigned|TestAck' -count=2 -timeout 120s`: PASS.
- Una ejecución ampliada `-race` no produjo resultado final dentro del tiempo disponible: NO se declara PASS. `go vet` no fue certificado en esta entrega.
- Limitaciones: sin suite SQLite integral ni pruebas blockchain/Wallet/fondos; no certificado RPC→journal→ACK multiproceso ni puntos internos de Commit. Versión 0 histórica pendiente. Estimación 82%/18%, 0/46 E2E; no aplicar todavía.
