# SCAVIUM Faucet — Implementacion 26 — corte 2638

## Base y alcance
Base: incremental acumulativo 2405-2637, sin aplicacion solicitada al usuario. Esta entrega conserva el repositorio acumulado desde 2404.

## Iteracion 2638 — correccion de produccion
`cmd/scavium-faucet/internal/worker/worker.go`: en las dos rutas de limpieza de respuestas de reserva malformadas (error junto con reservas, y lote mayor a una reserva), se examina primero el lote completo para detectar cualquier identidad con `Transaction != nil`. Si existen dos snapshots del mismo ID, uno sin transaccion y otro con transaccion, **ninguno** puede provocar la liberacion de esa identidad. La reserva debe reconciliarse. Una identidad diferente y realmente sin evidencia puede liberarse.

## Iteracion 2639 — regresion adversarial y validacion focalizada
`worker_signed_cleanup_iter2636_test.go`: cuatro combinaciones de snapshots duplicados (firmado primero/segundo, error del adaptador/lote sobredimensionado). Se comprueba que no se libera el ID protegido, no hay envio ni ACK, y se puede liberar la identidad independiente sin evidencia.

Comandos ejecutados con Go 1.23.2 y dependencias offline:
- `go test ./cmd/scavium-faucet/internal/worker -run 'TestWorker(2636|2637|2638)' -count=2 -timeout=90s` — PASS.
- `go test ./cmd/scavium-faucet/internal/worker -run 'TestWorker(2636|2637|2638)|TestIter(156|158|159)' -count=3 -timeout=90s` — PASS.
- `go vet ./cmd/scavium-faucet/internal/worker` — PASS.

No se ejecutaron suites generales, tests blockchain reales ni pruebas con fondos, conforme al acuerdo.

## Pendientes y siguiente trabajo
No se certifica aun el circuito RPC -> journal -> ACK multiproceso, ni la politica integral de reservas historicas v0, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1 ni los 46 contratos E2E. Porcentaje historico no recalibrado: 82% implementado, 18% pendiente, 0/46 contratos E2E certificados. Siguiente tarea: reproducir y resolver una transicion multiproceso real de RPC a journal/ACK con fallas de proceso, y verificar durabilidad y ausencia de retransmision, con pruebas focalizadas. No aplicar todavia.
