# SCAVIUM Faucet — Implementacion 26 PhaseX — Corte 2658

## Base y alcance
Base: ZIP acumulativo 2405–2656. Los cambios de 2657–2658 son incrementales sobre esa base. No se ha aplicado el incremental en el servidor del usuario.

## Hitos ejecutados
- **2657:** `validUnsentReservation2652` rechaza IDs con espacios iniciales/finales, alineando el worker con la precondicion de `PrepareSignedTransaction` en SQLite. El rechazo sucede antes de Send y en limpieza de lotes malformados. Se agregaron casos de espacios iniciales, finales y tabulacion; se amplio el caso de limpieza malformada.
- **2658:** prueba de cancelacion despues de reserva con ID padded. No se libera la reserva, no hay Send ni ACK.

## Evidencia local
Go 1.23.2, cache offline, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local. `go test ./cmd/scavium-faucet/internal/worker -run 'TestWorker265[2-8]' -count=3 -timeout 90s`: PASS. `go vet ./cmd/scavium-faucet/internal/worker`: PASS. No se ejecutaron suites generales.

## Pendientes y decision de aplicacion
RPC -> journal -> ACK multiproceso integrado y prueba de crash real; politica version 0; finality/reorg; PX1.1/PX1.2/PX1.3/PX6.1; certificacion formal 0/46. Estimacion historica 82% completado, 18% pendiente; sin evidencia para recalibrarla. **No aplicar aun**: continuar acumulando hasta cerrar un bloque integrado. Las suites generales se ejecutaran en el entorno local del usuario al aplicar, no en esta ronda.
