# Impl26 — iteraciones 1492–1495 — límite CORS de administración

Base: incremental acumulativo 1491 sobre corte 1471. Sin cambio de implementación 26.

## Hallazgo y alcance

`isCORSPublicPath` excluía `/api/v1/admin/` y descendientes, pero no el nombre exacto `/api/v1/admin`, que caía en la regla genérica `/api/`. Con una Origin configurada, el middleware añadía cabeceras CORS y respondía OPTIONS 204 para ese path, aunque la política declarada excluye el espacio administrativo. No se observó bypass de autenticación; el cambio corrige el límite CORS.

## Pasadas incrementales

- 1492: excluir el path administrativo exacto además del prefijo con separador.
- 1493: casos de regresión de límite de namespace; `administrator` y `administer` no son hijos de `admin`.
- 1494: GET y OPTIONS para el path privado siguen delegándose al siguiente handler, sin CORS.
- 1495: GET y OPTIONS públicos mantienen sus respuestas y cabeceras previas.

## Validación local real (Go 1.23.2)

Con `GOPATH=/mnt/data/go123offline GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`:

- `go test -count=1 -timeout 180s ./cmd/scavium-faucet/internal/httpapi ./cmd/scavium-faucet/internal/iputil ./cmd/scavium-faucet/internal/abuse`: PASS.
- `go test -race -count=1 -timeout 180s` para esos tres paquetes: PASS.
- Aceptación integral `verify-impl26-iter1396-full-acceptance.sh` del nuevo acumulativo: NO EJECUTADA.
- Proxy real, EVM real y certificación integral X.1–X.7: PENDIENTES.

## Continuidad

El incremental es acumulativo respecto del corte 1471; no aplicar todavía por decisión del usuario. No se modificaron `go.mod`, `go.sum` ni el ZIP independiente de dependencias. Se mantiene el estado histórico estimado 82%/18%, sin equiparar los testigos offline con certificación.
