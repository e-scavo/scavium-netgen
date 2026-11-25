# Implementacion 26 - iteraciones 2570-2571

Base: incremental acumulativo 2569 (sin aplicar).

## Hallazgo real

La ejecucion focalizada de `TestAck(2437|2441|2507|2508)` produjo fallos en TestAck2507 y TestAck2508 porque el helper historico `makeSentClaim624` enviaba destinatario e importe incompatibles con `testClaim`. La ejecucion ampliada `Test(Ack|Watcher)` detecto ademas TestAckRecordsTransactionRow por la misma causa. Las validaciones de produccion 2567-2569 rechazaron correctamente esos datos.

## Correccion

Se actualizaron exclusivamente los fixtures de `watcher_integrity_iter624_test.go` y `store_test.go` para representar el destinatario y monto reservados. No se debilito la validacion durable.

## Evidencia

- `go test ./cmd/scavium-faucet/internal/store/sqlite -run 'Test(Ack|Watcher)' -count=2 -timeout 100s`: PASS (12.883 s).
- `go test -race ./cmd/scavium-faucet/internal/store/sqlite -run 'TestAck(2507|2508|RecordsTransactionRow)' -count=1 -timeout 40s`: PASS (1.788 s).
- Go 1.23.2; GOMODCACHE=/mnt/data/impl26-offline-cache, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local.
- Suite SQLite integral diferida por acuerdo; pruebas blockchain/wallet/fondos no ejecutadas.

## Estado y siguiente tarea

Sin cambio de produccion en este corte. Progreso historico 82%/18%; 0/46 contratos E2E certificados. Continuar con fallas reales de RPC -> journal -> ACK entre procesos, puntos internos de SQLite Commit, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1. No solicitar aplicacion aun.
