# SCAVIUM Faucet — Impl26, iteraciones 2568–2569

Base aplicada: 2404. Acumulativo previo: 2567. Nuevo corte: 2569.

## Producción
`Store.Ack` ahora compara los metadatos de identidad de activo explícitamente presentes (`TokenSymbol`, `TokenType`, `TokenAddress`) contra la reserva original dentro de la misma transacción SQLite, además de las comparaciones ya existentes de destinatario, ID, importe y decimales. Campos vacíos/zero se interpretan como omitidos para adaptadores históricos. Una contradicción produce rollback; no cambia el estado `sending` ni inserta una transacción.

## Verificación ejecutada
- `go test -run 'TestAck256(7|8)' -count=1` PASS.
- `go test -race -run 'TestAck256(5|6|7|8)|TestAck2425CrashBeforeAndAfterCommitConverges' -count=2` PASS.
- `go test -race -run 'TestAck256(5|6|7|8|9)|TestAck2425CrashBeforeAndAfterCommitConverges' -count=2` PASS.
- `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS.
- Entorno Go 1.23.2, GOMODCACHE=/mnt/data/impl26-offline-cache, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local.

## Límites y pendientes
No se ejecutó la suite SQLite integral, reservada para el servidor del usuario. No se realizaron pruebas reales blockchain/wallet/fondos. No se certificó ningún contrato E2E adicional (0/46). Estado histórico estimado: 82 % implementado, 18 % pendiente. Falta cierre integrado RPC→journal→ACK multiproceso, fallos internos Commit, finalidad/reorg y PX1.1/PX1.2/PX1.3/PX6.1. No recomendar aplicación aún; avanzar a un cierre funcional mayor.
