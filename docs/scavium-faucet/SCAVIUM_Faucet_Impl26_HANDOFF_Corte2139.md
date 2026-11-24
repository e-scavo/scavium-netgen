# SCAVIUM Faucet — Impl26 — corte de desarrollo 2139

## Base y alcance

Base completa del usuario: `scavium-netgen-phaseX.impl26.iter2136.prompts.zip` (2311 entradas). Incremental diferencial acumulativo 2137–2139. No se ejecutaron pruebas reales de blockchain, Wallet ni despliegues. No confundir este corte local con aceptación del usuario.

## Iteraciones internas ejecutadas

- **2137:** `watcher.go` impide que un índice de log cero posterior a un índice explícitamente poblado se acepte como evidencia canónica. Se conserva compatibilidad con listas de índices completamente omitidos. Prueba adversarial de éxito y reversión.
- **2138:** `watchReceipts` valida tamaño de lote positivo también en invocación directa, antes de consultar el inventario.
- **2139:** `reconcileStuck` valida tamaño de lote positivo y timeout no negativo en invocación directa, antes de consultar reservas. Pruebas adversariales de ambas entradas.

## Pruebas realmente ejecutadas por el asistente

Entorno Go 1.23.2 Linux amd64. ZIP de dependencias offline restaurado; `go mod download` desde proxy `file://` local PASS. Pruebas finales con `GOMODCACHE=/mnt/data/scavium-modules GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`.

- `go test -count=1 -timeout=120s ./cmd/scavium-faucet/internal/chain`: PASS.
- `go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/faucet ./cmd/scavium-faucet/internal/chain`: PASS.
- `go vet ./cmd/scavium-faucet/internal/chain`: PASS.
- `go test ./...`, `go test -race ./...`, 1218 SQLite, E2E formal 46 contratos: **NO EJECUTADOS** en este corte local.

## Pendientes

- Auditoría integral de autoridad X.7, fencing y atomicidad entre observación de recibos y persistencia SQLite; escenarios de relevo multiproceso y reorg.
- Crash recovery, signed journal, Ack y expiración de leases; idempotencia en incertidumbre RPC.
- Paridad SQLite/in-memory, `UpdatedAt`, cronología durable.
- Aceptación integrada X.1–X.7 y certificación formal de 46 contratos: 0/46 certificados a la fecha; blockchain/Wallet reales únicamente después de finalizar implementaciones y autorización.
- Config/API/OpenAPI/frontend y trazabilidad de requisitos.

Estimación histórica **82% implementado / 18% pendiente**, sin cambio automático por tres hardenings acotados. Siguiente iteración **2140**. El ZIP es un incremento verificable, **no un cierre completo de PhaseX**.

## Entorno Go 1.23.2 y dependencias offline del proyecto

Reutilizar `scavium-go123-dependencies-impl26-v2.zip` de las Fuentes compartidas, comprobar acceso físico e integridad, extraer `cache/download` como proxy de módulos `file://`, restaurar `GOMODCACHE` y ejecutar verificaciones con `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`. Mantener Go 1.23.2 y no modificar `go.mod`/`go.sum` sin autorización. No incluir dependencias en ZIP incremental.

El siguiente chat debe partir del **repositorio completo 2136 más el diferencial 2137–2139 si el usuario lo aplica**, no de un supuesto repositorio completo generado a partir de este diferencial.
