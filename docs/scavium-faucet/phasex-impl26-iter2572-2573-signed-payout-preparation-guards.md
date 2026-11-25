# SCAVIUM Faucet — Implementación 26 — Iteraciones 2572–2573

## Base
Corte acumulativo 2571 sobre base aplicada 2404. Esta entrega es acumulativa y no requiere aplicar incrementales intermedios.

## Implementación de producción
- Iter2572: `PrepareSignedTransaction` rechaza payloads firmados de creación de contrato (`To()==nil`) antes de escribir en el journal. Un despliegue no constituye pago autorizado del faucet.
- Iter2573: `PrepareSignedTransaction` rechaza payloads firmados con límite de gas cero antes de escribir en el journal.
- Se mantienen las validaciones anteriores de firma, cadena, nonce y hash.

## Pruebas reales ejecutadas (Go 1.23.2, offline)
- `go test ./cmd/scavium-faucet/internal/store/sqlite -run 'TestPrepare257[23]|TestPrepareSignedTransactionRejectsInconsistentEvidence93|TestPrepare1441|TestAck' -count=2 -timeout 120s`: PASS.
- `go test -race ./cmd/scavium-faucet/internal/store/sqlite -run 'TestPrepare257[23]|TestPrepareSignedTransactionRejectsInconsistentEvidence93|TestAckRecordsTransactionRow' -count=1 -timeout 120s`: PASS.
- `go vet ./cmd/scavium-faucet/internal/store/sqlite`: PASS.
- Suite SQLite integral diferida al servidor del usuario. No se realizaron pruebas reales de blockchain, Wallet ni fondos.

## Limitaciones
Estos guardas no sustituyen la vinculación semántica completa entre el payload nativo/ERC-20 firmado y el destinatario/importe de la reserva. Tampoco cierran RPC → journal → ACK multiproceso, interrupciones internas de Commit, finalidad/reorg ni la certificación formal de 46 contratos.

## Estado
Estimación histórica: 82% implementado, 18% pendiente, 0/46 E2E certificados. No recomendar aplicación hasta cierre funcional mayor.
