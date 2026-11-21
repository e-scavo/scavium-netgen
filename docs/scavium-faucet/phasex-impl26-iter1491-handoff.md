# SCAVIUM Faucet impl26 — corte acumulativo 1491 (NO APLICAR TODAVÍA)

Base de usuario: ZIP completo iter1471. Acumulativo diferencial 1472–1491, incluye íntegramente los incrementales 1479, 1483 y 1487. No requiere aplicar intermedios. Mantener implementación 26.

## Hitos

- 1472–1479: trazabilidad y testigos offline, 20 de 46 mapeados; 0 completamente certificados.
- 1480–1483: validación de cabeceras IP de cliente.
- 1484–1487: canonicalización de IP forwarded y equivalencia literal del proxy.
- 1488: canonicalización de RemoteAddr válido (IPv6 y mapped IPv4).
- 1489–1490: rechazo de cabeceras XFF y X-Real-IP duplicadas para proxy confiable.
- 1491: pruebas de límites de confianza, fallback y regresión de XFF normal.

## Verificaciones reales

PASS `go test -count=1` y `go test -race -count=1` en `./cmd/scavium-faucet/internal/{iputil,httpapi,abuse}` con Go 1.23.2 offline. PASS `scripts/verify-impl26-iter1479-offline-coverage.sh`. PENDIENTES: aceptación integral 1396 en acumulativo 1491, proxy real, Wallet/browser, EVM finality/reorg, recuperación y certificación funcional X.1–X.7. Última aceptación 1396 confirmada por usuario: corte 1471 PASS. No afirmar PASS en 1491 sin ejecución.

## Entorno Go 1.23.2 y dependencias offline del proyecto

Buscar primero `scavium-go123-dependencies-impl26-v2.zip` en las fuentes compartidas; comprobar acceso real y extraer sus 166 módulos y metadatos `.mod` en el proxy/caché local. En este corte estuvo disponible y permitió pruebas offline con `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`. Si no se puede acceder a los bytes, pedir que se adjunte. No regenerar módulos, no cambiar go.mod/go.sum y mantener el ZIP de dependencias separado de los incrementales.

## Reglas y estado

Preservar prompt maestro y auditoría histórica, contratos ya probados y diferencial acumulativo desde 1471. Iterar varias pasadas antes de entregar; documentar resultados reales. No aplicar el ZIP hasta que el usuario lo decida. Estado global histórico 82% estimado, 18% restante; 20/46 testigos mapeados, 0/46 certificados. No equiparar evidencia offline con certificación funcional.


Corte de trabajo interno 1531 (NO APLICADO): cancelacion en fronteras persistentes; PASS focalizadas y race de cuatro paquetes; acceptance 1396 pendiente. Base acumulativa diferencial desde 1471. Dependencias offline Go 1.23.2 en ZIP separado.
