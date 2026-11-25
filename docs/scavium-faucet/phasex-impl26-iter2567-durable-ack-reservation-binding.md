# SCAVIUM Faucet — Implementación 26 — Iteración 2567

## Hito funcional

Se agregó validación de destinatario, token, importe y decimales provistos por un ACK directo contra los datos originales de `requests`, dentro de la misma transacción SQLite. Los metadatos omitidos por adaptadores históricos continúan siendo opcionales; los valores explícitos contradictorios fallan antes de mutar la reserva.

## Archivos de producción y prueba

- `cmd/scavium-faucet/internal/store/sqlite/store.go`
- `cmd/scavium-faucet/internal/store/sqlite/ack_reservation_binding_iter2567_test.go`

## Evidencia ejecutada

- `go test ... -run 'TestAck256(5|7)' -count=2 -timeout 90s`: PASS.
- `go test ... -run 'TestAck(2565|2567|2301|2423)|TestSignedPrepare246' -count=1 -timeout 120s`: PASS.
- `go test -race ... -run 'TestAck256(5|7)' -count=2 -timeout 120s`: PASS.
- `go vet ./cmd/scavium-faucet/internal/store/sqlite`: PASS.

Entorno: Go 1.23.2, dependencias offline, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local.

## Límites y pendientes

No se ejecutó la suite SQLite integral ni pruebas reales de blockchain, Wallet o fondos. Falta cerrar RPC→journal→ACK multiproceso, puntos internos de Commit, finalidad/reorg, PX1.1/PX1.2/PX1.3/PX6.1 y los 46 contratos E2E. Estimación histórica 82 % implementado / 18 % pendiente; certificación formal 0/46. No aplicar todavía este acumulativo; continuar iterando.
