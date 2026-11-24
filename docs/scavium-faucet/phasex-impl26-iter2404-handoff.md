# SCAVIUM Faucet PhaseX impl26 - Handoff iter2404

## Base y entrega
- Base aplicada reportada por usuario: impl26 incremental 2403.
- Entrega acumulativa: 2243-2404 sobre base historica 2242; solo archivos nuevos/modificados.
- Go 1.23.2 y dependencias offline `scavium-go123-dependencies-impl26-v2.zip`; no modificar go.mod.

## Resultado
- Suite SQLite normal 1362/1362 tests principales PASS en 55 lotes segun salida del usuario.
- Acceptance normal 30 paquetes / 4590 tests/subtests PASS; `go test ./...` PASS.
- Fallo `-race` en `TestRecovery905RestartedUnknownReorgAndCanonicalResolution/provider-outage`: lease stale/expired/corrupt.
- 2404: TTL de prueba ampliado de 15s a 90s para no convertir una prueba de recovery canonico en una prueba incidental de vencimiento bajo carga. Sin modificaciones de produccion.
- Prueba focalizada -race PASS, repetida 10 veces PASS; regresiones focalizadas -race PASS. Suite global -race NO certificada tras cambio.

## Siguiente tarea
1. Aplicar 2404 y ejecutar `go test -race -count=1 -timeout=1800s ./...` (o paquete SQLite).
2. Si vuelve a fallar, entregar log/JSONL y distinguir timeout de fixture de lease realmente perdido; nunca relajar validacion productiva.
3. Completar acceptance X.1-X.7, pendientes de produccion y certificacion.

Estado historico estimado 82% / 18%; NO considerar certificacion integral.
