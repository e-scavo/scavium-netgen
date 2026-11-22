# SCAVIUM Faucet — Corte 1801 y próxima tarea 1802+

## Corte validado 1801 — 22 de noviembre de 2026

- **Implementación fija:** 26; proyecto único `scavium-netgen` / SCAVIUM Faucet PhaseX.
- **Base instalada y probada por el usuario:** incremental acumulativo 1620–1801 aplicado sobre 1619. **Siguiente iteración de código: 1802**. No volver a aplicar el diferencial 1620–1801 ni reabrir 1619.
- **Fuente de verdad del siguiente chat:** ZIP completo subido por el usuario `scavium-netgen-phaseX.impl26.iter1620-1801.zip`, SHA-256 `7e2de693e8c32cadd35137a98f4fc169ca706df2c98a086c7c4c9fccede946ea`. Inspección local: 1.964 entradas ZIP, CRC PASS. El ZIP de código completo tiene prioridad sobre ZIPs incrementales antiguos y sobre resúmenes narrativos.
- **Regresión del verificador:** `bash scripts/verify-impl26-iter1726-package-matrix-regression.sh` — PASS (resume, mutation rejection, concurrent verifier rejection), ejecución del usuario.
- **Matriz por paquetes:** `bash scripts/verify-impl26-iter1722-package-matrix.sh normal` — PASS 30/30; modo `race` — PASS 30/30; ejecución del usuario.
- **Aceptación integral offline:** `bash scripts/verify-impl26-iter1576-resumable-full-acceptance.sh` — PASS reportado por el usuario. En cada modalidad 30 paquetes y **3.707 tests/subtests**. Transversales y SIGKILL multiproceso PASS; Owner COMMIT 4 escenarios más harness hijo ×3 PASS. Archivos `normal/acceptance.pass`, `race/acceptance.pass` y `acceptance.pass` presentes según `ls` del usuario.
- **Inventario contractual:** 46 contratos; 42 testigos offline individuales; **0/46 formalmente certificados end-to-end**. PASS de la aceptación offline **no** equivale a certificación RPC real, wallet/navegador, fondos, finality/reorg reales ni autoridad on-chain real.
- **Estimación funcional histórica:** 82% implementado / 18% pendiente; no recalcular sin auditoría por contrato. Faltan cuatro testigos: PX1.1, PX1.2, PX1.3, PX6.1 (según inventario previo; confirmar en fuentes actuales).
- **Estado de esta entrega documental:** no hay cambios Go productivos adicionales ni pruebas Go locales repetidas; las evidencias anteriores son del usuario.

## Entorno Go 1.23.2 y dependencias offline del proyecto

**Regla obligatoria, aditiva y permanente.** El proyecto declara `go 1.23.2`. El archivo compartido `scavium-go123-dependencies-impl26-v2.zip` contiene, según el inventario del proyecto, 166 módulos y metadatos de resolución, incluidos `.mod` históricos. Este archivo **no forma parte** de los incrementales de código.

1. Buscar primero el archivo entre las **Fuentes compartidas** del proyecto SCAVIUM Faucet; no asumir que su aparición en la lista garantiza acceso al contenido.
2. Verificar acceso efectivo a los bytes, integridad ZIP y extracción antes de usarlo. El archivo fue accesible en el chat del corte 1801, pero el próximo chat debe comprobarlo de nuevo.
3. Restaurar `cache/download/` en un caché/proxy local aislado. Para materializar módulos puede usarse inicialmente `GOPROXY=file:///ruta/cache/download GOSUMDB=off GOTOOLCHAIN=local go mod download`, ajustando rutas a la estructura extraída. Para las pruebas offline definitivas, **`GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`**, con `GOMODCACHE` configurado y dependencias ya materializadas. No utilizar red.
4. Si no hay acceso a los bytes o faltan dependencias, pedir al usuario que adjunte el ZIP antes de intentar pruebas que las necesiten.
5. Mantener compatibilidad Go 1.23.2; no actualizar innecesariamente `go.mod`, `go.sum`, toolchain ni módulos.
6. Mantener el ZIP de dependencias **separado** de los ZIP incrementales de implementación.
7. No regenerar ni solicitar nuevamente los 166 módulos si el archivo compartido está accesible y funciona.
8. Documentar pruebas con origen, comando y estado exacto **PASS / FAIL / PENDIENTE / INTERRUMPIDO**. Distinguir pruebas aportadas por el usuario de ejecuciones locales.

## Pendientes y orden de trabajo desde 1802

1. Auditar el inventario de 46 contratos y los cuatro sin testigo individual (PX1.1, PX1.2, PX1.3, PX6.1); revisar primero la documentación de alcance para evitar crear testigos ficticios o certificar por analogía.
2. Cerrar funcionalmente **fencing y recuperación multiproceso**: lease/owner epoch, persistencia de intentos firmados, SIGKILL entre commit y broadcast, idempotencia ante reinicios y rechazo de reenvío con evidencia de transacción.
3. Auditar y probar **paridad SQLite/in-memory** de las transiciones y semántica de errores; no degradar garantías de SQLite para igualar una implementación débil.
4. **Finality/reorg:** evidencia canónica de receipt/bloque, confirmaciones, reorganizaciones, reconciliación, nonce y prohibición de doble payout.
5. **Autoridad on-chain X.7:** origen RPC confiable, rol autorizado, revocación, activación verificada y pruebas adversariales; separar simulación offline de prueba real.
6. Validar contratos X.1–X.7 y documentación API/OpenAPI, configuración y frontend con trazabilidad de requisitos; repetir aceptación integral normal/race/offline tras cambios.

**Próxima tarea concreta:** en el nuevo chat, abrir el ZIP completo 1801, leer reglas y auditoría, extraer inventario actual de los cuatro contratos sin testigo y seleccionar un cierre funcional real de 1802+; implementar **varias iteraciones internas verificables**, pruebas adversariales y un solo ZIP diferencial acumulativo 1802–N. No limitarse a endurecimientos aislados cuando hay contratos de mayor alcance abiertos. **No pedir al usuario aplicar** hasta acumular hitos sustantivos; indicarlo expresamente al entregar.

## Criterios de aceptación para la próxima entrega

- Cambios productivos reales en más de un hito, con diffs auditables y tests adversariales.
- Evidencia de test PASS/FAIL/PENDIENTE, sin equiparar suites focalizadas a aceptación integral.
- Verificar integridad y trazabilidad de ZIP acumulativo diferencial 1802–N sobre el ZIP completo 1801.
- Mantener documentación técnica en `docs/scavium-faucet/` y actualizar el inventario contractual sin alterar cifras arbitrariamente.
- **No aplicar el nuevo incremental** hasta que el asistente lo indique expresamente después de acumular suficientes hitos.
