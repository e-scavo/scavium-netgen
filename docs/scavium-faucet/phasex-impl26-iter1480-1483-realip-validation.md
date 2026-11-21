# Iter1480–1483 — validación de identidad IP detrás de proxy confiable

Base: repositorio completo 1471 con incrementales acumulados hasta 1479. Se conserva impl26 y Go 1.23.2; no se modifican go.mod, go.sum ni dependencias.

## Hallazgo productivo

`internal/iputil.RealIP` devolvía sin validar el primer valor de `X-Forwarded-For` o `X-Real-IP` cuando `RemoteAddr` coincidía con `trustedProxy`. Esa cadena se utiliza en `internal/httpapi/handler.go` para `RemoteIP` y en `internal/httpapi/logging.go`. Valores no IP como `unknown` o `attacker` podían contaminar auditoría y agrupación de abuso. No se afirma explotación confirmada.

## Cambios acumulados

- 1480: exigir `net.ParseIP` para el primer valor XFF, sin saltar a elementos posteriores de una cadena malformada.
- 1481: aplicar la misma validación a X-Real-IP; si ambos encabezados son inválidos, utilizar la IP del peer inmediato.
- 1482: mantener la semántica de confianza exacta del peer y comprobar compatibilidad IPv6.
- 1483: manejar petición nula y verificar que un peer no confiable no pueda falsificar IP mediante cabeceras.

El retorno de una IP válida conserva su representación textual original, para minimizar cambios de compatibilidad en registros y claves existentes. El comportamiento anterior para cabeceras inválidas cambia intencionalmente a fallback seguro. La aplicación sigue confiando en que el reverse proxy **sobrescriba** las cabeceras recibidas del exterior; si el proxy agrega sin sanear, el primer XFF podría ser controlado por el cliente. No se ha implementado ni se presume una cadena de proxies confiables.

## Evidencia ejecutada en el entorno de autoría

- `GOPATH=/mnt/data/go123offline GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/httpapi ./cmd/scavium-faucet/internal/iputil ./cmd/scavium-faucet/internal/abuse`: PASS.
- Misma selección con `go test -race -count=1 -timeout=180s`: PASS.
- Nuevas regresiones de 1480–1483 incluidas en `iputil_iter1480_1483_test.go`: PASS.
- Aceptación completa 1396 sobre el nuevo corte: PENDIENTE. Integración con proxy real: PENDIENTE. Certificación X.1–X.7: PENDIENTE.

Avance global 82%/18% sigue siendo estimación histórica; 20/46 testigos individuales mapeados, 0 contratos certificados integralmente. No convertir este arreglo puntual en un porcentaje de cierre adicional.
