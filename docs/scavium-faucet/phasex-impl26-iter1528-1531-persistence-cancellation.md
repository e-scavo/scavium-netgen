# PhaseX impl26 — iteraciones 1528 a 1531

Base: repositorio acumulativo 1471 + incremental diferencial acumulado hasta 1527.

## Cambios

1. 1528: cancelacion inmediatamente despues de obtener reloj de transaccion, antes de presupuestos.
2. 1529: cancelacion inmediatamente despues de obtener presupuesto, antes de escrituras.
3. 1530: `GetClaim` preserva `context.Canceled` al recibir `ErrNotFound` de un adaptador que cancelo durante lectura.
4. 1531: `CreateClaim` preserva cancelacion tras lookup de idempotencia ausente.

## Validacion real

- PASS pruebas focalizadas 1528, 1530, 1531.
- PASS suite `go test -count=1 -timeout=600s` en `faucet`, `httpapi`, `iputil`, `abuse`.
- PASS suite `go test -race -count=1 -timeout=600s` en los mismos cuatro paquetes.
- PENDIENTE acceptance integral 1396 y validacion funcional Wallet/EVM.
- 1529 requiere prueba adversarial adicional de cancelacion durante resolucion de presupuesto.

## Reglas de continuidad

No aplicar todavia: mantener acumulativo hasta decidir corte de integracion. Entorno Go 1.23.2 y dependencias offline del proyecto: usar `scavium-go123-dependencies-impl26-v2.zip` compartido, verificar bytes y restaurar cache local; `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`; no cambiar `go.mod` ni `go.sum`. El ZIP de dependencias no se incorpora al incremental.
