# Impl26 — iter1499–1502: contrato de lectura de catálogo

Base: repositorio acumulativo 1471 + diferencial 1472–1498. No aplicar al repositorio del usuario hasta indicación posterior.

- 1499: se rechaza un resultado paginado con más filas que `pageSize`; avanzar el offset fijo después de una respuesta sobredimensionada omitiría identidades. No se trunca la respuesta, porque eso ocultaría un incumplimiento del adaptador.
- 1500: se comprueba `ctx.Err()` después de la consulta paginada, incluso si la página final es corta.
- 1501: se comprueba `ctx.Err()` antes de invocar `ListEnabledFaucetTokens`.
- 1502: se comprueba `ctx.Err()` después de la consulta de snapshot, incluso si el adaptador ignoró la cancelación.

La primera ejecución de los tests 1501 y 1502 falló por un error de los dobles de prueba: les faltaban métodos de `faucetTokenCatalogStore`, por lo que la ruta de snapshot no se alcanzaba. Se corrigió el doble, sin cambiar interfaces productivas. La ejecución posterior de `go test` y `go test -race` del paquete faucet fue PASS con Go 1.23.2 y `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`.

No se modifica `go.mod`, `go.sum`, ni dependencias. Pendiente: aceptación integral 1396 del acumulativo, proxy real, Wallet/EVM y certificación contractual PhaseX.
