# Continuidad SCAVIUM Faucet — impl26 / corte propuesto 1479

Repositorio `scavium-netgen`; implementación 26 INMUTABLE. Base completa del usuario: ZIP acumulativo 1471, validado por el usuario con `bash scripts/verify-impl26-iter1396-full-acceptance.sh` (PASS). Incremental 1474 previo: 15 testigos; no consta ejecución de 1474 en el entorno del usuario. Este bloque diferencial 1475–1479 se preparó sobre 1471+1474, con 20 testigos y auditoría actualizada. El usuario debe aplicar el ZIP final acumulativo sobre 1471; no aplicar 1474 por separado después.

## Entorno Go 1.23.2 y dependencias offline del proyecto

1. Buscar primero `scavium-go123-dependencies-impl26-v2.zip` en las Fuentes compartidas de SCAVIUM Faucet.
2. Verificar acceso a los bytes y capacidad de extracción; una referencia listada no prueba accesibilidad.
3. El archivo aporta 166 módulos y metadatos, incluidos `.mod` históricos. Si está accesible, extraer `cache/download/` en una caché local aislada, por ejemplo `$GOPATH/pkg/mod/cache/download/`; ejecutar `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local` con Go 1.23.2. El proxy local es el caché Go de descarga ya restaurado; no habilitar acceso a Internet.
4. Si no es accesible, solicitar el ZIP al usuario antes de intentar pruebas que dependan de módulos ausentes.
5. No actualizar `go.mod`, `go.sum`, toolchain ni dependencias innecesariamente.
6. Mantener ZIP de dependencias separado de ZIP incrementales.
7. No regenerar ni volver a solicitar los 166 módulos si la fuente compartida funciona.
8. Documentar pruebas con estados reales PASS, FAIL y PENDIENTE/TIMEOUT.

## Contrato de continuidad

Conservar las reglas del prompt maestro `scavium-faucet-impl26-iter1050-master-prompt.md` y los handoffs 1050 y 1285; leer código, `.agent/rules.md`, matriz de 46 contratos, auditoría estática y documentos X.7. Nunca inventar el texto literal de un prompt original no recuperado. Iterar varias veces internamente antes de entregar un solo ZIP diferencial con archivos nuevos o modificados. No cambiar contratos existentes unilateralmente, no introducir envíos EVM reales, no activar producción, no usar Git en el repositorio del usuario. Actualizar auditoría histórica, informar pendientes y estimaciones no certificadas. No confundir suite Go verde con aceptación X.1–X.7.

## Evidencia y próximos pasos

1471: aceptación offline completa PASS según usuario (30 paquetes, 3102 tests/subtests en normal y race, pruebas SIGKILL). 1475–1479: testigos 20/46 PASS local, cuatro paquetes Go PASS local; race focalizado TIMEOUT de herramienta, aceptación completa pendiente. Mantener avance global histórico 82%/18%; 0 contratos certificados integralmente. Próxima prioridad: pruebas de integración funcional reales o controladas y correcciones productivas justificadas por fallos reproducibles, no solo ampliar testigos.


Corte de trabajo interno 1531 (NO APLICADO): cancelacion en fronteras persistentes; PASS focalizadas y race de cuatro paquetes; acceptance 1396 pendiente. Base acumulativa diferencial desde 1471. Dependencias offline Go 1.23.2 en ZIP separado.
