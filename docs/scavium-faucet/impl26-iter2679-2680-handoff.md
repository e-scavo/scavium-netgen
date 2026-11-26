# SCAVIUM Faucet — Impl26, iteraciones 2679–2680

Base acumulativa: 2405–2678. Corte: 2405–2680.

## Hitos comprobados
- 2679: prueba de competencia simultánea de dos emisores de producción EthSender con conexiones SQLite independientes y RPC controlado. Solo uno alcanza SendTransaction y queda un único intento firmado durable.
- 2680: tercera conexión reabre SQLite y comprueba propiedad del journal, ausencia de intento del perdedor y ausencia de ACK fabricado.

## Ejecución local
Go 1.23.2, GOMODCACHE offline, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local.
- go test ./cmd/scavium-faucet/internal/store/sqlite -run 'TestSender(2672|2679)' -count=10 -timeout 120s: PASS.
- go test -race ./cmd/scavium-faucet/internal/store/sqlite -run '^TestSender2679' -count=2 -timeout 120s: PASS (antes de extender las aserciones 2680).
- go vet ./cmd/scavium-faucet/internal/store/sqlite: PASS (antes de extender las aserciones 2680).

## Limitaciones y próxima tarea
No se modificó código de producción. RPC simulado, sin blockchain real. No se ha demostrado fencing atómico de autorización durante la difusión ni cierre E2E. Priorizar protocolo durable RPC→journal→ACK con failover y fencing, seguido de finality/reorg, versión 0 y contratos PX pendientes. Suites generales diferidas. Estimación histórica 82% implementado / 18% pendiente, 0/46 E2E certificados. No aplicar aún.
