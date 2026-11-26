# SCAVIUM Faucet — Implementación 26 — Corte 2641

## Base y alcance
Base real: ZIP acumulativo 2405–2639. Se realizaron dos iteraciones nuevas (2640, 2641) en el worker. Se conserva el repositorio completo y el historial previo; el ZIP siguiente es acumulativo.

## 2640 — snapshots económicos contradictorios
En las respuestas malformadas de reserva, `signedReservationIDs2638` ahora protege también identidades repetidas cuyos snapshots discrepan en destinatario, token, decimales o cantidad. Antes, una identidad sin `Transaction` podía liberarse aunque sus dos snapshots describieran pagos diferentes. Se preserva para reconciliación, sin broadcast ni ACK.

## 2641 — regresión adversarial
Se agregaron casos de orden inverso, error de adaptador y batch inválido, más discrepancias de destinatario, token ID y dirección de token. Se mantiene liberación de una reserva diferente y claramente no enviada.

## Verificaciones reales
- Go 1.23.2, dependencias offline: `go test ./cmd/scavium-faucet/internal/worker -run 'TestWorker(2640|2638)' -count=2 -timeout 90s`: PASS.
- `go test ./cmd/scavium-faucet/internal/worker -run 'TestWorker(2636|2637|2638|2640|2641)' -count=3 -timeout 90s`: PASS.
- `go vet ./cmd/scavium-faucet/internal/worker`: PASS.
- No se ejecutaron suites generales ni pruebas reales de blockchain/Wallet.

## Pendientes y decisión
El circuito RPC → journal → ACK multiproceso integral continúa abierto. También permanecen la política de reservas históricas versión 0, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1 y certificación formal E2E 0/46. Estimación histórica conservadora: 82% implementado / 18% pendiente; no se incrementa por estos cambios acotados. No aplicar todavía este ZIP; seguir acumulando hasta cierre funcional amplio. Las suites generales se ejecutarán en el entorno local del usuario cuando se acuerde aplicar.

## Próxima tarea
Abordar una prueba integrada y correcciones reales del ciclo multiproceso entre firma durable, RPC, journal y ACK, incluyendo caída de proceso y recuperación sin retransmisión. Evitar prolongar únicamente validaciones de entrada.
