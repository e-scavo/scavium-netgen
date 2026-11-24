# SCAVIUM Faucet — PROMPT MAESTRO AUTOCONTENIDO — Implementación 26 / corte 2136

**Instrucción para el próximo chat:** este documento conserva íntegramente el prompt maestro del corte 1955 y añade continuidad hasta el 2136. Leer todas las secciones antes de editar. La base ahora es el ZIP completo 2136 aportado por el usuario.

## Corte de aceptación 2136 — pruebas del usuario (23/11/2026)

**Fuente de verdad:** repositorio completo `scavium-netgen-phaseX.impl26.iter1955-2136.zip` aportado por el usuario, no el ZIP diferencial previo. ZIP completo: 2282 entradas, CRC PASS. Se inspeccionó el contenido del prompt maestro 1955, handoff 1955, auditoría estática y documentación 2134–2136.

**Resultados recibidos del entorno del usuario:**

| Verificación | Resultado y alcance |
|---|---|
| `bash scripts/verify-impl26-iter2136-stuck-inventory.sh` | PASS; `chain`, `faucet` y regresiones seleccionadas |
| `bash scripts/verify-impl26-iter2120-acceptance.sh` | PASS; `chain`, `faucet`, SQLite seleccionado; incluye verificaciones race seleccionadas según script |
| `BATCH_SIZE=50 TEST_TIMEOUT=300s BATCH_LOG_DIR=logs/impl26-2136-sqlite bash scripts/verify-impl26-iter2089-sqlite-complete.sh` | **1218/1218 pruebas SQLite PASS, 25/25 lotes**; `logs1.zip` contiene 25 logs y 25 marcadores `.pass` |
| `go test -count=1 -timeout=900s ./...` | **PASS global**; SQLite 352.683s |
| `go test -race -count=1 -timeout=900s ./...` | **PASS global con detector race**; SQLite 744.758s |
| `go vet ./...` | No consta ejecución del usuario en esta entrega; **PENDIENTE**, no atribuir PASS |
| Pruebas reales blockchain/Wallet | **NO EJECUTADAS**, diferidas hasta completar implementación |
| Escenarios formales E2E X.1–X.7 | **0/46 certificados**; no confundir con suites unitarias/integración Go |

No se han identificado fallos en los logs aportados. La prueba de 1218 SQLite por lotes y las dos suites Go generales completas constituyen evidencia suficiente para **aceptar 2136 como nueva base de desarrollo**, no como cierre funcional PhaseX.

**Corte operativo:** implementación 26, **2136 aplicado y validado por el usuario**; siguiente iteración **2137**. Estimación histórica: **82 % implementado / 18 % pendiente**; no recalcularla por conteo de pruebas.


## Entorno Go 1.23.2 y dependencias offline del proyecto

**Obligatorio para todo chat sucesor y para cada documento de continuidad:**

1. Buscar primero `scavium-go123-dependencies-impl26-v2.zip` en las **Fuentes compartidas** del proyecto SCAVIUM Faucet.
2. Verificar acceso real a los bytes del archivo, integridad ZIP y extracción completa; su aparición en Fuentes no garantiza acceso. El archivo contiene **166 módulos Go**, caché y metadatos de resolución, incluidos archivos `.mod` históricos.
3. Si está disponible, extraer el caché/proxy local y configurar el entorno offline. El ZIP incluye rutas `cache/download/...`; puede restaurarse como `GOMODCACHE` compatible o servir el árbol `cache/download` como proxy local para poblarlo, **sin tráfico de Internet**. Usar para pruebas `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local` después de restaurar los módulos. Si se usa un proxy local temporal para poblar el caché, volver a `GOPROXY=off` para las verificaciones finales.
4. Si los bytes no están disponibles, pedir que el usuario adjunte el ZIP **antes** de intentar pruebas con módulos ausentes. No deducir su contenido por el nombre.
5. Mantener compatibilidad **Go 1.23.2**; no actualizar `go.mod`, `go.sum`, toolchain ni dependencias sin una necesidad técnica demostrada y aprobación.
6. Mantener el ZIP de dependencias **separado** de los ZIP de implementación y de los handoffs.
7. No volver a generar ni solicitar los 166 módulos si el archivo compartido funciona.
8. Registrar en cada corte las pruebas efectivamente ejecutadas y separar **PASS, FAIL, NO EJECUTADO, INTERRUMPIDO**, con el alcance y el entorno exactos.

En el entorno de esta revisión se comprobó el acceso físico a `/mnt/data/scavium-go123-dependencies-impl26-v2.zip`: **2113 entradas, CRC PASS**. Eso no garantiza que el archivo esté montado en el siguiente chat: comprobar de nuevo.

## Pendientes y próxima tarea — iniciar en 2137

- **Prioridad 1:** auditar de punta a punta `internal/chain/watcher.go`, autoridad X.7, receipt/finality/reorg y transiciones SQLite. Construir escenarios integrados verificables de pérdida/relevo de ownership, reversión de canonicalidad y persistencia atómica; encontrar defectos funcionales reales antes de modificar código.
- **Prioridad 2:** recuperación tras crash, journal firmado, `Ack`, lease persistente, expiración, fencing multiproceso y atomicidad/idempotencia. Conservar compatibilidad con las 1218 pruebas SQLite existentes.
- **Prioridad 3:** paridad SQLite/in-memory sin alterar cronología durable (`UpdatedAt`), contratos de estados y errores.
- **Prioridad 4:** aceptación integrada X.1–X.7; matriz de 46 E2E, documentar cada escenario ejecutado con evidencias; diferir blockchain/Wallet reales hasta que el usuario autorice.
- **Prioridad 5:** revisión de configuración, API/OpenAPI/frontend y trazabilidad de requisitos; no declarar subsistemas cerrados por pruebas aisladas.

**Método de iteración obligatorio:** trabajar varias iteraciones internas acumulativas en un único árbol de la **base completa 2136**, registrar hitos productivos y tests adversariales; no inventar incrementos ni repetir pruebas sin resolver faltantes. El siguiente ZIP, si existe trabajo real, será **diferencial 2137–N respecto de 2136**, solo archivos intervenidos/nuevos, con auditoría histórica intacta, handoff y prompt maestro actualizados, CRC y SHA-256. Informar hitos verificables conforme se cierren, porcentaje justificado, pendientes y decisión APLICAR/NO APLICAR. Evitar entregar solo pruebas pequeñas si persisten defectos funcionales identificados.

**Reglas de seguridad:** fail closed; no duplicar transferencias ni resolver journal prematuramente; preservar canonical UTC/nanosegundos, hashes, nonce, chain ID, sender/recipient, cantidad, autoridad y fencing transaccional; no reintroducir `julianday('now')` para decisiones de autorización que requieren precisión Go; mantener compatibilidad con contratos y pruebas históricas. Documentar razonamiento técnico en comentarios y auditoría; no reescribir/eliminar historial.

---

# Prompt maestro anterior preservado íntegramente (corte 1955)

# SCAVIUM Faucet — PROMPT MAESTRO AUTOCONTENIDO — Implementación 26 / corte 1955

**Mensaje listo para el nuevo chat.** Continuar exclusivamente el proyecto SCAVIUM Faucet PhaseX con las reglas y el historial íntegro preservados abajo. El ZIP completo 1955 es la fuente de verdad. La reproducción histórica del corte 1801 se conserva **literal**, incluyendo sus prompts históricos; las instrucciones de corte 1801 sobre base y próxima iteración quedan **actualizadas por el corte 1955** y no deben ejecutarse como si aún fueran vigentes.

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

---

# APÉNDICE ÍNTEGRO — Prompt maestro histórico del corte 1801 (sin modificaciones)

# PROMPT MAESTRO AUTOCONTENIDO — SCAVIUM Faucet PhaseX / implementación 26 / corte 1801

**Instrucción para el próximo chat:** continuar la implementación real de SCAVIUM Faucet PhaseX, exclusivamente en `scavium-netgen`, conservando íntegra la implementación **26**. Este documento consolida el corte 1801 y **reproduce literalmente** los prompts maestros históricos disponibles más abajo; no los sustituye. El primer prompt literal de origen no fue recuperado íntegramente en cortes anteriores: no inventarlo.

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

## Método obligatorio de trabajo

- Inspeccionar primero el ZIP **completo 1801**, comprobar integridad, extraer y leer código real. Nunca tratar un ZIP diferencial viejo como si fuese el árbol actual.
- Leer `.agent/rules.md`, `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md`, `phasex-impl26-iter1227-1229-crossphase-acceptance-matrix.md`, `phasex-extensions-roadmap.md`, `phasex7-onchain-authority.md`, el handoff de 1619 y los nuevos documentos de 1801. Revisar además el inventario de contratos y las reglas de pruebas/aceptación 1576.
- Iterar **internamente varias veces con modificaciones reales**, pruebas y análisis de fallos; acumular cada hito en un árbol de trabajo, sin esperar confirmaciones triviales ni detenerse en un solo arreglo pequeño. Informar hitos verificados y limitaciones. No afirmar iteraciones inexistentes.
- Preservar seguridad **fail-closed**, no doble payout, persistencia de journal firmado, fencing/lease, idempotencia, rollback atómico, EVM uint256, finality/reorg y autoridad X.7. No inventar pruebas end-to-end ni relajar tests para conseguir PASS.
- No hacer pagos reales, despliegues, cambios de red ni Git remoto. No mezclar GERYON ni otras aplicaciones.
- Mantener cambios en un ZIP **diferencial acumulativo desde 1801** con solo archivos nuevos/modificados, rutas correctas, CRC/SHA-256 y documentación de pruebas. Evitar incluir dependencias, caches, logs, secretos y archivos no intervenidos. Próximo incremental de código **1802**.
- Mostrar tabla clara de hitos, PASS/FAIL/PENDIENTE, cobertura contractual y porcentaje **histórico** sin inventar avances. Usuario decide cuándo aplicar el ZIP; por ahora solicita acumular varios hitos.

## Pendientes y orden de trabajo desde 1802

1. Auditar el inventario de 46 contratos y los cuatro sin testigo individual (PX1.1, PX1.2, PX1.3, PX6.1); revisar primero la documentación de alcance para evitar crear testigos ficticios o certificar por analogía.
2. Cerrar funcionalmente **fencing y recuperación multiproceso**: lease/owner epoch, persistencia de intentos firmados, SIGKILL entre commit y broadcast, idempotencia ante reinicios y rechazo de reenvío con evidencia de transacción.
3. Auditar y probar **paridad SQLite/in-memory** de las transiciones y semántica de errores; no degradar garantías de SQLite para igualar una implementación débil.
4. **Finality/reorg:** evidencia canónica de receipt/bloque, confirmaciones, reorganizaciones, reconciliación, nonce y prohibición de doble payout.
5. **Autoridad on-chain X.7:** origen RPC confiable, rol autorizado, revocación, activación verificada y pruebas adversariales; separar simulación offline de prueba real.
6. Validar contratos X.1–X.7 y documentación API/OpenAPI, configuración y frontend con trazabilidad de requisitos; repetir aceptación integral normal/race/offline tras cambios.

**Próxima tarea concreta:** en el nuevo chat, abrir el ZIP completo 1801, leer reglas y auditoría, extraer inventario actual de los cuatro contratos sin testigo y seleccionar un cierre funcional real de 1802+; implementar **varias iteraciones internas verificables**, pruebas adversariales y un solo ZIP diferencial acumulativo 1802–N. No limitarse a endurecimientos aislados cuando hay contratos de mayor alcance abiertos. **No pedir al usuario aplicar** hasta acumular hitos sustantivos; indicarlo expresamente al entregar.

## Documentos históricos preservados íntegramente

### Prompt maestro histórico del corte 1050 (texto literal)

# SCAVIUM Faucet — PROMPT MAESTRO AUTOCONTENIDO — Implementación 26 / corte 1050

**Fecha del corte:** 2026-11-19. **Proyecto exclusivo:** SCAVIUM Faucet / PhaseX. **Repositorio:** `scavium-netgen`. **Implementación:** 26, INMUTABLE. **Último incremental aplicado y validado por el usuario:** 1050. **Próxima iteración productiva:** 1051. **Fuente de verdad:** ZIP completo aportado por el usuario `scavium-netgen-phaseX.impl26.iter1005-1050.zip` (SHA-256 `e13cafa61adc67449cd0950cb63a5495cc4d2189d4230e4365c7967490920331`), no un resumen ni el ZIP diferencial anterior. Integridad de ZIP comprobada: PASS.

> **Alcance de recuperación del prompt:** el texto literal del primer mensaje maestro original del chat no consta íntegro en los archivos disponibles. Para no inventarlo, se conserva al final la reproducción del prompt histórico recuperado del repositorio y el prompt maestro anterior, además de todas las reglas consolidadas y decisiones disponibles. No afirmar que esos textos son una transcripción literal del primer mensaje de este chat.

## Mensaje listo para pegar en el próximo chat

Continuamos EXCLUSIVAMENTE **SCAVIUM Faucet**, repositorio `scavium-netgen`, PhaseX, **implementación 26 fija**. NO cambiar de implementación, NO mezclar Wallet/GERYON/otros repositorios, NO iniciar despliegues, transacciones reales, cambios de infraestructura o Git sin autorización. **El usuario aplicó el incremental acumulativo 1050** y aportó el ZIP completo `scavium-netgen-phaseX.impl26.iter1005-1050.zip`: inspeccionar ese ZIP real, comprobar CRC, estructura, archivos de código, tests, auditoría estática y documentación. **No volver a aplicar 1050 al ZIP completo**. Próxima numeración 1051. El ZIP completo nuevo que aporte el usuario siempre prevalece como fuente de verdad.

**Regla de trabajo central:** implementar y probar código real en varias pasadas INTERNAS productivas, amplias y acumulativas; cada pasada debe identificar hipótesis, cambio y prueba, corrigiendo fallos antes de continuar. Priorizar cierres funcionales de recuperación multiproceso, journal, fencing, reorg/finality y autoridad X.7; evitar dedicar cada iteración solo a validaciones nil/context o un único método. Entregar UN ZIP incremental acumulativo diferencial respecto del último ZIP completo aplicado (1050), no un ZIP completo, con solo archivos cambiados y auditoría estática actualizada; comprobar que conserva todos los cambios de pasadas internas, testzip/CRC, paths y compatibilidad Go 1.23.2. Decidir explícitamente cuándo conviene aplicar; no indicar aplicación antes de un bloque suficientemente cerrado. Informar pendientes, porcentajes fundamentados y PASS/FAIL/pendiente sin confundir pruebas repetidas con subsistemas implementados. No prometer avances inexistentes.

**Estado de pruebas del usuario (1050):** `go test -count=1 -timeout=900s ./...` PASS en todos los paquetes con tests, SQLite 205.500s; `go test -race -count=1 -timeout=900s ./...` PASS en todos los paquetes con tests, SQLite 450.829s. `? [no test files]` significa compilación/listado sin tests, no pruebas ejecutadas. Recorrido `seq 1005..1050`: NO PASS integral: faltan scripts 1005, 1033, 1037, 1040; scripts 1043 y 1044 FALLARON por ruta `/mnt/data` inaccesible en el entorno del usuario. Los demás verificadores ejecutados mostraron PASS en el registro suministrado. Corregir portabilidad de esos scripts o documentar sus requisitos y reejecutar, sin inventar resultados.

**Entorno Go 1.23.2 y dependencias offline del proyecto:** buscar PRIMERO `scavium-go123-dependencies-impl26-v2.zip` entre Fuentes compartidas del proyecto. Verificar que sus bytes se pueden leer y extraer, no basta con que figure listado. El archivo contiene 166 módulos Go con metadatos de resolución y `.mod` históricos. Si está accesible, restaurar dependencias en caché/proxy local de módulos Go compatible con el formato real del ZIP, y ejecutar offline con `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`; fijar rutas de caché locales escribibles, NUNCA rutas efímeras `/mnt/data` del asistente en scripts que ejecutará el usuario. Si no es accesible, pedir al usuario que lo adjunte ANTES de pruebas que requieran módulos faltantes. No regenerar ni solicitar los 166 módulos si el ZIP funciona. No actualizar `go.mod`, `go.sum` ni dependencias sin justificación. Mantener ZIP de dependencias SEPARADO de incrementales. Documentar PASS/FAIL/pendiente por prueba.

**Documentos obligatorios para leer:** `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md`, `phasex-extensions-roadmap.md`, `phasex7-onchain-authority.md`, `scavium-faucet-impl26-iter1004-handoff.md`, `impl26-iter1050-stranded-recovery-precision.md`, documentos 1048/1049 y `cmd/scavium-faucet/.agent/rules.md`, `.agent/commands.md`; y los tres documentos de corte 1050 adjuntos. Leer código y pruebas relevantes, no basarse solo en los textos.

## Reglas de seguridad, alcance y aceptación

- Fail-closed; no doble pago ni rebroadcast inseguro; no marcar confirmado sin evidencia canónica; proteger nonce, firma, destinatario, importe, chain ID, contrato, receipt, bloque y profundidad de finality.
- Journal durable y atomicidad SQLite; fencing/lease y propietario vigente en TODA transición sensible, incluido reinicio, cancelación, reintento, reconciliación, administración y recuperación cruzando procesos.
- Autoridad X.7: revalidación on-chain del contrato, owner/roles, bytecode/proxy/metadata, chain ID, bloque canónico y persistencia de evidencia antes de activación; no confiar en evidencia desactualizada o mutable.
- No ejecutar transacciones EVM reales ni pruebas en cadena real hasta completar la implementación y acordar el entorno de test; sí usar mocks y simulaciones deterministas.
- No usar Git para mutar el repositorio del usuario; no secretos, claves privadas ni datos reales en paquetes o informes. Auditar si los ZIP incluyen archivos sensibles antes de distribuirlos.
- No cambiar numeración de implementación, no reiniciar desde un incremental viejo, no eliminar garantías previas, no inventar resultados ni afirmar completitud por repetición de tests.

## Corte, porcentajes y prioridades

Última estimación histórica (no medición de aceptación): persistencia/journal 97% (3% pendiente); recuperación/concurrencia 96% (4%); reorg/finality 95% (5%); PhaseX.5 97% (3%); **PhaseX global 82% (18% pendiente)**. La suite global y `-race` PASS son evidencia positiva, pero no convierten automáticamente estos porcentajes en certificación X.1–X.7. Próxima iteración **1051**: primero inspeccionar transiciones end-to-end de recuperación y journal y construir pruebas multiproceso/reinicio/finality; corregir rutas restantes de fencing; cerrar aceptación con criterios verificables; auditar portabilidad de scripts 1043/1044. Realizar varias pasadas productivas antes de emitir ZIP. Recomendar aplicación solo al cierre de bloque amplio.

## Cronología técnica acumulativa 1005–1050

- 1005–1010: fencing, heartbeat, recuperación, finality y cancelación.
- 1011–1016: autoridad X.7, revalidación chain ID/head/hash canónico, evidencia durable de auditoría y activación verificada.
- 1017–1026: validez temporal de campañas y desafíos de wallet en límites transaccionales; preflight, registro, consumo, expiración y guardas.
- 1027–1032: protección contra delegación/proxies, bytecode mutable, slots UUPS/legacy, relectura de owner/roles y metadata.
- 1033–1038: restricciones de registro/aprobación, fechas, identidades, cantidades y `created_at` inmutable.
- 1039–1040: snapshots de campañas/tokens dentro de transacciones auditadas, validación actor/contexto.
- 1041–1042: consistencia entre catálogo de tokens habilitados y habilitación/creación/actualización de campañas.
- 1043–1045: protección de eliminación de entidades auditadas, evidencia X.7 ligada a identidad, snapshots owner y protección de invitaciones utilizadas.
- 1046–1047: snapshot transaccional de campañas y guardas de consultas de recuperación.
- 1048: fencing de cuatro transiciones administrativas de reintento/cancelación ante lease activo.
- 1049: `UpdateClaimStatus` restringido a rechazo de `received`/`queued` sin historial firmado, con fencing.
- 1050: `ListStuckSending` compara RFC3339Nano exacto, ordena por instante completo antes de limitar y rechaza antigüedad negativa.

## Prompt maestro anterior preservado íntegramente (corte 786)

# SCAVIUM Faucet — Prompt maestro autocontenido, impl26 / incremental 786

**Corte:** 2026-11-16. **Repositorio:** `scavium-netgen`. **Único proyecto:** SCAVIUM Faucet / PhaseX. **Implementación fija:** **26**. **Base completa verificada:** `scavium-netgen-phaseX.impl26.iter785.zip` (incluye 785), SHA256 `1c0fb4cc667a0bccdfec34ed5979c17cc177678d63b445176919d365a065641a`. **Entrega 786:** documental; **siguiente incremental: 787** sobre el próximo ZIP completo con 786 aplicado.

## Texto para iniciar el nuevo chat

Continuamos **SCAVIUM Faucet**, repositorio `scavium-netgen`, PhaseX, **implementación 26 inmutable**. No mezclar con SCAVIUM Wallet, GERYON ni otros proyectos. La única fuente de verdad es el **ZIP completo más reciente que adjunte el usuario**, no este resumen ni un incremental antiguo. El corte actual es **incremental 786, documental**, sobre la base completa `scavium-netgen-phaseX.impl26.iter785.zip` con 785 aplicado. **Próximo incremental: 787**, salvo instrucción posterior explícita.

Leer primero `docs/scavium-faucet/impl26-iter786-master-prompt.md`, `impl26-iter786-original-prompt-and-history.md`, `impl26-iter786-handoff.md`, `phasex-impl26-static-implementation-audit.md`, `phasex-extensions-roadmap.md`, `phasex7-onchain-authority.md`, `.agent/rules.md`, `.agent/commands.md`, los pasos relevantes y el código real. La documentación histórica 35/113/421 se conserva. **No existe evidencia de que el primer prompt literal del chat original esté recuperable**; distinguirlo del prompt histórico extraído de `.agent/current-prompt.md`.

**Contrato de trabajo:** auditar el código real y realizar **varias iteraciones internas sustantivas, acumulativas** de implementación, pruebas, revisión de seguridad y documentación antes de un único ZIP parcial de bloque. El ZIP incremental debe contener **solo archivos nuevos o cuyo contenido difiera del ZIP completo aportado por el usuario**, con rutas relativas originales. No enviar ZIP completo ni reintroducir archivos de iteraciones anteriores ya aplicadas. Documentar cambios exactos, validaciones realmente ejecutadas, errores, pendientes y momento aconsejado de aplicación. No dar comandos Git hasta que el usuario cierre la implementación 26.

**Seguridad obligatoria:** fail-closed ante RPC ambiguo, receipt ausente, nonce dudoso, journal corrupto, firma/hash/cadena inconsistentes, reorg, expiración de fence o cancelación. No rebroadcast automático de transacciones inciertas ni doble payout. Conservar atomicidad SQLite, índices UNIQUE, aislamiento entre claims, persistencia de `sending`, reconciliation fence/heartbeat/lease y rollback. No modificar tests para ocultar regresiones, no añadir returns que salteen aserciones, no subir tiempos indiscriminadamente sin analizar contención. Mantener compatibilidad API y documentación.

**Validación del corte:** el usuario adjuntó salida completa de `go test -count=1 ./... -timeout 300s` y `go test -race -count=1 ./... -timeout 300s`, **ambas PASS sobre 785**; SQLite 126.223s normal y 245.519s race. Esto es evidencia del entorno del usuario, no ejecución local. El entorno de preparación tiene Go 1.23.2 y `go.mod` requiere Go 1.24; no atribuir tests no ejecutados. El incremental 786 no altera runtime, por lo que no invalida por sí mismo la base verde. No confundir suite verde con EVM end-to-end o aceptación productiva.

**Estado estimado histórico:** PhaseX general **~82%**, X.5 pagos EVM **~97%**, cifras orientativas **no recertificadas**. Mantenerlas o reevaluarlas con evidencia, no aumentarlas por documentación/tests. X.5 todavía requiere validación E2E real (RPC, chain/finality/reorg, signer, restart, multi-proceso/SQLite, ambiguous broadcast), revisión de operaciones y aceptación. PhaseX además requiere revisión de X.1–X.7: admin frontend, catálogo dinámico y stores alternativos, Wallet challenge/registro, API/OpenAPI, autoridad on-chain X.7, compatibilidad y seguridad.

**Próxima tarea recomendada:** auditoría profunda de la ruta EVM `claim -> sending -> signed journal -> RPC -> canonical observation -> confirmed/reverted -> fence release`, especialmente heartbeat SQLite y escenarios bajo `-race`; priorizar pruebas E2E reproducibles con cadena local/controlada, RPC ambiguo, restart y concurrencia multiproceso. Revisar primero código/tests actuales; identificar un bloque funcional completo y ejecutar varias rondas internas antes de entregar 787. No activar payouts reales ni desplegar producción.

## Historial reciente 778–785 (resumen de trazabilidad)

- 778: fixtures app/chain y expectativas de guardas de sender; suite aún con fallos.
- 779: recibos canónicos, watcher, colisiones UNIQUE; se introdujeron regresiones de test corregidas después.
- 780: reparación de test 759 (redeclaración y `return` prematuro); worker shutdown conserva `sending` para reconciliación.
- 781: corrección productiva de verificación de bytes firmados en transición terminal y detección de hash histórico BLOB; fixtures SQLite.
- 782: fixtures adversariales 726/729/774 y hash observado 651; índice UNIQUE se omite solo en DB de prueba deliberadamente corrupta.
- 783: rechazo anticipado de journal corrupto 726/729; lease de test 594 extendido.
- 784: lease de test 435 y reacquisición del fence tras liberación.
- 785: lease de test 366 (3s) y RPC lento (4s) para requerir renovación bajo `-race`; no se alteró producción.
- **786:** corte documental sin cambios de código. Ambos comandos Go PASS en el ZIP completo 785 según log adjunto del usuario.

## Archivos históricos y procedencia

`impl26-iter421-original-prompt-and-history.md` reproduce las fuentes históricas recuperables, incluido `.agent/current-prompt.md`; `impl26-iter786-original-prompt-and-history.md` conserva ese material y añade la historia 422–786. El prompt literal del primer chat **no se debe inventar**. `phasex-impl26-static-implementation-audit.md` es el registro incremental de decisiones, no sustituto de lectura de código.


## Prompt histórico recuperado del repositorio (NO es el primer prompt literal del chat)

Execute cmd/scavium-faucet/.agent/step20.5.0.md following cmd/scavium-faucet/.agent/rules.md and cmd/scavium-faucet/.agent/commands.md.

Hard requirements:
- Treat the current repository as the only source of truth.
- Do not assume undocumented structure or behavior.
- Before editing, report:
  1. Files read
  2. Files to modify/create
  3. Minimal implementation plan
- Keep changes minimal, backward-compatible, and production-safe.
- Do not perform broad refactors.
- Do not introduce heavy dependencies.
- Update documentation incrementally if behavior, scope, or operator workflow changes.
- If something is unclear or missing in the step file, do not assume: explicitly state the uncertainty.
- After implementation, provide:
  1. Complete list of modified/created files
  2. Validation commands executed
  3. Test/build results
  4. Full git commands:
     - git checkout -b <branch>
     - git add <files>
     - git commit -m "<message>"
     - git checkout main
     - git merge <branch>
     - git branch -d <branch>



Corte de trabajo interno 1531 (NO APLICADO): cancelacion en fronteras persistentes; PASS focalizadas y race de cuatro paquetes; acceptance 1396 pendiente. Base acumulativa diferencial desde 1471. Dependencias offline Go 1.23.2 en ZIP separado.


### Prompt maestro histórico del corte 1479 (texto literal)

# PROMPT MAESTRO AUTOCONTENIDO — SCAVIUM Faucet / PhaseX / implementación 26 / corte 1479

Continuar exclusivamente SCAVIUM Faucet (`scavium-netgen`), PhaseX, implementación **26 fija**. Usar como fuente de verdad el ZIP acumulativo más reciente que adjunte el usuario; comprobar integridad, extraer y revisar archivos reales. La base del bloque actual fue el ZIP completo **1471** más los diferenciales **1474** y **1475–1479**. No duplicar incrementales ya aplicados. Mantener solo cambios nuevos en cada ZIP incremental, conservar rutas relativas y probar repetidamente antes de entregar. No mezclar otros proyectos ni ejecutar despliegues, Git o pagos reales.

**Documentación obligatoria:** leer `docs/scavium-faucet/scavium-faucet-impl26-iter1050-master-prompt.md` (contiene las reglas históricas y prompt anterior recuperable), `scavium-faucet-impl26-iter1479-handoff.md`, `scavium-faucet-impl26-iter1285-handoff.md`, `phasex-impl26-static-implementation-audit.md`, `phasex-impl26-iter1227-1229-crossphase-acceptance-matrix.md`, `phasex-extensions-roadmap.md`, `phasex7-onchain-authority.md` y `.agent/rules.md`. El primer prompt literal no está íntegramente recuperado: no inventarlo.

**Reglas centrales:** varias iteraciones internas sustantivas acumulativas, seguridad fail-closed, no doble payout, journal firmado durable, fencing/lease, finality y reorg canónicos, rollback SQLite y autorización X.7. No modificar interfaces/DB ni contratos probados sin causa demostrada. Tests sin omitir aserciones; registrar PASS/FAIL/PENDIENTE de forma explícita. Entregar un ZIP diferencial de bloque, no un repositorio completo, con auditoría histórica actualizada. La cifra 82%/18% es histórica; no subirla por más tests.

## Entorno Go 1.23.2 y dependencias offline del proyecto

1. Buscar primero `scavium-go123-dependencies-impl26-v2.zip` en las Fuentes compartidas de SCAVIUM Faucet.
2. Verificar acceso efectivo a bytes y extracción; no basta verlo listado.
3. Contiene 166 módulos y metadatos de resolución, incluidos `.mod` históricos. Restaurar `cache/download/` dentro de `$GOPATH/pkg/mod/` y verificar con `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`; usar Go 1.23.2 y un caché local aislado.
4. Si no se puede acceder, pedir adjuntar el archivo antes de pruebas con dependencias faltantes.
5. No actualizar innecesariamente `go.mod`, `go.sum`, dependencias o Go.
6. No incluir el ZIP de dependencias en los ZIP incrementales.
7. No regenerar ni solicitar los 166 módulos si el ZIP compartido es accesible y funciona.
8. Documentar pruebas PASS, FAIL, PENDIENTE y TIMEOUT de manera separada.

## Corte verificable

El usuario confirmó PASS integral de `scripts/verify-impl26-iter1396-full-acceptance.sh` sobre 1471. El bloque 1472–1474 añadió 3 testigos (15 total); el bloque 1475–1479 añade 5 (20 total) sin cambios Go productivos. Localmente: cobertura Python PASS, ejecución Go de los 20 testigos PASS, suites de httpapi/admin/config/faucet PASS; race focalizado TIMEOUT de herramienta, aceptación integral sobre 1479 PENDIENTE. Contratos: 46 inventariados, 20 con evidencia offline y 0 certificados integralmente. Próxima prioridad: brechas productivas concretas en X.1–X.7, integración EVM controlada y aceptación real, no solo scripts.

## Continuidad adicional del corte 1483 (aditiva)

Consultar `scavium-faucet-impl26-iter1483-handoff.md` y `phasex-impl26-iter1480-1483-realip-validation.md` antes de nuevas iteraciones. Desde 1479 se añadió un arreglo productivo de validación XFF/X-Real-IP con tests y race focalizado PASS; aceptación 1396 sobre el nuevo corte PENDIENTE. El usuario solicitó **acumular más hitos antes de aplicar el ZIP**. Mantener la sección «Entorno Go 1.23.2 y dependencias offline del proyecto» y todas las reglas previas, sin reemplazos.


## Continuidad posterior - corte 1512

El corte acumulativo actual de trabajo es 1512 sobre base completa 1471, sin aplicar por el usuario. Consultar `phasex-impl26-iter1512-handoff.md` y la auditoria historica; conservar todas las reglas anteriores. Pruebas nuevas 1508-1512 PASS, suites faucet/httpapi/abuse PASS; race faucet TIMEOUT; aceptacion integral pendiente. No confundir 20 testigos offline con certificacion integral (0/46).


Corte de trabajo interno 1531 (NO APLICADO): cancelacion en fronteras persistentes; PASS focalizadas y race de cuatro paquetes; acceptance 1396 pendiente. Base acumulativa diferencial desde 1471. Dependencias offline Go 1.23.2 en ZIP separado.


### Handoff del corte 1619 (texto literal)

# SCAVIUM Faucet — HANDOFF operativo, implementación 26 / corte 1619

**Estado: corte apto para cambiar de chat; PhaseX NO cerrado.**

## Corte validado: implementación 26, incremental 1619 aplicado

- **Fuente de verdad del código:** ZIP completo entregado por el usuario `scavium-netgen-phaseX.impl26.iter1472-1619.zip`, SHA-256 `759431f4e8611100bb07f5203238018a4daa8cba02de48e1bf36b85d2abe896b`. Se abrió y comprobó integridad del ZIP sin errores. Contiene la base actualizada con el incremental 1619 **ya aplicado por el usuario**.
- **No volver a aplicar 1619** ni generar otro ZIP etiquetado 1619 para corregir nada sin una razón real. El siguiente cambio de código, si procede, empieza en **1620** y debe ser diferencial respecto del ZIP completo 1619 del usuario, acumulando múltiples hitos antes de entregar. El usuario decidirá cuándo aplicar.
- **`go test -count=1 -timeout=900s ./...`: PASS** reportado en `go_test(1).log` para todos los paquetes; SQLite 259.053 s. **`go test -race -count=1 -timeout=900s ./...`: PASS** reportado en `go_test_race(1).log`; SQLite 612.441 s. Son ejecuciones del usuario, no repetidas por este asistente.
- **`bash scripts/verify-impl26-iter1576-resumable-full-acceptance.sh`: PASS** en log de usuario `Texto pegado(20261121-230747).txt`: 30 paquetes en normal y 30 en race, **3.252 tests/subtests por modalidad**, evidencias JSON, inventario de 46 contratos, 35 testigos offline individuales, verificaciones transversales, 3 escenarios SIGKILL multiproceso ×3, Owner COMMIT (4 casos exit/SIGKILL y child harness ×3). El usuario adjuntó `acceptance.pass`, cuyo contenido dice `PASS complete offline acceptance: /tmp/scavium-impl26-iter1576`. El log termina con el mismo PASS.
- **Sin FAIL en los registros suministrados.** Integridad de ambos ZIP: PASS en este corte. **No se ejecutaron pruebas Go locales en este corte documental**; la validación Go corresponde al entorno del usuario.
- **Limitación importante:** `PASS complete offline acceptance` no es certificación end-to-end real de Wallet/navegador, RPC EVM, fondos, finality/reorg en nodo real ni cierre formal de 46 contratos. Atestador: **35/46 testigos individuales, 11/46 sin testigo, 0/46 certificados integralmente**.
- **Avance funcional histórico orientativo:** 82% implementado / 18% pendiente, **estimación no certificada**. La aceptación offline completa no autoriza cambiar ese porcentaje automáticamente.

## Entorno Go 1.23.2 y dependencias offline del proyecto

**OBLIGATORIO.** `go.mod` declara `go 1.23.2`. El archivo compartido `scavium-go123-dependencies-impl26-v2.zip` fue abierto y su integridad ZIP comprobada en este corte; SHA-256: `2925384283ad823285e852fc77208f7d8fd38e3274f04cce38700b7cf0d4d4c7`. El usuario indica que contiene **166 módulos Go** y metadatos históricos `.mod`. El ZIP tiene estructura `cache/download/...`. No confundir disponibilidad en este chat con disponibilidad futura.

1. **Buscar primero** el ZIP en Fuentes compartidas del proyecto SCAVIUM Faucet; verificar acceso a los bytes, apertura y extracción real, no solo el nombre listado.
2. Si está disponible, extraer en un directorio aislado, validar integridad y preparar un caché/proxy local de Go. Ejemplo orientativo: `GOMODCACHE=/ruta/cache GOPROXY=file:///ruta/cache/download GOSUMDB=off GOTOOLCHAIN=local go mod download` (ajustar la ruta a la estructura real extraída). Luego ejecutar verificaciones con `GOMODCACHE=/ruta/cache GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`; no usar Internet. Comprobar que las dependencias efectivamente resuelven antes de declarar PASS.
3. Si no se puede acceder a los bytes, solicitar al usuario adjuntar el ZIP **antes** de pruebas que requieran dependencias ausentes; no reconstruir ni pedir los 166 módulos cuando el compartido funcione.
4. Mantener **Go 1.23.2**, no actualizar innecesariamente `go.mod`, `go.sum`, dependencias ni toolchain. La versión de Go del servidor del usuario puede diferir; el contrato de este repositorio es `go 1.23.2`.
5. Mantener dependencias fuera de todos los ZIP incrementales de implementación.
6. Documentar siempre evidencia real con **PASS, FAIL, NO EJECUTADO o INTERRUMPIDO**, indicando origen usuario/local. No inferir éxito de la sola existencia de archivos.

## Reglas operativas innegociables de la implementación 26

- Proyecto exclusivo SCAVIUM Faucet PhaseX en `scavium-netgen`; **NO cambiar implementación 26**, ni mezclar GERYON/Wallet como proyectos separados.
- **ZIP completo actualizado del usuario es la única verdad**: inspeccionar su estructura, código, tests y docs; no inferir que el ZIP parcial anterior es la base. Antes de editar: archivos leídos, archivos por intervenir, plan mínimo. Auditar primero los 46 contratos y el informe estático.
- **Iteraciones internas reales y múltiples**: identificar defectos, implementar correcciones de producción o tests relevantes, ejecutar regresiones, volver a inspeccionar, acumular hitos, documentar y entregar **un único ZIP diferencial acumulativo** cuando haya un conjunto significativo. Informar hitos al completarlos, no fingir iteraciones. Si no hay defectos, no inventar parches.
- ZIP incremental: solo archivos nuevos/modificados, rutas relativas intactas, excluir dependencias/cachés/artefactos; comparar bytes contra el ZIP completo 1619 del usuario; validar CRC e inventario. **No aplicar hasta que el asistente lo indique y el usuario decida**.
- No hacer Git commits, ramas, merges, despliegues, pagos reales ni operar fondos sin autorización explícita.
- Seguridad: fail-closed en RPC incierto, timeouts, receipt ausente, reorg, drift de ChainID/hash/sender/nonce/firma, journal corrupto, leases/fences perdidos; evitar doble pago, no rebroadcast automático incierto; journal firmado durable, estados `sending`, idempotencia, UNIQUE, transacciones SQLite, fencing multiproceso, auditoría, rollback, compatibilidad API y migraciones. No relajar pruebas adversariales.
- Mantener audit trail detallado y explicar deuda técnica/decisiones. Evitar refactors extensos, dependencias pesadas y modificaciones innecesarias. Validar Go 1.23.2 offline.
- Distinguir testigos parciales de cierre real. Informar pruebas realmente ejecutadas y pendientes; no declarar PhaseX cerrado hasta validación integral aplicable.

## Próxima tarea recomendada — iteración 1620 en adelante

1. Reabrir ZIP completo 1619 y comparar contra auditoría estática, matriz 46 contratos y roadmap X.1–X.7; localizar **11 contratos sin testigo** y, más importante, defectos funcionales concretos aún abiertos. No perseguir solo el contador de testigos.
2. Auditar rutas administrativas, registro y revisión de tokens, autenticación/ownership, consistencia SQLite/in-memory, rollback/auditoría, precedencia config y casos adversariales. Tras 1613–1619, proteger HTTP `404/405/503`, `Allow`, rutas con barras e IDs vacíos; no reintroducir regresiones.
3. Profundizar reconciliación, leases/fencing, reinicios y cancelación, finality/reorg, autoridad on-chain y pruebas multiproceso. Hacer cambios de producción **solo cuando haya un fallo reproducible**. Mantener la aceptación offline 1576 PASS como línea de base; repetir al final de una tanda amplia.
4. Preparar plan de pruebas EVM reales, Wallet/navegador, testnet, reorg/finality y validación operativa **sin ejecutarlas sobre fondos ni servicios reales sin permiso**. Las pruebas reales estaban diferidas hasta finalizar implementación; no reinterpretar como autorización.
5. Tras varias pasadas 1620+, entregar ZIP diferencial acumulativo con documentación, comandos, PASS/FAIL/pendientes, riesgos y porcentaje fundamentado. Si no se alcanzó un conjunto útil, seguir iterando y no pedir aplicación prematura.

## Inventario y comprobaciones del material recibido

- ZIP completo del usuario: integridad CRC PASS, SHA-256 arriba; contiene `go.mod` con `go 1.23.2`.
- ZIP dependencias compartidas: integridad CRC PASS, SHA-256 arriba, entradas `cache/download/...`; **no se ejecutó restauración de dependencias en este corte**, porque la tarea fue documental.
- Registros `go_test(1).log`, `go_test_race(1).log`, `Texto pegado(20261121-230747).txt`, `acceptance.pass`: revisados; todos muestran PASS según su alcance.
- Sin nueva modificación de código productivo en este corte. **No generar un incremental 1619 redundante**. Próximo número 1620.

## Cómo iniciar el próximo chat

Adjuntar el ZIP completo `scavium-netgen-phaseX.impl26.iter1472-1619.zip` y el archivo `SCAVIUM_Faucet_Impl26_PROMPT_MAESTRO_Corte1619.md`; indicar que 1619 está aplicado y aprobado offline, y pedir continuar desde 1620. Verificar que el archivo de dependencias esté accesible desde Fuentes; si no, adjuntarlo cuando se requieran pruebas. Mantener los dos ZIP separados.

---

## Addendum de continuidad 2137–2139 (no sustituye el prompt maestro anterior)

Tras aplicar el diferencial 2137–2139 sobre el repositorio completo 2136, el siguiente corte es **2139**, próxima iteración **2140**. Consultar `SCAVIUM_Faucet_Impl26_HANDOFF_Corte2139.md` y el apéndice 2137–2139 del audit estático acumulativo. Cambios: control de índices EVM mixtos y preflight fail-closed de batch/timeout en llamadas directas del watcher. Pruebas offline locales `chain`, `faucet` y `go vet chain` PASS; suite general, race general, SQLite completa, E2E formal y blockchain/Wallet real no ejecutados aquí. Mantener estimación 82%/18% y continuar auditoría profunda X.7, journal, recovery y persistencia antes de certificar. Dependencias: `scavium-go123-dependencies-impl26-v2.zip`, Go 1.23.2, GOPROXY=off después de restaurar proxy local. No ejecutar transacciones reales antes de concluir implementaciones y recibir autorización.
