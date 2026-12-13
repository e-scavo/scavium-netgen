# SCAVIUM Faucet — Implementación 26 — Auditoría de advertencias 6569.5

## Base y alcance

Base exclusiva: `scavium-netgen-phaseX.impl26.iter6569.4.implementado(1).zip`, SHA 256 `b5139234b857f106670bb11417318d8dab5e35ad9f3ac258dd4746d67d2a80c9`. Su verificador y las dos pasadas DEV del operador ya fueron aceptados. La consolidación documental de continuidad no contenía código adicional y no es una base alternativa.

Informes de entrada: Staticcheck 2025.1.1/0.6.1 con 126 diagnósticos; gopls v0.19.0 con 232 líneas/116 diagnósticos únicos; 53 archivos listados por gofmt. Los hashes de los tres adjuntos se conservan en `scripts/impl26/warnings_inventory_6569_5.json`.

La unión de ambas herramientas contiene 127 hallazgos distintos: **19 corregibles y 108 entradas negativas deliberadas**. Los 53 archivos de formato constituyen otra medida, no otros 53 diagnósticos semánticos.

## Correcciones efectivas

| Hallazgo | Cantidad | Intervención |
|---|---:|---|
| U1000 de pruebas | 4 | Retirar tres declaraciones auxiliares sin consumidores de watcher y el campo cancel sin uso del fake de worker |
| S1038 | 6 | Usar Fatalf, conservando formato y argumentos exactos |
| ST1013 | 5 | Reemplazar literales 403/405 por las constantes equivalentes de net/http |
| ST1018 | 2 | Expresar U+001F y U+200B con escapes; los bytes efectivos de las entradas negativas son idénticos |
| S1023 | 1 | Retirar un return terminal sin valores en un subtest |
| Condición redundante gopls | 1 | Retirar if err != nil después de un bucle cuyo único break exige err == nil |
| Total | 19 | 18 Staticcheck y un diagnóstico adicional de gopls |

Los cuatro U1000 son `stringError`, `stringError.Error`, `errorf` y el campo `cancel` de `cancelAndFailPersistence390`. La búsqueda de consumidores y la compilación focal mantienen los fakes usados por los tests.

Se formatean exclusivamente los 53 archivos de la lista recibida, junto con los 16 archivos de correcciones. El total es **69 archivos Go intervenidos**, 67 tests y dos no test. Los dos últimos son `cmd/scavium-faucet-v0/main.go` —constante HTTP equivalente— y `maintenance/check-various/main.go` —formato/imports—. No hay un cambio en el comportamiento del backend vigente, sus migraciones o sus dependencias.

## Auditoría individual de los 108 SA1012

Se revisaron las 108 ubicaciones en 66 archivos y 71 pruebas principales. La revisión comprende la entrada literal, las aserciones del test y la guarda productiva real, incluidas delegaciones internas. Resultado: **108/108 intencionales; cero nil accidentales identificados dentro de este inventario**.

| Área | Ubicaciones |
|---|---:|
| admin | 13 |
| app | 2 |
| chain | 18 |
| faucet | 1 |
| store/sqlite | 72 |
| worker | 2 |
| Total | 108 |

El JSON conserva por caso la ruta, posición anterior/actual, test, motivo, aserción, limitación y guardas productivas. También fija hashes de los archivos examinados. Se conservan las entradas nil y las aserciones; el único archivo de este grupo cuyo texto cambia es uno de los 53 pendientes de gofmt, con AST equivalente y seis posiciones actualizadas.

La evidencia distingue dos cosas: una prueba puede exigir rechazo genérico y la lectura del código puede demostrar además una guarda específica de contexto. No se afirma que todas las aserciones aíslen por sí solas el motivo de rechazo. Se documentan casos combinados, como servicios sin otra dependencia, batches con datos inválidos y proof consultado después de consumir el challenge.

No se introducen `lint:ignore`, exclusiones de archivos, cambios de configuración del analizador, helpers que oculten nil ni sustituciones por contextos válidos. El análisis externo debe seguir mostrando esos 108 casos. La documentación oficial de Staticcheck describe las exclusiones puntuales; el proyecto opta aquí por mantener la salida cruda y revisar un inventario exacto. Además, gopls v0.19.0 tiene documentada una diferencia en el tratamiento de esas directivas:

- https://staticcheck.dev/docs/configuration/
- https://github.com/golang/go/issues/74273

## Comprobación reproducible

`verify_warnings_6569_5.py` valida los hashes, las posiciones literales, las justificaciones, la evidencia de guardas y la relación con el inventario focal. Sin reportes externos indica explícitamente `analyzer_reports_checked=false`: ese resultado no es una ejecución de Staticcheck/gopls.

Con reportes nuevos exige exactamente las 108 posiciones revisadas. Un hallazgo adicional —incluso otro SA1012—, una posición ausente, una línea malformada o una modificación de fuente provoca fallo. La duplicación de plataforma de gopls se cuenta como tal y se conserva la cantidad cruda. El clasificador no altera los archivos originales de reporte ni su exit code.

Previsión después de aplicar: Staticcheck 126→108; gopls 116→108 únicos y 232→216 líneas si repite ambas variantes; gofmt 53→0 en el alcance señalado. **Las cifras del analizador posteriores a aplicar son expectativas hasta recibir la nueva ejecución del operador.** La corrección de los 19 hallazgos y la clasificación de los 108 se verificaron sobre el código.

## Revisión semántica y validación

La revisión independiente de AST normalizado aprueba 69/69 archivos: los 53 de formato conservan el AST; los 16 de limpieza contienen únicamente las transformaciones expresamente previstas. Se verifican los bytes Unicode y los argumentos de Fatalf. Resultado detallado en `SCAVIUM_Faucet_Impl26_AST_REVIEW_Corte6569.5.json`.

El inventario focal contiene 95 pruebas principales de nueve paquetes, incluidas las 71 que contienen las entradas nil revisadas, más los tests alcanzados por las correcciones. Cada test corre con sus subtests y un presupuesto independiente de 600s; las compilaciones tienen otro presupuesto de 600s. Los tests padre de procesos conservan sus helpers y variables de entorno; esos helpers no se seleccionan como casos independientes.

Dos pasadas efectivas finalizaron con 95 pruebas principales y 50 subpruebas por pasada, cero fallos y cero omisiones. Gofmt comprobó los 2710 archivos Go del árbol y no encontró pendientes. El log de validación documenta los resultados ejecutados y sus límites. Se conserva la suite integral diferida. Staticcheck/gopls fijados del operador no están disponibles en el runtime local; no se simula una ejecución de esas herramientas ni se actualizan para sustituirlas.

## Historia e impacto operativo

La entrega archiva preimágenes exactas de cada ruta modificada, preserva el prefijo completo de la auditoría acumulativa y reconstruye 6569.4 con copias independientes. No se usan hardlinks, no se reescriben manifiestos anteriores y no se cambian scripts sellados anteriores para ampliar sus timeouts.

No hay nueva migración, contrato API, operación financiera o despliegue. TESTNET 6569.2 y APPLY/replay/POST-APPLY aceptados se conservan como último estado confirmado en el chat anterior. La referencia global histórica X.5 sigue en 82%/18%; cerrar la limpieza no representa un aumento funcional ponderado.
