# Implementación 26 — Iteraciones 496–498 (acumulativo)

- **496:** la reserva devuelta por una cola que ya incluye `Transaction` (incluso hash vacío) no se considera autorización para otro payout. Se detiene antes de `Sender.Send`; no se invoca `Fail` ni `Ack`.
- **497:** para ERC20, `TokenDecimals` debe estar entre 0 y 255, rango de metadatos uint8; no se alteran los datos persistidos.
- **498:** prueba tabular con historial de transacción, metadatos ERC20 inválidos y segundo claim; comprueba ausencia de envíos, reencolados y confirmaciones.

## Validación

Se ejecutó `gofmt` y la comprobación CRC del ZIP. Los tests Go y race **no se pudieron ejecutar**: el entorno dispone de Go 1.23.2 y `go.mod` exige Go 1.24. No hay certificación de ejecución. No aplicar en producción antes de ejecutar tests, race y escenarios de integración.

## Pendientes

X.5: aceptación EVM, restart, reorg, RPC ambiguo, nonces, concurrencia y verificación del preflight integrado. PhaseX: X.7, X.4, X.6, X.3, X.1/X.2 y aceptación global. Estimaciones conservadoras: PhaseX 80%, X.5 97%, pendientes 20% y 3% respectivamente; no representan cobertura medida.
