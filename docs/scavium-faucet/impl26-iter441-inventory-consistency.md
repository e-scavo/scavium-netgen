# SCAVIUM Faucet — implementación 26, iteraciones 439–441

Base de comparación: repositorio completo iter421. Entrega parcial acumulativa desde iter422.

## Contrato de seguridad

El preflight sigue siendo opt-in. La inspección de evidencia de `sending` precede a toda reconciliación y ocurre bajo el lease de fencing. Iter439 exige que el número total de intentos firmados sin resolver coincida con las reservas `sending` clasificadas con exactamente un intento pendiente. La discrepancia se considera incierta y exige intervención manual. La comprobación no autoriza una retransmisión ni elimina la necesidad de la barrera transaccional del worker.

Iter440 comprueba que un journal desvinculado de una reserva `sending` es rechazado repetidamente sin observaciones. Iter441 comprueba que dos handles SQLite rechazan un `sending` sin journal.

## Límites de verificación

`gofmt` ejecutado. Go tests, race, build y EVM end-to-end no ejecutados: toolchain local Go 1.23.2 y `go.mod` requiere Go 1.24+. Las pruebas agregadas no son resultados PASS hasta ejecutarlas en el entorno del usuario. No aplicar todavía este acumulativo.
