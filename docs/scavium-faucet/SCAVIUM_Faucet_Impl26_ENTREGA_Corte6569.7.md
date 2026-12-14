# SCAVIUM Faucet — Implementación 26, corte 6569.7

## Base real y alcance

Este corte se aplica **solo sobre el ZIP `scavium-netgen-phaseX.impl26.iter6569.6.implementado.zip` aportado por el operador**, SHA-256 `d36efa83a5597a7196b4007e698dbdcf0c6275f1ba11c5ba95f07ff8632395be`. No se parte de una reconstrucción hipotética de 6569.6 ni se requiere restaurar archivos.

La tarea es corregir la suite integral y su auditoría, **sin tocar el código productivo, las 115 migraciones SQL, los contratos, presupuestos, journals ni TESTNET**. Los tres archivos Go intervenidos son exclusivamente pruebas existentes. Los nuevos runners y metadatos están separados. Las pruebas deben conservar aserciones de exclusividad, idempotencia, integridad de schema, durabilidad y efectos entre procesos.

## Cambios realizados

1. `migration_receipt_guards_iter6146_test.go`: los 20 subcasos de ausencia de triggers parten ahora de `openFreshDurableTestStore6569_6`, el helper **ya existente en SQLite** que usa el esquema migrado, crea un archivo privado independiente y pasa por `Open` productivo con WAL/FULL/5000. Se conservan el `DROP TRIGGER`, el rechazo de `Migrate()` y el rechazo en reapertura real. La prueba independiente de DDL equivalente conserva su apertura original para ejercer migraciones. No se inventó un segundo mecanismo de preparación. El paquete compartido `internal/testfixture` ya centraliza la creación para paquetes consumidores; no se importa desde los tests de `package sqlite` porque el propio paquete `testfixture` depende de `sqlite` y eso crearía un ciclo de imports. En su lugar, se reutiliza el helper interno de SQLite que existía desde 6569.6.
2. `campaign_process_disable_iter4895_test.go`: los procesos conservan exactamente la misma idempotency key. Solo se reintenta el `503 campaign_disable_retry_required` documentado; cualquier otra respuesta falla. Ahora el proceso tiene un presupuesto total explícito de 15 segundos en lugar de una ventana fija de 30 esperas de 15 ms (450 ms, insuficiente frente al busy_timeout existente de 5 s). El padre sigue exigiendo campaña deshabilitada y **exactamente dos auditorías totales** (creación y una sola deshabilitación). No se relajan esos invariantes.
3. `broadcast_handoff_concurrent_iter3898_test.go`: los procesos reintentan exclusivamente `SQLITE_BUSY` identificado por el código SQLite, con contexto y máximo total de 15 segundos, utilizando en cada intento el método productivo `AcquireReconciliationFence`. `already held` es un perdedor esperado; cualquier otra condición falla inmediatamente. El padre sigue exigiendo **exactamente un** `RESOLVED=1`, una sola confirmación, ningún firmado sin resolver ni barrera RPC pendiente, y ningún rebroadcast.
4. Runner integral 6569.7: mantiene las reglas de selección y finalización de la suite 6569.6 y agrega las últimas líneas de compilación/JSON y stderr cuando falla el inventario o la integral. `nginx` **no es precondición global**. La prueba específica de proxy conserva su dependencia real y cualquier `SKIP` queda explícito como `INCOMPLETE` en el runner estricto. `make test` no cambia su semántica normal.
5. Auditoría 6569.7: corrige de raíz el falso conflicto de base causado por la **reagrupación de imports del editor**, conservando ambos conjuntos de bytes y verificando que la diferencia sea exclusivamente de agrupación/orden de imports. El SHA-256 del archivo del usuario es `051ad05f...28da45c`, y el histórico publicado 6569.6 era `8fb9aaab...a82a8`. El manifiesto antiguo NO se cambia: el replay histórico se efectúa en una copia privada con su fuente original, nunca en el árbol operativo. Los archivos Go modificados se entregan formateados y con grupos de importación consistentes con el editor del operador.
6. Se actualiza el clasificador de los **108 contextos nil deliberados** solo para el nuevo hash del test HTTP intervenido. Ninguna aserción nil ni guarda productiva se cambia, y los avisos no se silencian.

## Aplicación

Desde el directorio que contiene la descarga:

```bash
sha256sum -c scavium-netgen-phaseX.impl26.iter6569.7.incremental.zip.sha256
unzip -o scavium-netgen-phaseX.impl26.iter6569.7.incremental.zip -d "$HOME/scavium"
```

La raíz del ZIP es `scavium-netgen/`; **no** extraerlo directamente dentro de ese directorio. Se entregan solo archivos nuevos/intervenidos y las preimágenes exactas para auditoría, no un proyecto completo.

## Comprobaciones recomendadas en DEV (Go 1.24.13)

```bash
cd "$HOME/scavium/scavium-netgen"
set -o pipefail

python3 scripts/impl26/verify_impl26_delivery_6569_7.py --check-cut-6569.7

# Suite Go en procesos normales por paquete (no requiere nginx para arrancar).
go test ./... -count=1 -p=1 -timeout=1800s 2>&1 | tee /tmp/go-test-6569.7.txt
resultado=${PIPESTATUS[0]}
printf 'Go exit: %s\n' "$resultado"
```

Si la corrida normal pasa, utilizar el runner integral con inventario para conocer también las omisiones y conservar JSON:

```bash
TEST_TIMEOUT=1800s TEST_PACKAGE_PARALLELISM=1 \
 GO_TEST_TIMEOUT=600s GO_BUILD_TIMEOUT=600s \
 bash scripts/check-impl26-functional-6569.7.sh \
  2>&1 | tee /tmp/scavium-impl26-6569.7-dev.log
resultado=${PIPESTATUS[0]}
printf 'Runner exit: %s\n' "$resultado"
```

El runner integral puede declarar **INCOMPLETE** si el entorno carece del ejecutable `nginx` requerido por un test aislado de proxy. Eso no es un error de arranque ni justifica instalarlo sin necesidad para diagnosticar SQLite: la dependencia externa de esa prueba se debe aceptar en un entorno que realmente la tenga. No se convierte un SKIP en PASS.

Para volver a generar los informes de VS Code tras la aplicación, usar las mismas versiones locales de Staticcheck/gopls y, con los archivos generados, ejecutar `python3 scripts/impl26/verify_warnings_6569_7.py --staticcheck-report logs/staticcheck-report.txt --gopls-report logs/gopls-report.txt`. Un PASS del clasificador significa que corresponden exactamente a los 108 sitios deliberados; no implica que la salida cruda de Staticcheck sea cero.

## Límites y continuidad

Estos cambios atacan fallos históricos de tests y costos de preparación. Una pasada PASS en Go 1.23.2 no se presenta como aceptación del entorno Go 1.24.13 del operador. No se exige despliegue TESTNET, nuevos reclamos, re-aplicación del APPLY contable ni trabajo de Wallet para validar este corte. Se conservan los porcentajes históricos X.5 hasta una nueva medición funcional.
