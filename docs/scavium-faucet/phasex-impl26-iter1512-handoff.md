# SCAVIUM Faucet PhaseX impl26 - corte acumulativo 1512

**Base para aplicar:** repositorio completo iter1471. El diferencial acumulativo 1512 incluye todas las modificaciones desde 1472 hasta 1512, reemplaza los ZIP intermedios y no se debe aplicar todavia segun decision del usuario.

## Trabajo 1508-1512

- 1508-1510: `InMemoryReadService.AddressHistory` respeta cancelacion y deadline antes y durante la preparacion del historial. Se preserva el offset ajustado al largo de la lista cuando el offset supera el total.
- 1511-1512: `PersistentReadService.runtimeTokens` comprueba el contexto aun cuando solo se utiliza el catalogo estatico. Regresiones de cancelacion, deadline y respuesta normal.
- Tests nuevos PASS; suites faucet, httpapi, abuse PASS con Go 1.23.2 offline. Race focalizado faucet TIMEOUT (no validado). Aceptacion completa 1396 pendiente.

## Entorno Go 1.23.2 y dependencias offline del proyecto

Buscar primero `scavium-go123-dependencies-impl26-v2.zip` entre Fuentes del proyecto y comprobar que sus bytes estan accesibles. Contiene 166 modulos y metadatos `.mod`; extraer el arbol `cache/download` a `GOPATH/pkg/mod/cache/download`. Ejecutar con `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local` y Go 1.23.2. Si no se puede acceder al ZIP, solicitar adjuntarlo antes de intentar pruebas con dependencias faltantes. No actualizar go.mod/go.sum ni regenerar los 166 modulos. Mantener el ZIP de dependencias separado del diferencial.

## Pendientes

46 contratos PhaseX inventariados, 20 testigos individuales offline, 26 sin mapeo, 0 certificados integralmente. Aceptacion funcional Wallet/navegador, EVM/finality/reorg, recuperacion y X.1-X.7 pendientes. Avance global 82%/18% solo estimacion historica, sin nueva cuantificacion. No aplicar incremental hasta acumular mas hitos. Mantener reglas historicas de implementacion 26, audit trail, pruebas, compatibilidad y ZIP solo de archivos intervenidos.


Corte de trabajo interno 1531 (NO APLICADO): cancelacion en fronteras persistentes; PASS focalizadas y race de cuatro paquetes; acceptance 1396 pendiente. Base acumulativa diferencial desde 1471. Dependencias offline Go 1.23.2 en ZIP separado.
