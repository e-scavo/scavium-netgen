# Impl26 — corte incremental acumulativo 946–948

Base de comparación: ZIP completo iter945. Este bloque conserva los cuatro archivos del incremental 946 y agrega regresiones 947 y 948. No modifica código productivo.

## Iteraciones internas verificadas

- 946 (incluida): seis conexiones SQLite, evidencia RPC incierta, posterior confirmación canónica única.
- 947: subproceso real ejecuta `EthSender.Send` y `Store.PrepareSignedTransaction`; termina dentro de `SendTransaction` simulado. Seis sucesores SQLite independientes recuperan concurrentemente; incertidumbre conserva operación pendiente; evidencia canónica permite una única confirmación sin rebroadcast; nueva pasada concurrente comprueba idempotencia.
- 948: cuatro sucesores concurrentes ante payload firmado deliberadamente corrupto y recibo aparentemente canónico; se exige ausencia de confirmación y de rebroadcast.

## Resultados de esta sesión

- PASS local: regresiones 947/948 20x, y 944/946/947/948 5x.
- PASS local: `go vet` del paquete SQLite.
- PENDIENTE: `-race` (ejecución solicitada agotó el tiempo disponible; **no se declara PASS**).
- PENDIENTE: suite completa, nodo EVM real, reorg/finality real, aceptación X.1–X.7.

## Pendientes y límites

Las pruebas 947/948 amplían la composición de escenarios pero **no sustituyen** un nodo EVM real. No se encontraron defectos productivos reproducibles en estas pruebas; no se modificó producción. La aceptación real se difiere por decisión del usuario hasta culminar implementaciones. Se requiere revisar la matriz X.1–X.7, escenarios de finality/reorg, permisos on-chain y paridad de almacenamiento.

Estimaciones históricas sin recálculo: journal 97%, recuperación/concurrencia 96%, reorg/finality 95%, X.5 97%, PhaseX 82%. No se afirma cierre general.

**Recomendación:** conservar el ZIP 948 como acumulativo 946–948, pero esperar para aplicarlo si se desea un bloque funcional mayor. La siguiente iteración será 949 sobre este acumulativo.
