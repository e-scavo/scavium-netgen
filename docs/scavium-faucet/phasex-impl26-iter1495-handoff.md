# Continuidad SCAVIUM Faucet — impl26, acumulativo 1495

Base aplicada por usuario: 1471. Acumulativo de trabajo no aplicado: 1495, incluye 1472–1491 y nuevos hitos 1492–1495. **No solicitar aplicar todavía**: el usuario desea reunir más hitos.

Cambios nuevos: `httpapi/cors.go`, regresiones `cors_iter1492_1495_test.go`, auditoría histórica y documento del hito. Pruebas locales `httpapi`, `iputil`, `abuse` y race PASS. Aceptación integral 1396 de 1495 pendiente. No alterar implementación 26, `go.mod`, `go.sum` ni las dependencias.

## Entorno Go 1.23.2 y dependencias offline del proyecto

Buscar primero en las Fuentes compartidas `scavium-go123-dependencies-impl26-v2.zip`; verificar acceso real a bytes y extracción, no asumir disponibilidad por figurar en Fuentes. Si está accesible, restaurar la caché/proxy local de módulos y verificar offline con `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`. Si no está accesible, pedir que lo adjunten antes de ejecutar tests dependientes. No regenerar los 166 módulos ni actualizar dependencias sin necesidad. Mantener este ZIP separado de los incrementales y registrar PASS/FAIL/PENDIENTE explícitamente.

Pendientes: contratos X.1–X.7 (46 inventariados, 20 testigos offline individuales al corte 1479, 0 certificaciones completas), Wallet/navegador, EVM/finality/reorg, recuperación, aceptación integral 1396 del nuevo acumulativo, pruebas proxy real. Avance global histórico 82%, restante 18%, sin nueva medición.


Corte de trabajo interno 1531 (NO APLICADO): cancelacion en fronteras persistentes; PASS focalizadas y race de cuatro paquetes; acceptance 1396 pendiente. Base acumulativa diferencial desde 1471. Dependencias offline Go 1.23.2 en ZIP separado.
