# SCAVIUM Faucet — Implementación 26 — Prompt maestro — corte 6569.5

## Proyecto y fuente de verdad

Continuar exclusivamente SCAVIUM Faucet, repositorio scavium-netgen. El ZIP completo 6569.4 adjunto por el usuario es la base de código; sobre él se entrega el incremental acumulativo 6569.5. SHA 256 de esa base: `b5139234b857f106670bb11417318d8dab5e35ad9f3ac258dd4746d67d2a80c9`.

El usuario escribió primero 6469.4 y después 6564.4; el ZIP, sus documentos y el verificador identifican 6569.4. No mezclar otro corte. El paquete previo llamado continuidad contenía documentos: no necesita instalarse y no añade código a esta base.

El chat anterior «SCAVIUM Faucet - PhaseX - 43 - c6558 - Wallet Init - 1» llegó al límite. Se recuperaron sus intercambios relevantes y se contrastaron con el ZIP y los logs; no afirmar lectura de una transcripción completa.

## Solicitud vigente del usuario

Continuar la limpieza pendiente y entregar todo junto una sola vez. No confundir cierre de un subcorte con cierre de la limpieza general. No adelantar el trabajo de Wallet como si el usuario hubiera cambiado de tarea.

## Estado de 6569.4 ya aceptado

Retiró 15 U1000 productivos después de auditar sus reemplazos. El operador confirmó dos pasadas de 56 pruebas principales y 79 subpruebas con Go 1.24.13, integridad PASS de 28 archivos y nueva auditoría: Staticcheck 141→126, U1000 19→4.

GO_TEST_TIMEOUT=600s fue el override exitoso del operador. El default histórico sellado de 6569.4 siguió en 180s; no fue necesario modificarlo ni reescribir hashes. La corrida exitosa no contiene el fallo previo, por lo que no se atribuye una causa exacta a ese timeout.

## Resultado de implementación 6569.5

- 19/19 hallazgos accionables corregidos: 18 Staticcheck y una condición redundante exclusiva de gopls.
- 108/108 SA1012 clasificados individualmente como entradas nil deliberadas. Se conservan literales y aserciones; no se deshabilitan reglas ni se ocultan diagnósticos.
- 53/53 archivos de formato corregidos. Gofmt comprobó los 2710 archivos Go y no encontró pendientes.
- 69 archivos Go intervenidos; revisión de AST esperado 69/69. Solo dos son no test: HTTP 405 equivalente en el ejecutable histórico v 0 y formato del CLI check-various.
- Inventario focal fijo: 95 principales y 50 subpruebas por pasada, dos pasadas locales PASS, sin fallos ni omisiones.
- Nuevos defaults de pruebas/compilación: 600s/600s, separados y por unidad.
- Clasificador de 108 posiciones, justificación, guards y hashes; 34 pruebas Python. Verificador histórico .5 con siete pruebas de integridad; resultados finales en los logs de entrega.

La medición nueva de Staticcheck/gopls del operador queda pendiente de aplicar. Previsión: 108 SA1012 crudos en Staticcheck; 108 únicos gopls, 216 líneas si duplica por plataforma. El clasificador exige exactamente esos sitios y rechaza faltantes, extras o texto inválido. Source PASS no equivale a analizadores ejecutados: el modo local indica `analyzer_reports_checked=false` y `analyzers_executed=false`.

## Estado operativo recuperado, separado de DEV

Último TESTNET confirmado por el usuario: **6569.2 desplegado y activo**. La reparación histórica ya tiene **APPLY PASS, replay idempotente PASS y POST-APPLY PASS**. Documentos sellados antiguos que dicen pendiente no deben reabrir ese trabajo.

Piloto `sctest1` / `sctest1-pilot-1`: 2 SCTEST1 acreditados, 1 distribuido y 1 disponible. Gas contable: 600000000 acreditado, 51527000 consumido, 548473000 disponible, 248473000 de reserva liberada. Son confirmaciones recuperadas; no se consultó nuevamente el VPS durante la limpieza.

SCTEST1 está publicado como legacy, con distribución habilitada. Autoapprove=true fue confirmado en TESTNET. El registro legacy no prueba el alta provisional de un recurso nuevo. Las consultas owner 10/10 y la persistencia de metadatos de Wallet impl 24.1.1 aparecen en resúmenes previos recuperados; no afirmar revisión actual del repositorio Wallet ni ejecución Windows.

No repetir claims, depósitos, APPLY o despliegues para validar advertencias. Preservar el saldo disponible y los journals. Este incremental no realiza ninguna operación remota o financiera.

## Contratos e invariantes que siguen vigentes

- Dos frontends separados: administración global Faucet y autoservicio owner en Wallet.
- Catálogo público nuevo `/api/v1/catalog/tokens` y `/api/v1/catalog/campaigns`; el GET anterior `/tokens` conserva su semántica de distribución.
- Alta owner verificada con autoapprove puede publicar con `curation_status=provisional`, `published=true` y `distribution_enabled=false`. La curaduría es una decisión administrativa separada.
- GET owner con challenge fresco; mutaciones conservan request_key e intención al reintentar con firma/challenge nuevos. Un conflicto 409 no crea una nueva intención automáticamente.
- Besu/QBFT requiere hash publicado por RPC y header coherente de esa respuesta. No introducir fallback con Header.Hash/Block.Hash genéricos; Transaction.Hash mantiene su uso legítimo. Guard canónico obligatorio para cambios de identidad/fondos/recuperación.
- ACK ERC 20 vincula contrato/calldata y beneficiario/importe económico; gas real se liquida junto con el estado terminal en una transacción SQLite.
- Recuperar resultados HTTP inciertos por identidad durable; no crear claims para averiguar si hubo un commit.
- Histórico contable solo mediante herramientas auditadas y autorización concreta; no SQL manual, retransmisiones o borrado de journals.

## Entorno actual

DEV operador: Go 1.24.13, Staticcheck 2025.1.1/0.6.1, gopls v0.19.0. El módulo del ZIP declara Go 1.23.2, go-ethereum v1.15.11, sqlite v1.37.0 y x/sys v0.35.0. Las pruebas locales se ejecutan con el SDK Go 1.23.2 suministrado. No actualizar dependencias ni herramientas a latest.

## Protocolo de trabajo

Mantener Implementación 26 y numeración iterativa. Entregar ZIP parcial con solo rutas nuevas/modificadas, acumulativo respecto de la última base del usuario. Iterar realmente con implementación, revisión, pruebas focales y corrección antes de entregar. La suite integral permanece diferida.

Conservar manifiestos, preimágenes y prefijo histórico completo de phasex-impl26-static-implementation-audit.md. Usar copias independientes, nunca hardlinks. Formatear antes de sellar y verificar el ZIP final aplicado sobre base limpia. No alterar scripts sellados anteriores para arreglar tiempos de ejecución.

La referencia global histórica X.5 sigue en 82%/18%; no aumenta por limpiar warnings. Los dos RPC existentes y la segunda VPS Faucet pendiente son recursos diferentes. Los gates formales restantes PX6.1 se conservan según continuidad.

## Próximo paso

Aplicar 6569.5 una sola vez sobre DEV 6569.4, validar con el runner actual y regenerar los informes fijados del operador. La aceptación externa de este paquete es lo siguiente; el hito funcional de un registro provisional nuevo se conserva para después de esa aceptación y de la instrucción correspondiente.
