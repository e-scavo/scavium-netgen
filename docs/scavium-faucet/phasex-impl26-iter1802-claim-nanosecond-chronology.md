# Implementacion 26 / iteracion 1802: cronologia de claims

## Hallazgo

Las cuatro consultas de lectura de claims (pagina por direccion, listado admin,
ultimo claim por direccion y ultimo claim por direccion/token) ordenaban por
`julianday(created_at)`. SQLite redondea a milisegundos; dos claims creados
en el mismo milisegundo podian ordenarse por ID en vez de por instante real.
Esto afecta especialmente el ultimo claim utilizado por controles de negocio.

## Cambio

Orden por `unixepoch(created_at)` para el segundo absoluto (admite offsets
RFC3339 heredados), seguido de la fraccion extraida de `created_at` como REAL
(precision suficiente para distinguir nanosegundos dentro de un segundo), y
finalmente `id` para desempate determinista. Sin migraciones, cambios de API,
transiciones de payout ni dependencias nuevas.

## Pruebas

`TestClaimChronology1802NanosecondOrdering` cubre tres instantes separados
por nanosegundos, incluido un offset `+01:00`, en los cuatro lectores.
`TestAdminChronology858ClaimListingsAndLatest` cubre offsets heredados.

Estado al empaquetar: prueba local NO CONCLUIDA (timeout de preparacion del
cache Go offline). No se declara PASS sin una ejecucion terminada. Repetir:

```sh
GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local go test -count=1 -timeout=900s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestClaimChronology1802NanosecondOrdering|TestAdminChronology858ClaimListingsAndLatest'
```

## Pendiente

Auditar el resto de consultas que usan `julianday` y no trasladar
mecanicamente el cambio a decisiones transaccionales o de vencimiento.
Continuar los cierres de fencing, finality/reorg y X.7. No solicitar
aplicacion de este incremental aislado.
