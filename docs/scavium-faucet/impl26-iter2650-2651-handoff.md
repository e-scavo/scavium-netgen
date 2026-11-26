# SCAVIUM Faucet — Implementacion 26, iteraciones 2650-2651

Base: ZIP acumulativo 2405-2649. Entrega: acumulativo 2405-2651.

## Hito 2650 — estados de reserva autorizados
Se cambio el worker para que solo `queued` y `sending` habiliten Send. `received`, `validated`, `paused`, estados desconocidos y vacios son inconsistentes con una reserva activa; se retienen para reconciliacion. La cancelacion despues de Dequeue aplica el mismo criterio.

## Hito 2651 — proteccion de snapshots malformados
La inspeccion de todo el lote protege cualquier identidad con al menos un snapshot de estado incompatible antes de liberar reservas. Las reservas independientes, activas y sin evidencia se pueden liberar. Esto evita liberar un ID por el primer snapshot activo cuando uno posterior contradice su lifecycle.

## Validacion local focalizada
- Go 1.23.2; GOMODCACHE offline, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local.
- TestWorker2650/2651 y 2647-2649: PASS, 2 repeticiones.
- Regresiones seleccionadas 2636-2651: PASS, 3 repeticiones.
- go vet paquete worker: PASS.
- No se ejecutaron suites generales, blockchain, wallet ni fondos.

## Limitaciones / pendientes
No se cierra RPC -> journal -> ACK multiproceso ni fencing durable; siguen pendientes version 0 historica, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1 y 46 contratos E2E. Avance historico sin recalibrar: 82% implementado / 18% pendiente, 0/46 certificados. No aplicar aun el incremental; las pruebas generales quedan para el entorno local del usuario al acordar aplicacion.

## Proxima tarea
Priorizar pruebas integradas de recuperacion multiproceso con SQLite real y crash entre journal/ACK (solo focalizadas en este entorno), identificar fallas de produccion y corregirlas; no sumar validaciones aisladas como sustituto de cierre funcional.
