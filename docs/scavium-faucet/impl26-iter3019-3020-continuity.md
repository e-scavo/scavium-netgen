# SCAVIUM Faucet Impl26 - corte 3020

Base aplicada: 2822. Diferencial acumulativo NO aplicado: 2823-3020.

## Hitos implementados
- 3019: revalidacion transaccional de identidad exacta de confirmaciones inspeccionadas despues de RPC, antes de persistir alertas y cursor. Eliminar o alterar hash/altura durante RPC aborta sin efectos.
- 3020: revalidacion transaccional del checkpoint despues del RPC, para evitar reset silencioso cuando desaparece durante la consulta.

## Evidencia local ejecutada
- `go test ./cmd/scavium-faucet/internal/store/sqlite -run 'TestCanonical(3019|3020|3013|3015|3012|2942|2943|2976)' -count=3 -timeout 180s`: PASS.
- `go test ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/worker -timeout 180s`: PASS.
- `go vet ./cmd/scavium-faucet/internal/store/sqlite ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/worker`: PASS.
- Go 1.23.2, GOMODCACHE offline, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local.

## Limitaciones y proxima tarea
- No se ejecuto suite SQLite completa ni EVM real. No se certificaron los 46 contratos E2E.
- PX1.3 baseline historico, PX6.1 aceptacion integral, finality/reorg con nodo EVM, crash/Commit y certificaciones siguen pendientes.
- Estimacion historica sin recalibrar: 82% implementado / 18% pendiente, 0/46 E2E.
- No pedir aplicar hasta cierre amplio. Priorizar PX1.3/PX6.1 y pruebas integrales, no ajustes RPC aislados.
