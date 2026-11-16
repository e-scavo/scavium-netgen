# PhaseX / Implementación 26 — iteraciones 445–447 (acumulativo)

## Objetivo y alcance

Continuar desde el acumulativo 444, sin cambiar la implementación 26 ni habilitar recuperación automática. Estas iteraciones agregan **pruebas con procesos de sistema operativo independientes** que comparten el mismo archivo SQLite WAL. No modifican la lógica productiva ni constituyen una prueba end-to-end del servicio real.

- **445:** un subproceso ejecuta el preflight con un journal firmado pendiente y recibo ausente. Debe fallar cerrado sin broadcast. Otro subproceso abre el mismo archivo después de eliminar el journal de la reserva `sending`; debe fallar cerrado y no añadir observaciones. El proceso principal comprueba que persiste la reserva sin journal.
- **446:** el proceso principal adquiere el lease de reconciliación y un subproceso independiente intenta ejecutar el preflight. Debe ser rechazado mientras el lease permanezca vigente.
- **447:** tras liberar explícitamente el lease, un nuevo subproceso debe completar un preflight vacío sin errores ni broadcast. Se prueba la transición entre exclusión y recuperación de disponibilidad.

Las pruebas ejecutan el mismo binario de tests mediante `os/exec`, con variables de entorno específicas para separar los procesos hijos y evitar recursión. Los procesos no se comunican por memoria compartida; la coordinación pasa por SQLite. No se ejecutan por defecto fuera de `go test`.

## Seguridad

El preflight permanece opt-in. Los tests no invocan una red EVM real; utilizan el mock RPC del repositorio y no prueban finalización canónica con nodos independientes, reorganizaciones profundas ni reinicio del servicio completo. El resultado incierto **nunca** autoriza rebroadcast, reencolado ni liberación de nonce.

## Validación pendiente

`gofmt` y validación estructural del ZIP no equivalen a ejecución de tests. En el entorno de preparación se dispone de Go 1.23.2 y `go.mod` requiere 1.24.0. Ejecutar en el entorno del usuario, sobre el repositorio completo 421 más este ZIP acumulativo:

```sh
go test -count=1 ./... -timeout 300s
go test -race -count=1 ./... -timeout 300s
go build ./...
```

Hasta disponer de resultados satisfactorios y cierre de X.5 P0, **no se recomienda aplicar el acumulativo en el árbol operativo**. PhaseX ~70%, X.5 ~88% son estimaciones históricas, no certificación.
