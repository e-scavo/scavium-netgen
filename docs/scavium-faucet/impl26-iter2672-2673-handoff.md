# SCAVIUM Faucet Impl26 - iteraciones 2672-2673

Base: ZIP acumulativo 2405-2671. Entrega: 2405-2673.

## 2672 - Interrupcion posterior a aceptacion RPC simulada

Nueva prueba `sender_accepted_kill_iter2672_test.go`: el emisor real EthSender escribe un intento firmado en SQLite y entra en un RPC simulado que registra la aceptacion y se bloquea. El padre mata el proceso con SIGKILL. Tras reapertura independiente, el hash del journal coincide con el aceptado. RPC sin recibo canonico no autoriza ACK; evidencia canonica resuelve una vez sin retransmitir. No se utiliza nodo blockchain real.

## 2673 - Regresiones de compatibilidad

Las pruebas historicas `sender_sigkill_broadcast_iter2458_test.go` y `sender_ack_cancellation_iter2471_test.go` fallaban con el contrato economico actual del journal: sus fixtures guardaban reservas sin TokenType y con destinatario distinto del firmado. Se actualizaron exclusivamente los fixtures a reservas nativas consistentes, preservando sus aserciones de recuperacion. No se modifico codigo de produccion.

## Evidencia

- `go test ./cmd/scavium-faucet/internal/store/sqlite -run 'TestSender(2672|2458|2471)' -count=2 -timeout 120s`: PASS.
- `go vet ./cmd/scavium-faucet/internal/store/sqlite`: PASS.
- Go 1.23.2, GOMODCACHE offline, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local.
- No se ejecutaron suites generales.

## Pendientes

Integracion con nodo RPC real, fencing atomico durante Send, version 0 integral, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1, 46 contratos E2E sin certificar. Estimacion historica 82% implementado, 18% pendiente. No aplicar todavia.
