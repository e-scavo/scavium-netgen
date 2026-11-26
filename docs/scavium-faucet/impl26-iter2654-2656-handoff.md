# Implementación 26 — iteraciones 2654–2656

Base: ZIP acumulativo 2405–2653, sin aplicación local solicitada.

## 2654 — reserva nativa con metadatos ERC20
Se endurece `validUnsentReservation2652`: una reserva nativa o de tipo vacío con dirección de contrato, decimales no cero o token ID es ambigua y no se libera automáticamente en respuestas malformadas. Regresión con seis escenarios (error del adaptador / lote malformado).

## 2655 — coherencia de validación antes de Send
La ruta normal de `processBatch` reutiliza la validación económica del cleanup. Se evita que una reserva rechazada para liberación sea aceptada para broadcast. Tres variantes adversariales.

## 2656 — cancelación posterior a reserva ambigua
La cancelación conserva el lease de una reserva nativa con metadatos ERC20, sin Send/Ack/Release. Regresión focalizada.

## Evidencia de ejecución
- Go 1.23.2, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local, GOMODCACHE=/mnt/data/cache2612.
- TestWorker2654: PASS.
- Regresiones seleccionadas 2640/2641/2652/2653/2654/2655: PASS x3.
- TestWorker2654/2655/2652/2653 -race: PASS x2.
- Regresiones seleccionadas 2647/2648/2652/2653/2654/2655/2656: PASS x3.
- go vet worker: PASS.
- Suites integrales y blockchain/wallet/fondos: NO ejecutadas, reservadas para entorno del usuario.

## Límites y próximo trabajo
No se cerró la recuperación integrada multiproceso RPC -> journal -> ACK, ni la política de reservas históricas versión 0, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1 o certificación E2E (0/46). Avance histórico estimado 82%, pendiente 18%; sin incremento atribuible a estos hitos. Próxima prioridad: diseñar y ejecutar un test focalizado real de caída entre procesos y transición durable, corregir defectos que revele y no añadir exclusivamente validaciones aisladas. No aplicar aún este ZIP; acumular hasta cierre funcional mayor.
