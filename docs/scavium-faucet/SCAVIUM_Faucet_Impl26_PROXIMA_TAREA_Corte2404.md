# SCAVIUM Faucet — PRÓXIMA TAREA — Impl26 / desde 2405

## Estado validado al corte 2404 (24/11/2026)

- **Fuente de verdad:** ZIP completo del usuario `scavium-netgen-phaseX.impl26.iter2404.zip` (repositorio con carpeta raíz `scavium-netgen/`), integridad ZIP PASS. SHA-256: `3b53d4840d558ea9e8e2fdacc52b71877bb29bd6c26944345f91285561cff672`. El usuario confirma aplicado **2404** sobre 2403. **Próxima iteración 2405**; mantener **implementación 26** sin renumerar.
- **No reaplicar** diferenciales 2243–2404; el ZIP completo 2404 es la nueva base de trabajo para el próximo chat. Los ZIP futuros deben contener **solo archivos nuevos/intervenidos respecto de 2404**, con rutas correctas y sin archivos sin modificar. Si el usuario entrega nueva base, esa pasa a ser fuente de verdad.
- Evidencia aportada por el usuario: `verify-impl26-iter2136-stuck-inventory.sh` PASS; `verify-impl26-iter2120-acceptance.sh` PASS; `verify-impl26-iter2400-sqlite-partition.py --batch-size 25 --timeout 900` PASS **1362 pruebas principales, 55/55 lotes**; `verify-impl26-iter1576-resumable-full-acceptance.sh` PASS fase normal **30 paquetes / 4590 tests/subtests**, pero **FAIL/INTERRUMPIDO en fase race SQLite** sobre 2403; `go test -count=1 -timeout=1800s ./...` PASS global sobre 2403 (SQLite 372.708 s); `go test -race -count=1 -timeout=1800s ./...` FAIL sobre 2403 en `TestRecovery905RestartedUnknownReorgAndCanonicalResolution/provider-outage` por `reconciliation fence stale, expired or corrupt` (SQLite 1141.106 s).
- Corrección **2404**: TTL del fixture de test 905 de **15 s a 90 s**; sin cambios productivos. Prueba focalizada con race PASS, diez repeticiones PASS (evidencia del asistente en chat anterior). **Evidencia final del usuario sobre 2404:** `source scripts/impl26-offline-env.sh; go test -race -count=1 -timeout=1800s ./...` **PASS global**, SQLite **966.768 s**, admin 105.281 s, app 85.103 s, faucet 143.699 s; restantes paquetes con tests PASS. No se reportan fallos. El usuario no repitió suite normal sobre 2404, y no es necesario atribuirla falsamente al nuevo corte.
- `go vet ./...`: **PENDIENTE**. Aceptación formal E2E X.1–X.7, blockchain/Wallet real, despliegues y fondos: **NO EJECUTADOS**; prohibidos sin cierre de implementaciones y autorización del usuario. Inventario histórico 46 contratos / 42 testigos offline / **0 contratos certificados formalmente E2E**, a reconciliar con matriz actual.
- Estimación histórica **82% completado / 18% pendiente**, orientativa y no recalculada por cantidad de tests. La suite PASS no equivale a certificación integral ni cierre productivo. **Decisión: 2404 validado como corte de desarrollo y apto para continuar en chat nuevo; NO declarar listo para producción.**

## Próxima tarea — desde 2405

1. Partir exclusivamente del ZIP completo aplicado `scavium-netgen-phaseX.impl26.iter2404.zip`. Inspeccionar `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md`, `phasex-extensions-roadmap.md`, `phasex-impl26-iter1227-1229-crossphase-acceptance-matrix.md`, handoffs 2242–2404 y `.agent` si existe. Reconciliar cobertura con contratos X.1–X.7 y testigos faltantes PX1.1/PX1.2/PX1.3/PX6.1. Evitar reabrir el fallo 905 ya resuelto sin nueva evidencia.
2. Ejecutar `go vet ./...` (pendiente), analizar hallazgos reales, reparar con pruebas. Revisar la **brecha entre 42 testigos offline y 46 contratos**, la certificación formal pendiente y la matriz de aceptación; seleccionar un bloque de producción verdaderamente pendiente y avanzar de extremo a extremo.
3. Priorizar cierre productivo integrado de X.7: recuperación multiproceso, journal firmado/Ack, lease/fencing durante RPC/commit, crash/SIGKILL/restart, idempotencia/no doble pago, finality/reorg, canonicalidad y atomicidad. Verificar cobertura existente antes de agregar duplicados; probar fallos reales, no solo fixtures.
4. Continuar X.1–X.6, paridad SQLite/in-memory, API/config/OpenAPI/frontend y evidencia de contratos. Separar validación automatizada offline de aceptación E2E real. Proponer protocolo de certificación sin ejecutar fondos ni despliegues reales.
5. Iterar múltiples veces con cambios acumulativos, actualizar auditoría sin truncar y generar un único ZIP **2405–N diferencial respecto de 2404**, más documentos de continuidad. Ejecutar pruebas focalizadas normal/race y las globales al cierre si es viable; informar exactamente PASS/FAIL/PENDIENTE, decisión de aplicación y porcentaje.

## Entorno Go 1.23.2 y dependencias offline del proyecto

- El archivo compartido `scavium-go123-dependencies-impl26-v2.zip` contiene 166 módulos Go y metadatos de resolución, incluidos `.mod` históricos. **Buscar primero en Fuentes compartidas del proyecto SCAVIUM Faucet**. Comprobar acceso real a bytes, CRC, integridad y extracción; aparecer listado NO garantiza acceso.
- Si accesible, extraer en un directorio aislado y restaurar usando un proxy local de módulos Go (por ejemplo `GOPROXY=file:///RUTA/cache/download GOSUMDB=off GOTOOLCHAIN=local GOMODCACHE=/RUTA/cache go mod download`); después verificar con `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`, ajustando las rutas al contenido real del ZIP. Ejecutar `source scripts/impl26-offline-env.sh` cuando corresponda y comprobar `go version` y `go env GOMODCACHE`.
- Si el archivo compartido no es accesible, solicitar que se adjunte antes de intentar pruebas que requieran dependencias faltantes. No regenerar ni volver a pedir los 166 módulos si el ZIP compartido funciona. Mantener el ZIP de dependencias **separado** de incrementales.
- Conservar compatibilidad **Go 1.23.2**. No actualizar `go.mod`, `go.sum`, toolchain ni dependencias sin justificación y autorización.
- Registrar siempre evidencia real de pruebas, origen (usuario o asistente) y estado `PASS`, `FAIL`, `PENDIENTE`, `NO EJECUTADO` o `INTERRUMPIDO`.

## Contrato de trabajo inmutable

1. SCAVIUM Faucet PhaseX, repo `scavium-netgen`, **implementación 26 inmutable**. Leer ZIP completo actual, auditoría y handoffs antes de editar. No mezclar SCAVIUM Wallet u otros proyectos.
2. **Iteraciones internas reales, numerosas, acumulativas** sobre el mismo árbol: inspeccionar código, reproducir defecto, corregir producción cuando corresponda, agregar/regresar pruebas, verificar normal y `-race`, iterar hasta cerrar un bloque sustantivo. No inventar números ni PASS; informar hitos comprobados mientras se avanza.
3. Entregar **un solo ZIP incremental diferencial** respecto del **último ZIP completo aplicado (2404)**, con únicamente archivos nuevos o modificados, rutas relativas al repo y sin carpeta raíz extra, dependencias, secretos ni artefactos. Si se entrega acumulativo por necesidad, distinguir explícitamente de diferencial. CRC/SHA-256 y verificación de diff obligatorios.
4. Mantener `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md` **append-only**, preservando todos los bytes históricos; registrar hallazgos, decisiones, tests y límites. Generar handoff y próxima tarea. No repetir la pérdida de auditoría posterior a 1619.
5. Preservar **fail closed**, no doble payout, journal durable, atomicidad, idempotencia, canonicalidad EVM, finality/reorg, autoridad de lease/fencing, owner/generation monotónicos, nonce, hash, chain ID, sender, recipient, cantidad y UTC/nanosegundos. No usar `julianday('now')` como autorización temporal donde se exige precisión Go. No relajar controles productivos para pasar tests.
6. Ejecutar pruebas offline con Go 1.23.2 y dependencias compartidas; pruebas reales con blockchain/Wallet/fondos/despliegues **solo después de completar implementaciones y con autorización expresa**.
7. Informar porcentajes como estimaciones, pendientes concretos y decisión **APLICAR / NO APLICAR**. No pedir al usuario repetir suites ya PASS sin necesidad técnica. Preparar continuidad antes de agotar el chat.

---

# PRÓXIMA TAREA HISTÓRICA 2242 ÍNTEGRA

# SCAVIUM Faucet — PRÓXIMA TAREA — Impl26 / corte 2242

## Corte vigente — 24/11/2026

- Proyecto SCAVIUM Faucet / PhaseX, repo `scavium-netgen`, implementación **26 inmutable**. Base completa aplicada y validada por el usuario: **2242**. Próxima iteración de código: **2243**. La mención 2136 al inicio del mensaje de cierre se interpreta como errata por los resultados y el ZIP 2242.
- Fuente de verdad: `scavium-netgen-phaseX.impl26.iter2239-2242.zip`, 2420 entradas, CRC PASS, SHA-256 `e731a93fb0f761a50cc9d4fec39c0efd02a208260113b906d8d4e6ff109c93ed`. Contiene el repositorio completo, no solo el diferencial. No reaplicar 2137–2234, 2235–2239 ni 2240–2242.
- El ZIP documental de cierre 2242 contiene exclusivamente los cuatro documentos nuevos/modificados de este cierre; aplicar sobre 2242 sin cambiar código. Los futuros diferenciales parten de esta base documental y productiva.
- Estimación histórica 82% implementado / 18% pendiente, orientativa, no recalculada por tests. Inventario histórico 46 contratos, 42 testigos offline, faltantes PX1.1/PX1.2/PX1.3/PX6.1 sujetos a revisión; 0/46 certificados formalmente E2E. No confundir PASS general con certificación.
- Las instrucciones vigentes de este corte prevalecen sobre números de base, próximos pasos y estados históricos reproducidos literalmente abajo. Todas las demás reglas previas siguen vigentes.

## Evidencia de aceptación del usuario

| Comando | Resultado |
|---|---|
| `source scripts/impl26-offline-env.sh` | PASS en la sesión del usuario; no demuestra selección automática desde PATH antiguo en una sesión nueva |
| `bash scripts/verify-impl26-iter2239-stabilization.sh` | PASS SQLite normal 35.383s, race 50.714s; sin error visible del verificador |
| `bash scripts/verify-impl26-iter2136-stuck-inventory.sh` | PASS chain/faucet y race seleccionado |
| `bash scripts/verify-impl26-iter2120-acceptance.sh` | PASS chain/faucet/SQLite seleccionado normal y race |
| `CONTINUE_ON_FAILURE=1 BATCH_SIZE=50 TEST_TIMEOUT=300s BATCH_LOG_DIR=logs/impl26-2242-sqlite bash scripts/verify-impl26-iter2089-sqlite-complete.sh` | PASS 1286/1286 pruebas listadas, 26/26 lotes |
| `go test -count=1 -timeout=1800s ./...` | PASS global; SQLite 330.436s |
| `go test -race -count=1 -timeout=1800s ./...` | PASS global; SQLite 860.452s |
| `go vet ./...` | PENDIENTE, no aportado |
| Blockchain/Wallet real, despliegues, fondos | NO EJECUTADO, diferido |

Archivo `impl26-2242-sqlite-suite-logs.zip`: CRC PASS, 52 entradas, 26 logs y 26 marcadores .pass, todos los logs contienen salida ok. Lotes 551–600 y 601–650 PASS (43.787s y 5.672s). Las suites globales corresponden a texto de terminal aportado por el usuario, no a ejecuciones del asistente en este cierre. No se ejecutaron pruebas Go nuevas en este cierre documental. La suite ya no alcanza el timeout histórico, sin demostrar una causa única del timeout. La corrección de fixtures/tiempos no certifica heartbeat productivo ni elimina la necesidad de pruebas adversariales.

## Aprendizajes 2137–2242 y contrato reforzado

- 2137–2234: endurecimiento watcher, evidencia EVM, inventario, journal/Ack, fencing, autoridad de callbacks, atomicidad y manual review. Consultar cronología íntegra del audit estático y handoffs WIP; los estados WIP anteriores quedaron superados por aplicación del usuario. 2228–2234: fijar owner/generation y expiry monotónica, pérdida irreversible dentro de un batch, no aceptar ABA ni expiry cero o regresiva.
- 2234: fallos históricos 917/918 por sentinel epoch reservado a liberación sin owner desde 2165; fallos multiproceso 1193/1194/1137/1142/1145 y timeout global. Verificadores fallaban con Go local 1.23.1 y GOMODCACHE ausente.
- 2235–2239: entorno offline compartido, fixtures expirados canónicos no sentinel, cleanup de handles SQLite, TTL de pruebas multiproceso y espera de expiración persistida, verificador focalizado. Sin relajar autorización productiva. 2239 aplicado por usuario; normal global terminó pero fallaron 1146/1147/1149 (fence already held) por espera antigua 1.4s frente a lease de 6s.
- 2240–2242: selección de toolchain cacheada antes de local; CONTINUE_ON_FAILURE=1 opt-in, fail-fast por defecto, salida agregada no cero y eliminación de marcadores PASS obsoletos; esperar expiración persistida después de SIGKILL y comprobar renovación durable. Los tres fallos desaparecen en evidencia del usuario. No cambiar go.mod/go.sum ni garantías productivas.
- El usuario entrega ZIP y tests para **corregir y avanzar**, no para recibir solo diagnóstico. No repetir planes, porcentajes o promesas sin intervención. Si hay trabajo solicitado, editar realmente, ejecutar pruebas focalizadas, iterar sobre resultados, empaquetar y verificar el ZIP antes de enlazarlo. Si hay bloqueo real, explicar exactamente qué se hizo y qué no; no inventar ejecución, archivos, PASS ni iteraciones.
- Iterar internamente varias veces sobre el mismo árbol acumulativo, con cambios sustantivos y evidencia por hito. No confundir numerar cambios con ciclos independientes. Informar hitos terminados durante el trabajo cuando sea posible; entregar un único diferencial acumulativo solo archivos nuevos/intervenidos con rutas relativas al repo, sin carpeta raíz extra, dependencias, secretos ni artefactos innecesarios. Si WIP no aplicado, acumular desde la última base aplicada; no apilar WIP. Decisión explícita APLICAR/NO APLICAR; porcentaje y pendientes fundamentados. No pedir al usuario pruebas repetitivas cuando se pueden ejecutar localmente. No retener indefinidamente un diferencial útil sin avances ni justificación.
- Auditoría estática append-only: conservar íntegramente `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md`; comprobar prefijo byte a byte antes de empaquetar. Hubo pérdida histórica después de 1619 reconstruida en 1801; no repetir. Mantener handoff, próxima tarea y prompt maestro autocontenido. No borrar historia ni reemplazarla por un resumen. Avisar con margen sobre volumen de chat y preparar corte descargable; no prometer acceso futuro a archivos.
- No ejecutar pruebas reales blockchain, Wallet, EVM real, despliegues o transferencias hasta terminar todas las implementaciones y autorización del usuario. Sí ejecutar tests automatizados offline durante implementación. Preservar fail closed, no doble payout, journal durable, fencing transaccional, canonical UTC/nanosegundos, nonce, hash, chain ID, sender/recipient, cantidad y autoridad. No usar julianday('now') para autorización de precisión Go.

## Entorno Go 1.23.2 y dependencias offline del proyecto

1. Buscar primero `scavium-go123-dependencies-impl26-v2.zip` entre Fuentes compartidas del proyecto SCAVIUM Faucet (166 módulos Go y metadatos, incluidos `.mod` históricos).
2. Comprobar acceso físico, CRC y extracción completa; estar listado no garantiza bytes. En este cierre se abrió y verificó CRC PASS del archivo compartido, SHA-256 `2925384283ad823285e852fc77208f7d8fd38e3274f04cce38700b7cf0d4d4c7`. No se restauró el caché en este cierre documental; comprobar de nuevo en el próximo chat.
3. Extraer en directorio aislado, árbol `cache/download/...`; usar proxy local `GOPROXY=file:///ruta/cache/download GOSUMDB=off GOTOOLCHAIN=local GOMODCACHE=/ruta/cache go mod download` ajustando rutas, luego `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local` para verificaciones. Sin Internet. Verificar resolución efectiva. Usar `source scripts/impl26-offline-env.sh` desde repo. Iter2240 detecta GOROOT con toolchain auto cacheada y GOPROXY=off antes de fijar local. Si falla, seleccionar explícitamente bin de Go 1.23.2 ya instalado en PATH, `hash -r`, comprobar `go version` y `go env GOROOT GOMODCACHE GOTOOLCHAIN`. En servidor usuario la instalación principal era 1.23.1 y auto seleccionaba 1.23.2 desde GOMODCACHE; no hardcodear ruta de usuario en repo.
4. Si no se accede al ZIP, pedir adjuntarlo antes de pruebas que necesiten módulos ausentes.
5. Mantener Go 1.23.2; no actualizar go.mod, go.sum, toolchain o dependencias innecesariamente.
6. Mantener ZIP de dependencias separado de todos los incrementales y handoffs.
7. No regenerar ni pedir los 166 módulos si el archivo compartido accesible funciona.
8. Registrar comandos, entorno y origen de evidencia (usuario/asistente), PASS, FAIL, PENDIENTE, NO EJECUTADO o INTERRUMPIDO. Nunca atribuir PASS a una ejecución no completada.

## Próxima tarea concreta — 2243 en adelante

1. Confirmar base completa 2242 y aplicar únicamente el cierre documental 2242 si falta. Leer auditoría acumulativa, roadmap `phasex-extensions-roadmap.md`, matriz `phasex-impl26-iter1227-1229-crossphase-acceptance-matrix.md`, handoffs y reglas `.agent/rules.md` / `.agent/commands.md` si disponibles (no están en el ZIP recibido; no inventar contenido). Reconciliar inventario 46 contratos y testigos faltantes. No reiniciar estabilización ya aprobada ni repetir suites sin objetivo.
2. Prioridad crítica: cerrar un bloque productivo integrado X.7 de recuperación multiproceso, signed journal/Ack, lease/fencing, pérdida de autoridad durante RPC/commit, crash/SIGKILL/restart y no doble payout. Revisar cobertura existente antes de agregar pruebas. Buscar defecto concreto reproducible, corregir producción y demostrar rollback, idempotencia y sucesor legítimo. Mantener autoridad monotónica 2228–2234 y protección sentinel 2165/2166. No modificar TTL productivo para hacer pasar pruebas.
3. Siguientes hitos: finality/reorg y canonicalidad de receipts, atomicidad SQLite y journal durable, paridad SQLite/in-memory de estados/errores/UpdatedAt, X.1–X.7 y testigos PX1.1/PX1.2/PX1.3/PX6.1, API/config/OpenAPI/frontend y trazabilidad. Separar evidencia offline de aceptación real; 0/46 formalmente certificados. No declarar cierre por contador de pruebas.
4. Ejecutar pruebas focalizadas normal/race, go vet (global pendiente), lotes completos cuando corresponda y suites globales al final de tanda sustantiva. Usar `CONTINUE_ON_FAILURE=1 BATCH_SIZE=50 TEST_TIMEOUT=300s BATCH_LOG_DIR=logs/impl26-N-sqlite bash scripts/verify-impl26-iter2089-sqlite-complete.sh`; START_INDEX/END_INDEX permiten reanudar. `go test -count=1 -timeout=1800s ./...` y `go test -race -count=1 -timeout=1800s ./...` son la referencia de aceptación 2242. No exigir al usuario repetir ahora las suites PASS. Si entorno limita tiempo, dividir en grupos, registrar resultados parciales y continuar implementación; no fingir PASS ni usar límite como excusa para repetir plan.
5. Iterar varias veces internamente desde 2243 sobre el mismo árbol; actualizar auditoría append-only y documentación de cada hito. Entregar diferencial 2243–N respecto de 2242 (incluido cierre documental si no aplicado), solo archivos intervenidos/nuevos, CRC/SHA-256, decisión de aplicación y pendientes. Si no hay cambio real, no inventar número. El próximo chat debe actuar sobre solicitud de continuar, no quedarse en diagnóstico.
6. Pruebas reales únicamente después de terminar implementaciones pendientes y autorización. Preparar plan formal de aceptación E2E y evidencia por contrato sin ejecutarlo sobre fondos reales todavía.

---
# Próxima tarea histórica 1955 íntegra (referencia, no ejecutar como base vigente)

# SCAVIUM Faucet — Próxima tarea / corte 1955

## Corte consolidado 1955 — 22 de noviembre de 2026

- Proyecto único: **SCAVIUM Faucet / PhaseX**, repo `scavium-netgen`, **implementación 26 inmutable**.
- **Base completa aplicada por el usuario:** `scavium-netgen-phaseX.impl26.iter1953-1955.zip`, que contiene el código completo actualizado a 1955; **NO** aplicar encima otra vez los diferenciales 1802–1952 ni 1953–1955.
- ZIP completo verificado por CRC, SHA-256: `72ba19fca30b985af85f0872c73cb7179d673a38c8aebaca686f0f29ac2bf59a`. Priorizar este ZIP real sobre cualquier relato o archivo antiguo.
- **Siguiente iteración: 1956**. Diferenciales futuros: **solo archivos nuevos o modificados contra la base completa 1955**, acumulando internamente iteraciones 1956–N hasta una entrega sustantiva.
- **Resultados aportados por el usuario tras aplicar 1955:** `go test -count=1 -timeout=900s ./...` **PASS** (SQLite 270.463 s); `go test -race -count=1 -timeout=900s ./...` **PASS** (SQLite 675.985 s); verificador 1942–1946 multiproceso **PASS** (7 pruebas); verificador 1947–1952 recuperación integrada **PASS** (seis grupos). Los cuatro logs se recibieron y revisaron. No atribuir estas ejecuciones al entorno local del asistente.
- **Antecedente:** la base 1952 tenía FAIL en SQLite normal/race por lectura incompleta de `prepared_at` en journal firmado. Iteraciones **1953–1955** repararon lookup directo y watcher/terminal, agregaron regresión de paridad y actualizaron expectativa del test de cronología; ahora las suites generales aportadas por el usuario pasan. No debilitar controles fail-closed.
- **Estimación histórica:** 82% implementado / 18% pendiente, no es certificación. Inventario previo: 46 contratos, 42 testigos offline individuales, **0/46 certificados formalmente E2E**; testigos PX1.1, PX1.2, PX1.3, PX6.1 faltantes, sujeto a auditoría del inventario actual. No inferir que un PASS general equivale a cierre contractual.
- No ejecutar blockchain real, Wallet real, despliegues, Git remoto ni transacciones sin autorización. Preservar invariantes de no doble payout, lease/fencing, journal firmado, recuperación, idempotencia, finality/reorg, autoridad X.7 y seguridad fail-closed.

## Entorno Go 1.23.2 y dependencias offline del proyecto

**Regla adicional obligatoria; no sustituye ninguna instrucción histórica.** Archivo de Fuentes compartidas: `scavium-go123-dependencies-impl26-v2.zip`, inventario de **166 módulos Go** con metadatos de resolución y archivos `.mod` históricos. En el chat de corte 1955 se verificó acceso a los bytes e integridad CRC del ZIP; el próximo chat debe volver a comprobar su disponibilidad efectiva, no inferirla de que figure en Fuentes.

1. Buscar **primero** el ZIP entre las Fuentes compartidas de SCAVIUM Faucet.
2. Verificar acceso real a bytes, CRC y extracción completa; no asumir acceso por mera presencia del nombre.
3. Restaurar dependencias mediante **proxy local de módulos** desde el ZIP (por ejemplo `GOPROXY=file:///ruta/cache/download GOSUMDB=off GOTOOLCHAIN=local go mod download`, ajustando a su estructura real). Después, ejecutar pruebas con `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local` y `GOMODCACHE` local restaurado. No utilizar Internet.
4. Si no se puede acceder a los bytes o faltan módulos, solicitar al usuario adjuntar el ZIP antes de intentar pruebas dependientes de ellos.
5. Mantener compatibilidad con **Go 1.23.2**; no actualizar `go.mod`, `go.sum` ni dependencias innecesariamente.
6. Mantener ZIP de dependencias **separado** de ZIPs incrementales de código.
7. No regenerar ni volver a pedir los 166 módulos si el archivo compartido es accesible y funciona.
8. Registrar origen, comando y resultado real de pruebas: **PASS, FAIL, PENDIENTE o INTERRUMPIDO**; distinguir ejecución del usuario y del asistente.

SHA-256 del archivo compartido verificado en el corte 1955: `2925384283ad823285e852fc77208f7d8fd38e3274f04cce38700b7cf0d4d4c7`. No incluirlo en los incrementales.

## Próxima tarea concreta: iteración 1956+

1. Verificar ZIP completo 1955, reglas `.agent/rules.md`, `.agent/commands.md`, auditoría estática y matrices contractuales. Releer `docs/scavium-faucet/SCAVIUM_Faucet_Impl26_PROMPT_MAESTRO_Corte1801.md`, handoff 1801 y documentación 1953–1955. **No empezar por repetir sin propósito 28 pruebas ya existentes**.
2. Reconciliar inventario de 46 contratos con testigos reales; priorizar **PX1.1, PX1.2, PX1.3, PX6.1**, documentar qué requisito exacto falta y si puede certificarse offline. No inventar testigos.
3. Cerrar un bloque funcional completo, no solo pruebas: recuperación multiproceso con SQLite real, lease/fencing/journal firmado y no doble payout, o un defecto de producción demostrado en esa ruta. Incorporar SIGKILL/commit/broadcast/restart y regresiones adversariales si faltan, sin duplicar escenarios cubiertos.
4. En paralelo o siguientes hitos: finality/reorg y sucesor canónico; autoridad on-chain X.7 (separar offline de RPC real); paridad SQLite/in-memory de `UpdatedAt` sin alterar cronología durable; trazabilidad X.1–X.7 y OpenAPI/frontend/config.
5. **Iterar internamente varias veces** en el mismo árbol, documentar cada hito con cambio productivo, test, fallo corregido y estado. Si un test falla, investigar y corregir antes de empaquetar. Evitar entregas que solo reagrupen pruebas existentes cuando hay implementación pendiente.
6. Validar suites focalizadas, `go test ./...`, `go test -race ./...` cuando el entorno permita; conservar estados precisos y logs. Preparar un solo ZIP diferencial **1956–N**, solo intervenidos/nuevos, con auditoría estática y handoff actualizados; verificar CRC/SHA256; indicar **APLICAR/NO APLICAR** y porcentaje fundamentado.

**No ejecutar automáticamente una iteración sin solicitud del usuario en el chat nuevo**: primero confirmar acceso a ZIP completo y fuentes; una vez pedido continuar, proceder con código y pruebas reales sin preguntas innecesarias.
