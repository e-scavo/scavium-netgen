# SCAVIUM Faucet PhaseX impl26 — iteraciones 2559–2560

Base: incremental acumulativo 2558, derivado de 2404. Este corte 2560 es acumulativo y no se recomienda aplicar todavía.

## Hito 2559: validación temprana de ciclo de vida del sender
Se añadió en `worker.go` una comprobación previa al ACK que rechaza estados de transacción distintos de vacío/`sent`, importes negativos o mayores a uint256, decimales fuera de uint8, contadores mayores a int64, marcas de tiempo invertidas o futuras. En caso de contradicción, el claim queda en `sending` para reconciliación, sin ACK ni Fail. Esta comprobación complementa, pero no sustituye, los controles durables SQLite.

## Hito 2560: compatibilidad y bloqueo de siguiente reserva
Se agregaron regresiones positivas para adaptadores legacy y resultados `sent`, y una regresión que verifica que la primera contradicción detiene el lote sin un segundo Send. El caso positivo inicialmente falló por metadatos contradictorios del propio fixture; se corrigió y se repitieron todas las pruebas.

## Verificaciones efectivamente ejecutadas
- `go test ./cmd/scavium-faucet/internal/worker -count=3 -timeout 120s`: PASS.
- `go test -race ./cmd/scavium-faucet/internal/worker -count=2 -timeout 120s`: PASS.
- `go vet ./cmd/scavium-faucet/internal/worker`: PASS.
- Go 1.23.2, GOMODCACHE offline `/mnt/data/impl26-offline-cache`, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local.
- No se ejecutó suite SQLite integral ni pruebas reales blockchain/Wallet/fondos.

## Estado y pendientes
Estimación histórica: 82% implementado, 18% pendiente, 0/46 contratos E2E formalmente certificados. Pendientes: cierre multiproceso RPC→journal→ACK, interrupciones internas SQLite Commit, finalidad/reorg, PX1.1/PX1.2/PX1.3/PX6.1 y certificación. No confundir defensa adicional del worker con cierre integral de estos hitos.
