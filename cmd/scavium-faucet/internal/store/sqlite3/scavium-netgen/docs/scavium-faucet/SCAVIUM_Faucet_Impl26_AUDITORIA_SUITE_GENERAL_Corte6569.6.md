# SCAVIUM Faucet — Implementación 26 — Auditoría de suite general — 6569.6

## Objetivo y conclusión

Hacer practicable la suite completa, corrigiendo preparación repetida y tests históricos desactualizados. La evidencia diagnóstica, las revisiones y la integral silenciosa conjunta muestran que el trabajo implementado permite completar la suite en este entorno. La aceptación del ZIP aplicado limpio se documenta por separado para no alterar retrospectivamente el paquete sellado; debe consultarse ese resultado antes de dar por aceptado el archivo.

## Evidencia del problema

El log general aportado de 6569.5 registraba cinco deadlines de 600s: admin, app, httpapi, SQLite y abuse-ip-normalize. Antes del límite se habían acumulado alrededor de 581–600s de pruebas aprobadas; los tests activos llevaban 0–19s. Las pilas alcanzaban fsync en preparación/migración de nuevas DB. Ese dato identifica trabajo acumulado de preparación; no demuestra que el último test estuviera bloqueado durante diez minutos ni un defecto físico del disco.

Cada DB nueva repetía 115 migraciones con sus transacciones. El runner focal anterior aislaba cada test principal en otro proceso, renovaba su timeout y no ejercía la convivencia completa de tests dentro de un paquete. La integral sí aporta cobertura adicional y convivencia de estado global; no debe sustituirse por esa selección focal.

La redirección original también enviaba stdout/stderr directamente al archivo antes de tee, y tee abría el mismo archivo. Se corrige el comando de captura a `2>&1 | tee archivo` y se conserva `PIPESTATUS[0]`. Es un problema de observabilidad separado de las causas de los tests.

## Preparación de SQLite

| Área | Sitios adoptados | Archivos de adopción |
|---|---:|---:|
| SQLite | 404 | 294 |
| admin/app/httpapi | 239 | 180 |
| Faucet y mantenimiento | 35 | 33, incluido el doble de cancelación |
| Total de sitios | **678** | **507 archivos iniciales**, antes de las reparaciones adicionales |

El inventario consolidado final alcanza 515 tests existentes: 302 SQLite, 180 admin/app/httpapi y 33 de Faucet/mantenimiento. El inventario propio del agente de mantenimiento también incluye los tres SQLite adicionales; no sumarlos dos veces.

SQLite compone su fixture durable de 6568.1 con la imagen migrada existente. Para otros paquetes se agrega `internal/testfixture`: imagen vacía preparada una vez mediante la ruta productiva, checkpoint, integridad, inventario de migraciones, cierre y copia independiente. El destino nuevo usa O_EXCL, permisos 0600 y Sync. No se reutiliza una DB con estado entre tests ni se crean hardlinks.

Las aperturas durables usan `sqlite.Open`; se comprobaron FULL/WAL/5000 en conexiones reales y tras reabrir. `Seed` mantiene una imagen standalone DELETE para los casos raw que deben conservar su DSN. El helper central de Faucet deja de pedir synchronous(OFF) para sus fixtures por defecto. Los argumentos de ruta explícita mantienen la reapertura original.

Se preservan **749 llamadas SQLite originales a Open** y 63 reopens/segundos handles/entornos especiales de los tres paquetes compartidos. Las migraciones, first-open, upgrades, custom DSN y subprocess de crash conservan su recorrido. Los tests del helper verifican concurrencia, aislamiento, no sobrescritura, rutas literales y guardas productivas.

## Fallos históricos y reparación

| Grupo | Casos que fallaban | Causa comprobada | Cambio |
|---|---:|---|---|
| Cancelación durante lookup | 1 | La capacidad opcional promovida desde SQLite evitaba el método fake que cancelaba | Override explícito; subcasos legacy/public y conteo de invocaciones |
| Campañas autorizadas | 17 | Fixture sin propietario/financiación token y gas vigentes | Challenge firmado y CreditVerifiedFunding; quote; receipts Transfer/gas completos |
| RPC canónico | 2 | ethclient directo sin capacidad de identidad publicada | chain.NewClient sobre el mismo servidor HTTP simulado |
| DB histórica al reabrir | 2 | DDL incompleto tras retirar triggers para preparar datos legacy | Capturar/restaurar el DDL exacto antes del Open real |
| Omisiones por guardas | 10 SKIP | La guarda impedía sembrar la corrupción antes de llegar al lector | Sembrar solo filas privadas en transacción y restaurar guardas antes de leer |

Se reprodujeron cuatro representantes SQLite en la base intacta y el fallo de cancelación en ambas modalidades de salida. Los 21 fallos SQLite más dos controles vecinos terminaron en **23 PASS**. Los tres principales que contenían omisiones terminaron en **3 PASS +13 subcasos PASS**, sin SKIP. La cancelación se repitió en verbose/silencioso: 42 ejecuciones principales aprobadas, con ambos caminos de lookup cubiertos.

Las campañas conservan saldo suficiente tras el primer claim para que un rechazo por revocación no se explique por agotamiento de fondos. Se preservan reservas, aprobación, revocación, journal, no retransmisión, profundidad, crash, SIGKILL, escritor obsoleto y recuperación. Los escenarios con vencimiento real del lease siguen consumiendo su tiempo necesario.

La corrupción histórica ahora comprueba por separado el rechazo del escritor actual y el del lector. El DDL capturado se restaura y compara antes de consumir la fila; el caso de identidad altera padre y journal atómicamente y verifica que la lectura no repare los datos. No se toca una DB del operador.

## Medición controlada

Mismo host, Go 1.23.2, GOMAXPROCS=2, binarios precompilados, mismos 16 tests, tres repeticiones por proceso, orden base/candidato/candidato/base. Cada pasada: 48 principales y 18 subcasos, cero fallos/omisiones. Fuentes equivalentes salvo preparación inicial y un control DSN intacto.

| Versión | Pasada 1 | Pasada 2 | Media |
|---|---:|---:|---:|
| Base 6569.5 | 5.065 s | 5.057 s | 5.061 s |
| 6569.6 | 1.030 s | 0.867 s | 0.948 s |

En ese grupo concreto la reducción fue **81.3%**. La compilación queda fuera. No se extrapola ese porcentaje a toda la suite ni a la máquina del operador.

## Integral conjunta silenciosa

Comando exacto: `go test ./... -count=1 -p=1 -timeout=600s`, sin `-v`, sin `-json`, filtros o caché de resultados. **Exit 0; 285.386s totales; 33 paquetes PASS y 16 sin tests.**

| Paquete | Resultado | Tiempo del paquete |
|---|---|---:|
| `admin` | PASS | 1.358s |
| `app` | PASS | 3.136s |
| `httpapi` | PASS | 3.813s |
| `faucet` | PASS | 2.490s |
| `SQLite` | PASS | 226.946s |
| `abuse-ip-normalize` | PASS | 0.604s |

El entorno local usa Go 1.23.2, módulos suministrados sin red, GOMAXPROCS=2 y GOFLAGS=-buildvcs=false porque el ZIP carece de historia VCS utilizable. Ese flag no filtra tests. Se preparó nginx 1.30.9 oficial en un prefijo privado; su prueba existente ejecutó también sus cinco subcasos sin editar la fuente. Versiones, origen, hashes y comandos se conservan en la evidencia.

El resultado silencioso prueba específicamente la modalidad reportada por el operador. La aceptación final del ZIP usa el runner JSON: lista compilada, comprobación de cada finalización, procesos normales por paquete y **cero SKIP** como condición de PASS. Los paquetes sin archivos de tests no se confunden con tests omitidos.

## Revisión e integridad

- 302 archivos SQLite intervenidos: 292 recuperan equivalencia completa al revertir solo la adopción del helper; 10 tienen revisión semántica específica. Se revisaron las 404 aperturas adoptadas.
- 180 archivos compartidos: AST de todas las declaraciones preservado al revertir el cambio de apertura y retirar imports para comparar. Aserciones y SQL se mantienen.
- 295 archivos Go productivos existentes, 115 migraciones y dependencias con bytes idénticos. Helper ausente del cierre de 24 binarios/319 paquetes; importado solo por tests de 11 paquetes.
- Ningún test principal original eliminado, ocho principales nuevos de soporte, ningún Skip agregado. Gofmt: 2714 Go sin pendientes.
- 108 entradas nil negativas preservadas, con guardas y 168 fuentes fijadas. Solo SA1012-014 pasa de la línea 23 a la 22. No hay supresiones ni una ejecución nueva de Staticcheck/gopls.
- Runner: 11 pruebas Python; clasificador: 34. La revisión corrigió GOFLAGS persistido que podía filtrar subcasos y la limpieza de descendientes al vencer un deadline.
- Verificador 6569.6: preimágenes exactas, inventario cerrado, prefijo de auditoría intacto, SHA fijados y replay obligatorio de toda la cadena con copias independientes. Se agregan seis tests de integridad, incluido cruce real de filesystems cuando está disponible.

## Límites y pendientes

Esta entrega cubre preparación, **22 fallos observados y 10 omisiones SQLite**. No redefine todas las antiguas pruebas que ya devolvían PASS, incluidas algunas que terminan ante un rechazo SQL previo al lector. Ejecutar todos los tests no equivale a demostrar que cada test histórico tenga cobertura suficiente; tampoco demuestra ausencia universal de bugs.

Pendiente: aceptación del operador en Go 1.24.13 y su almacenamiento. El valor por defecto de 1800s ofrece un margen finito por paquete; la prueba local utilizó 600s y no justifica un timeout infinito. No hubo una suite integral con race ni una medición nueva de analizadores externos. Los gates operativos/owner, la segunda VPS Faucet y la evidencia formal restante de PX6.1 conservan su estado previo.
