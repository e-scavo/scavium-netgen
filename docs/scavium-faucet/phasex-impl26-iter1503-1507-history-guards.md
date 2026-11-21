# Iteraciones 1503-1507 — historial persistente

- 1503: protección contra overflow de `offset + limit + 1` en la ruta legacy.
- 1504: fail-fast ante cancelación antes de la consulta.
- 1505: cancelación posterior a la consulta legacy, incluso si el adaptador devolvió éxito.
- 1506: cancelación posterior a la consulta paginada.
- 1507: prueba del límite representable y preservación de la paginación normal.

Pruebas focalizadas `go test` PASS; `go test -race` PASS en faucet/httpapi/iputil/abuse con Go 1.23.2 y dependencias offline. Aceptación integral 1396: pendiente. Ningún cambio de esquema ni de dependencias.
