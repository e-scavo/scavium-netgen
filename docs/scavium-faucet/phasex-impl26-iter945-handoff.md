# CORTE DE CONTINUIDAD — SCAVIUM Faucet PhaseX impl26 iter945

## Base, entrega y siguiente paso

- **Base confirmada aplicada:** 944, archivo completo `scavium-netgen-phaseX.impl26.iter931-944(1).zip` (SHA256 `4e1bfe6dcb48cb5fc02b6a701b03cb78b29d3ca112820109cef4b1ce65f9115d`). ZIP leído, extraído y CRC PASS en este corte.
- **Iteración 945:** exclusivamente handoff/documentación; **sin modificación productiva ni nuevos tests Go**. El ZIP incremental 945 contiene solo los documentos nuevos y la actualización de auditoría. No confundirlo con implementación funcional de un RPC real.
- **Siguiente incremento:** 946 si el usuario aplica 945; de lo contrario 946 acumulativo sobre 944. **Implementación sigue siendo 26.**
- **Próxima tarea:** aceptación con nodo EVM local de transacción efectivamente aceptada y respuesta RPC perdida, crash/restart, SQLite, sucesores concurrentes, reorg/finality y no rebroadcast/doble payout.

## Verificaciones del usuario en 944

`bash scripts/verify-impl26-iter944.sh`: test SQLite 30x PASS (166.348s); race 3x PASS (17.844s); chain anterior PASS (0.716s); SQLite anterior PASS (52.056s); `go mod verify` PASS; `go vet ./...` completó sin error; suite `go test -count=1 -timeout 300s ./...` PASS en todos los paquetes con pruebas, SQLite 243.503s. El reporte es **del usuario**. No se ejecutaron tests Go locales para el 945 documental.

## Entorno Go 1.23.2 y dependencias offline del proyecto

El proyecto dispone de `scavium-go123-dependencies-impl26-v2.zip` como fuente compartida, con **166 módulos Go** y metadatos de resolución, incluidos `.mod` históricos. Antes de probar:

1. Buscar el ZIP primero en **Fuentes compartidas** de SCAVIUM Faucet y verificar acceso REAL a sus bytes, apertura y extracción; la presencia en un listado no demuestra disponibilidad.
2. Si es accesible, extraerlo y localizar `cache/download` (proxy de módulos), sin incorporar el ZIP ni sus módulos al incremental de código.
3. Preparar caché extraída con `GOMODCACHE=/ruta/cache-go GOPROXY=file:///ruta/dependencias/cache/download GOSUMDB=off GOTOOLCHAIN=local go mod download`; después ejecutar pruebas con `GOMODCACHE=/ruta/cache-go GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`. Sustituir rutas por las efectivas, no asumir que `cache/download` es por sí solo un `GOMODCACHE` poblado.
4. Si no se puede acceder al ZIP completo, solicitar al usuario que lo adjunte **antes** de ejecutar pruebas que requieran dependencias ausentes. No regenerar ni volver a solicitar los 166 módulos si el compartido funciona.
5. Mantener **Go 1.23.2** y el `go.mod` del ZIP 944 (`go 1.23.2`). No actualizar `go.mod`, `go.sum` ni dependencias sin necesidad y autorización; no asumir que versiones antiguas del proyecto (`go 1.24`) siguen vigentes.
6. Documentar resultados de pruebas de forma separada: **PASS local**, **PASS reportado por usuario**, **FAIL** y **PENDIENTE/NO EJECUTADO**. No transformar pruebas parciales en aceptación general.


## Estado, riesgos y porcentajes

La prueba 944 ejecuta emisor y SQLite productivos con terminación real del subproceso en el límite de `SendTransaction`, **pero RPC es un doble de prueba**. No hay demostración de aceptación por nodo EVM vivo ni certificación de reorg/finality y aceptación transversal X.1–X.7. Priorizar riesgos de doble payout y estados inciertos. Estimaciones históricas: journal 97%, concurrencia 96%, reorg/finality 95%, X.5 97%, PhaseX 82%. Pendientes respectivos 3%, 4%, 5%, 3%, 18%; no son medición objetiva.

## Política de ZIP y pruebas

Un solo ZIP incremental con archivos realmente cambiados respecto de la última base aplicada, iteraciones internas acumulativas múltiples, auditoría actualizada y PASS/FAIL/PENDIENTE distinguidos. Verificar formato, test, race, vet, módulos, integridad ZIP cuando sea posible. Si falta acceso a dependencias, solicitar archivo; no inventar PASS. No desplegar ni usar mainnet. Ver prompt maestro 945 y documentos históricos del repo.


Corte de trabajo interno 1531 (NO APLICADO): cancelacion en fronteras persistentes; PASS focalizadas y race de cuatro paquetes; acceptance 1396 pendiente. Base acumulativa diferencial desde 1471. Dependencias offline Go 1.23.2 en ZIP separado.
