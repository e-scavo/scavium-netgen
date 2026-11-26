# Implementacion 26 - iteraciones 2665-2666

Base: ZIP acumulativo 2405-2664. Corte: 2666.

## Cambios de produccion
- 2665: `chain/EthSender.Send` rechaza metadatos ERC20 en pagos nativos antes de RPC/nonce/journal.
- 2666: `chain/EthSender.Send` exige claim ID canonico, sin espacios externos, como `sqlite.PrepareSignedTransaction` y el worker.

## Pruebas focalizadas ejecutadas
- `go test ./cmd/scavium-faucet/internal/chain -run 'TestSender266[56]' -count=2 -timeout 90s`: PASS.
- `go test ./cmd/scavium-faucet/internal/chain -run 'Test(Sender266[56]|Sender529|Sender530|Sender531|Live546|Journal528)' -count=3 -timeout 90s`: PASS.
- `go vet ./cmd/scavium-faucet/internal/chain`: PASS.
- Go 1.23.2, dependencias offline; no suites generales.

## Pendientes prioritarios
- Integrar emisor RPC con journal y ACK en escenario multiproceso con interrupcion durante broadcast.
- Fencing durable atomico para autorizacion de Send y prevencion de retransmision.
- Reservas historicas version 0, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1.
- Certificacion E2E 0/46. Estimacion historica 82% implementado, 18% pendiente; no recalibrada.

No indicar aplicacion aun; continuar incrementalmente desde 2666.
