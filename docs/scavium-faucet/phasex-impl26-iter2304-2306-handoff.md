# SCAVIUM Faucet — Implementación 26 — Corte 2306

## Base y entrega

Base completa aplicada: 2242, inmutable. ZIP parcial acumulativo 2243–2306, solo archivos nuevos/modificados respecto de 2242. No aplicar todavía.

## Hitos 2304–2306

Se agregaron checkpoints privados de contexto dentro de Store.Ack, después de UPDATE requests, INSERT transactions y UPDATE signed_transaction_attempts. Un proceso hijo ejecuta Ack real, comunica checkpoint y permanece bloqueado; padre envía SIGKILL antes de COMMIT. En cada ventana se confirma rollback integral al reabrir SQLite, un único Ack legítimo y rechazo del segundo Ack. Prueba `TestAck2304To2306SIGKILLInsideProductionAck`.

## Validación

PASS `go test -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestAck2304To2306'` y PASS `go test -race -count=1 -timeout=150s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestAck(2304To2306|2301To2303|2298To2300|2295|2296|2297)'` con Go offline 1.23.2. Sin E2E blockchain/Wallet ni suite completa.

## Próxima tarea 2307

Ampliar recuperación multiproceso y autoridad ante fallos entre journal preparado y emisión, examinar impacto O(N) de snapshots con benchmark controlado, paridad SQLite/in-memory, finality/reorg, aceptación X.1–X.7. Revisar instrumentación privada de checkpoint en cierre final. Mantener audit append-only y ZIP acumulativo respecto de 2242.

## Estado

Estimación conservadora heredada 82% completado / 18% pendiente, sin recálculo por cobertura. NO APLICAR.
