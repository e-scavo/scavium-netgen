# Aceptación documental — Iteración 945 — Implementación 26

**Objeto:** consolidación de prompt maestro autocontenido y handoff de transición de chat. No se añade comportamiento productivo ni regresión Go. Se leyó y extrajo el ZIP completo 944 del usuario, y se verificó integridad ZIP. SHA256 de fuente: `4e1bfe6dcb48cb5fc02b6a701b03cb78b29d3ca112820109cef4b1ce65f9115d`.

**PASS reportado por usuario en 944:** verificador 944 completo, incluidas regresiones repetidas, `-race`, `go mod verify`, `go vet ./...` y suite completa. **PASS local 945:** inspección de ZIP, documentación, diff e integridad de paquete. **NO EJECUTADO local 945:** Go tests, race, vet, E2E EVM. **FAIL:** ninguno observado en estas verificaciones documentales.

## Entorno Go 1.23.2 y dependencias offline del proyecto

El proyecto dispone de `scavium-go123-dependencies-impl26-v2.zip` como fuente compartida, con **166 módulos Go** y metadatos de resolución, incluidos `.mod` históricos. Antes de probar:

1. Buscar el ZIP primero en **Fuentes compartidas** de SCAVIUM Faucet y verificar acceso REAL a sus bytes, apertura y extracción; la presencia en un listado no demuestra disponibilidad.
2. Si es accesible, extraerlo y localizar `cache/download` (proxy de módulos), sin incorporar el ZIP ni sus módulos al incremental de código.
3. Preparar caché extraída con `GOMODCACHE=/ruta/cache-go GOPROXY=file:///ruta/dependencias/cache/download GOSUMDB=off GOTOOLCHAIN=local go mod download`; después ejecutar pruebas con `GOMODCACHE=/ruta/cache-go GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`. Sustituir rutas por las efectivas, no asumir que `cache/download` es por sí solo un `GOMODCACHE` poblado.
4. Si no se puede acceder al ZIP completo, solicitar al usuario que lo adjunte **antes** de ejecutar pruebas que requieran dependencias ausentes. No regenerar ni volver a solicitar los 166 módulos si el compartido funciona.
5. Mantener **Go 1.23.2** y el `go.mod` del ZIP 944 (`go 1.23.2`). No actualizar `go.mod`, `go.sum` ni dependencias sin necesidad y autorización; no asumir que versiones antiguas del proyecto (`go 1.24`) siguen vigentes.
6. Documentar resultados de pruebas de forma separada: **PASS local**, **PASS reportado por usuario**, **FAIL** y **PENDIENTE/NO EJECUTADO**. No transformar pruebas parciales en aceptación general.


**Pendientes:** nodo EVM real local aceptando transacción con respuesta perdida; recuperación tras reinicio; sucesores concurrentes; reorg/finality; X.1–X.7; evidencia y matriz de aceptación. **Avance estimado histórico:** X.5 97%, PhaseX 82%. Aplicar ZIP 945 solo para incorporar el handoff; no es necesario para corregir código.
