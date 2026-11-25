# SCAVIUM Faucet — PROMPT MAESTRO AUTOCONTENIDO — Impl26 / corte validado 2404

## Estado validado al corte 2404 (24/11/2026)

- **Fuente de verdad:** ZIP completo del usuario `scavium-netgen-phaseX.impl26.iter2404.zip` (repositorio con carpeta raíz `scavium-netgen/`), integridad ZIP PASS. SHA-256: `3b53d4840d558ea9e8e2fdacc52b71877bb29bd6c26944345f91285561cff672`. El usuario confirma aplicado **2404** sobre 2403. **Próxima iteración 2405**; mantener **implementación 26** sin renumerar.
- **No reaplicar** diferenciales 2243–2404; el ZIP completo 2404 es la nueva base de trabajo para el próximo chat. Los ZIP futuros deben contener **solo archivos nuevos/intervenidos respecto de 2404**, con rutas correctas y sin archivos sin modificar. Si el usuario entrega nueva base, esa pasa a ser fuente de verdad.
- Evidencia aportada por el usuario: `verify-impl26-iter2136-stuck-inventory.sh` PASS; `verify-impl26-iter2120-acceptance.sh` PASS; `verify-impl26-iter2400-sqlite-partition.py --batch-size 25 --timeout 900` PASS **1362 pruebas principales, 55/55 lotes**; `verify-impl26-iter1576-resumable-full-acceptance.sh` PASS fase normal **30 paquetes / 4590 tests/subtests**, pero **FAIL/INTERRUMPIDO en fase race SQLite** sobre 2403; `go test -count=1 -timeout=1800s ./...` PASS global sobre 2403 (SQLite 372.708 s); `go test -race -count=1 -timeout=1800s ./...` FAIL sobre 2403 en `TestRecovery905RestartedUnknownReorgAndCanonicalResolution/provider-outage` por `reconciliation fence stale, expired or corrupt` (SQLite 1141.106 s).
- Corrección **2404**: TTL del fixture de test 905 de **15 s a 90 s**; sin cambios productivos. Prueba focalizada con race PASS, diez repeticiones PASS (evidencia del asistente en chat anterior). **Evidencia final del usuario sobre 2404:** `source scripts/impl26-offline-env.sh; go test -race -count=1 -timeout=1800s ./...` **PASS global**, SQLite **966.768 s**, admin 105.281 s, app 85.103 s, faucet 143.699 s; restantes paquetes con tests PASS. No se reportan fallos. El usuario no repitió suite normal sobre 2404, y no es necesario atribuirla falsamente al nuevo corte.
- `go vet ./...`: **PENDIENTE**. Aceptación formal E2E X.1–X.7, blockchain/Wallet real, despliegues y fondos: **NO EJECUTADOS**; prohibidos sin cierre de implementaciones y autorización del usuario. Inventario histórico 46 contratos / 42 testigos offline / **0 contratos certificados formalmente E2E**, a reconciliar con matriz actual.
- Estimación histórica **82% completado / 18% pendiente**, orientativa y no recalculada por cantidad de tests. La suite PASS no equivale a certificación integral ni cierre productivo. **Decisión: 2404 validado como corte de desarrollo y apto para continuar en chat nuevo; NO declarar listo para producción.**

## Contrato de trabajo inmutable

1. SCAVIUM Faucet PhaseX, repo `scavium-netgen`, **implementación 26 inmutable**. Leer ZIP completo actual, auditoría y handoffs antes de editar. No mezclar SCAVIUM Wallet u otros proyectos.
2. **Iteraciones internas reales, numerosas, acumulativas** sobre el mismo árbol: inspeccionar código, reproducir defecto, corregir producción cuando corresponda, agregar/regresar pruebas, verificar normal y `-race`, iterar hasta cerrar un bloque sustantivo. No inventar números ni PASS; informar hitos comprobados mientras se avanza.
3. Entregar **un solo ZIP incremental diferencial** respecto del **último ZIP completo aplicado (2404)**, con únicamente archivos nuevos o modificados, rutas relativas al repo y sin carpeta raíz extra, dependencias, secretos ni artefactos. Si se entrega acumulativo por necesidad, distinguir explícitamente de diferencial. CRC/SHA-256 y verificación de diff obligatorios.
4. Mantener `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md` **append-only**, preservando todos los bytes históricos; registrar hallazgos, decisiones, tests y límites. Generar handoff y próxima tarea. No repetir la pérdida de auditoría posterior a 1619.
5. Preservar **fail closed**, no doble payout, journal durable, atomicidad, idempotencia, canonicalidad EVM, finality/reorg, autoridad de lease/fencing, owner/generation monotónicos, nonce, hash, chain ID, sender, recipient, cantidad y UTC/nanosegundos. No usar `julianday('now')` como autorización temporal donde se exige precisión Go. No relajar controles productivos para pasar tests.
6. Ejecutar pruebas offline con Go 1.23.2 y dependencias compartidas; pruebas reales con blockchain/Wallet/fondos/despliegues **solo después de completar implementaciones y con autorización expresa**.
7. Informar porcentajes como estimaciones, pendientes concretos y decisión **APLICAR / NO APLICAR**. No pedir al usuario repetir suites ya PASS sin necesidad técnica. Preparar continuidad antes de agotar el chat.

## Entorno Go 1.23.2 y dependencias offline del proyecto

- El archivo compartido `scavium-go123-dependencies-impl26-v2.zip` contiene 166 módulos Go y metadatos de resolución, incluidos `.mod` históricos. **Buscar primero en Fuentes compartidas del proyecto SCAVIUM Faucet**. Comprobar acceso real a bytes, CRC, integridad y extracción; aparecer listado NO garantiza acceso.
- Si accesible, extraer en un directorio aislado y restaurar usando un proxy local de módulos Go (por ejemplo `GOPROXY=file:///RUTA/cache/download GOSUMDB=off GOTOOLCHAIN=local GOMODCACHE=/RUTA/cache go mod download`); después verificar con `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`, ajustando las rutas al contenido real del ZIP. Ejecutar `source scripts/impl26-offline-env.sh` cuando corresponda y comprobar `go version` y `go env GOMODCACHE`.
- Si el archivo compartido no es accesible, solicitar que se adjunte antes de intentar pruebas que requieran dependencias faltantes. No regenerar ni volver a pedir los 166 módulos si el ZIP compartido funciona. Mantener el ZIP de dependencias **separado** de incrementales.
- Conservar compatibilidad **Go 1.23.2**. No actualizar `go.mod`, `go.sum`, toolchain ni dependencias sin justificación y autorización.
- Registrar siempre evidencia real de pruebas, origen (usuario o asistente) y estado `PASS`, `FAIL`, `PENDIENTE`, `NO EJECUTADO` o `INTERRUMPIDO`.

## Próxima tarea — desde 2405

1. Partir exclusivamente del ZIP completo aplicado `scavium-netgen-phaseX.impl26.iter2404.zip`. Inspeccionar `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md`, `phasex-extensions-roadmap.md`, `phasex-impl26-iter1227-1229-crossphase-acceptance-matrix.md`, handoffs 2242–2404 y `.agent` si existe. Reconciliar cobertura con contratos X.1–X.7 y testigos faltantes PX1.1/PX1.2/PX1.3/PX6.1. Evitar reabrir el fallo 905 ya resuelto sin nueva evidencia.
2. Ejecutar `go vet ./...` (pendiente), analizar hallazgos reales, reparar con pruebas. Revisar la **brecha entre 42 testigos offline y 46 contratos**, la certificación formal pendiente y la matriz de aceptación; seleccionar un bloque de producción verdaderamente pendiente y avanzar de extremo a extremo.
3. Priorizar cierre productivo integrado de X.7: recuperación multiproceso, journal firmado/Ack, lease/fencing durante RPC/commit, crash/SIGKILL/restart, idempotencia/no doble pago, finality/reorg, canonicalidad y atomicidad. Verificar cobertura existente antes de agregar duplicados; probar fallos reales, no solo fixtures.
4. Continuar X.1–X.6, paridad SQLite/in-memory, API/config/OpenAPI/frontend y evidencia de contratos. Separar validación automatizada offline de aceptación E2E real. Proponer protocolo de certificación sin ejecutar fondos ni despliegues reales.
5. Iterar múltiples veces con cambios acumulativos, actualizar auditoría sin truncar y generar un único ZIP **2405–N diferencial respecto de 2404**, más documentos de continuidad. Ejecutar pruebas focalizadas normal/race y las globales al cierre si es viable; informar exactamente PASS/FAIL/PENDIENTE, decisión de aplicación y porcentaje.

---

# PROMPT MAESTRO HISTÓRICO 2242 ÍNTEGRO — PRESERVADO SIN SUPRIMIR CONTENIDO

# SCAVIUM Faucet — PROMPT MAESTRO AUTOCONTENIDO — Impl26 / corte 2242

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
# Cronología técnica 2137–2242 (audit original preservado)

## Iteraciones 2137–2139 — revisión de evidencia EVM y entradas directas del watcher

**Base:** ZIP completo 2136. **Auditoría histórica precedente conservada íntegra.**

- **2137 — código productivo:** `validateReceiptEvidence676` rechazaba índices duplicados o descendentes solo cuando ambos índices eran distintos de cero. Un proveedor que emitiera `[3,0]` pasaba el control y podía llegar a un estado terminal. Ahora se rechaza un cero después de un índice poblado; se conservan las listas `[0,0]` de fixtures legados y los índices crecientes. Test `watcher_receipt_mixed_log_indices_iter2137_test.go` prueba éxito y reversión sin persistencia terminal.
- **2138 — código productivo:** la entrada directa `watchReceipts` no comprobaba el límite positivo de batch que sí comprobaba `Run`. Se agrega preflight fail-closed previo a inventario y regresión para 0 y -1.
- **2139 — código productivo:** la entrada directa `reconcileStuck` no comprobaba límite positivo ni timeout no negativo que sí comprobaba `Run`. Se agrega preflight fail-closed previo a inventario y regresión de ambas condiciones.

**Pruebas locales Go 1.23.2 offline:** paquete `chain` PASS; paquete `faucet` PASS; `go vet` paquete `chain` PASS. Suites globales, race global, SQLite completo, 46 E2E formales y blockchain/Wallet real NO EJECUTADOS en esta intervención. El resultado no certifica X.7 ni cierra PhaseX. Próxima iteración 2140. Estimación histórica 82%/18% conservada sin reinterpretación.

---

## Iteraciones 2140–2143 — validaciones terminales y límites de inventario (corte en desarrollo; NO APLICAR)

**Base acumulada:** 2136 + 2137–2139. Las secciones históricas precedentes permanecen intactas.

- **2140:** `confirmObserved642` rechaza claim ID vacío, hash cero y contadores block/gas fuera del rango signed INTEGER SQLite antes de cualquier adaptador de persistencia. Pruebas adversariales en `watcher_terminal_inputs_iter2140_test.go`.
- **2141:** `failObserved642` rechaza claim ID vacío y hash cero, incluyendo adaptadores legacy. Pruebas adversariales en el mismo archivo.
- **2142:** `watchReceipts` comprueba que `ListPendingTransactions` no devuelva más elementos que el `BatchSize` solicitado. Ante incumplimiento rechaza el inventario completo antes de cualquier RPC de blockchain o persistencia terminal; prueba `TestWatcher2142RejectsOversizedPendingInventory`.
- **2143:** `reconcileStuck` rechaza inventarios de `ListStuckSending` mayores al límite solicitado, antes de procesar diagnósticos; prueba `TestWatcher2143RejectsOversizedStuckInventory`.

**Verificación local:** Go 1.23.2; cache offline restaurada desde `scavium-go123-dependencies-impl26-v2.zip`; `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/chain` **PASS**; `go vet ./cmd/scavium-faucet/internal/chain` **PASS**. Un primer intento de suite completa agotó el tiempo de ejecución durante la compilación inicial de dependencias; el segundo intento finalizó PASS. Pruebas globales, SQLite integral, race global y E2E real **NO EJECUTADAS** en este corte.

**Pendiente:** auditoría sustantiva de X.7, persistencia SQLite/journal, crash recovery, paridad memoria/SQLite, certificación 46 contratos. La estimación histórica 82%/18% se mantiene sin ajuste. **No entregar/aplicar** este corte aislado: acumular implementaciones antes de preparar diferencial final.

### Iter2144-2145 — nil-safe watcher configuration (work in progress; NOT APPLY)

- Iter2144: `WithSafetyGuard612` now preserves a nil receiver instead of panicking during optional watcher wiring. The existing `Run` and polling preflight remain responsible for rejecting an absent watcher before store/RPC access.
- Iter2145: `RequireReceiptFence642` now preserves a nil receiver instead of panicking; no receipt-fence policy is relaxed for valid watcher instances.
- Regression: `watcher_configuration_nil_iter2144_test.go` verifies both nil configuration paths and their fail-closed execution entrypoints.
- Local verification: `go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/chain` PASS; `go vet ./cmd/scavium-faucet/internal/chain` PASS; focused SQLite pending-inventory test PASS. A combined full SQLite/faucet test command exceeded the execution limit and is **INTERRUPTED/NOT CERTIFIED**; it is not counted as PASS.
- These are defensive startup hardening changes only; X.7 durable authority, cross-process recovery and the formal PhaseX acceptance matrix remain open. No blockchain or Wallet live tests were run.

### Iter2146-2148 — EVM log validity and bloom consistency (offline)

- Iter2146: `validateReceiptEvidence676` now rejects more than four EVM indexed log topics, including before confirmation-depth shortcuts and for both successful/reverted receipts. The EVM LOG0..LOG4 instructions cannot produce a fifth topic. Regression: `watcher_receipt_topics_iter2146_test.go`.
- Iter2147: a populated receipt bloom must equal `types.CreateBloom(receipt)`; identical but internally contradictory RPC responses are not sufficient evidence for terminal persistence. Preserve legacy all-zero/omitted bloom fixture behavior. Regression: `watcher_receipt_bloom_iter2147_test.go`.
- Iter2148: when the second receipt changes its bloom, the watcher leaves the claim pending instead of returning a new malformed-evidence error; this preserves the pre-existing reorg/recheck contract while still failing closed for stable contradictory bloom metadata. Existing `TestWatcher684ChangedReceiptEventEvidenceRemainsPending/bloom` covers this distinction.
- Verification: Go 1.23.2; `GOMODCACHE=/mnt/data/scavium-modcache GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/chain` PASS; `go vet ./cmd/scavium-faucet/internal/chain` PASS with same offline environment. Real blockchain/Wallet integration NOT RUN by user agreement.
- Remaining: production X.7 cross-process fencing, durable journal crash recovery, SQLite atomicity/parity and PhaseX 46 E2E certifications remain open. No functional completion percentage increase claimed for these narrow hardening iterations.

### Iter2149-2150 — uint256 boundary at terminal SQLite commit (cumulative, NOT APPLY)

- Iter2149: `validateTerminalEvidence637` now rejects a persisted sent request whose canonical decimal `amount_wei` exceeds 256 bits, within the same SQLite transaction as the terminal request/transaction mutations. Previously the watcher inventory rejected this amount, but direct observed and legacy terminal routes could bypass the inventory and close the corrupted payout. This is a genuine cross-entrypoint safety discrepancy; the fix applies to confirmed and reverted receipts alike.
- Iter2149 regression: `terminal_uint256_iter2149_test.go` corrupts the sent request to `2^256`, calls all four observed/legacy confirm/fail routes, and verifies both request and transaction remain `sent` after rollback. Four subtests PASS.
- Iter2150 boundary regression: `terminal_uint256_boundary_iter2150_test.go` checks the exact maximum valid `2^256-1` amount remains accepted by all four terminal routes. Four subtests PASS. This avoids accidentally introducing a smaller-than-EVM limit.
- Local Go 1.23.2 offline verification: `GOMODCACHE=/mnt/data/scavium-modcache GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local go test -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestTerminal2149|TestTerminal2150' -v` PASS; selected chain/faucet/SQLite regressions PASS; `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS.
- No production blockchain or Wallet tests run. Full global and race suites not certified in this iteration. Continue accumulating; do not request application of a small incremental yet. Historical functional estimate remains 82% implemented / 18% pending, subject to PhaseX 46-contract acceptance and substantive X.7 recovery/fencing review.

## Iter2151-2152 — canonical sent chronology in paginated watcher inventory (2026-11-23)

- Production correction in `cmd/scavium-faucet/internal/store/sqlite/store.go`: the global `ListPendingTransactions` sent chronology loop now rejects parseable but noncanonical persisted timestamp representations for all four fields (`requests.created_at`, `requests.updated_at`, `transactions.created_at`, `transactions.updated_at`). Previously `validateTerminalChronology1698` rejected those representations only during terminal persistence, after watcher RPC work. The global read-snapshot inventory now applies the same canonical UTC formatting fence before returning any pending claim.
- Regression `watcher_chronology_canonical_iter2151_test.go`: four independent mutations replace canonical `Z` timestamps with parseable `+00:00` representations on the second sent claim, while requesting a one-row page. All four must fail closed without returning a partial inventory. The second-row setup is the Iter2152 beyond-LIMIT adversarial case.
- Verification: directed `TestPendingChronology2151|TestTerminal2149|TestTerminal2150` PASS; broader `TestWatcher|TestPending|TestTerminal` on chain and sqlite PASS; `go vet` chain/sqlite PASS. Global `go test ./...`, race, and real blockchain/Wallet tests NOT RUN in this turn. Offline Go 1.23.2 using `GOMODCACHE=/mnt/data/scavium-modcache GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`.
- This is an open cumulative working cut. NO APLICAR. Estimated remaining 18% unchanged. Continue X.7 persistent authority, signed journal recovery, SQLite atomicity and E2E contract certification before delivery.

## Iter2153 — direct terminal SQLite chain-counter integrity (2026-11-23)

- Functional defect: `ListPendingTransactions` already rejected negative or non-INTEGER `transactions.block_number` / `gas_used` before watcher RPC, but direct terminal callers bypassing inventory could still finalize a corrupt `sent` row. Confirmation overwrote the invalid counters, erasing the evidence; failure left it persisted. Both paths could commit an inconsistent payout record.
- Production fix: `validateTerminalChronology1698`, shared by observed-hash-bound and legacy confirm/fail routes, now checks the original SQLite storage class and nonnegative values for both counters inside the same write transaction **before** any terminal UPDATE. This location was selected after a failing adversarial test demonstrated that validation in `validateTerminalEvidence637` (after UPDATE) was too late for confirmation. Fail closed and rollback without altering request/transaction statuses.
- Adversarial regression: `terminal_chain_counters_iter2153_test.go` covers both counters, negative INTEGER, malformed TEXT, BLOB, and four terminal routes (24 cases), verifying both statuses remain `sent`. An attempted NULL corruption is already blocked by the schema's NOT NULL constraint; that impossible fixture was removed from the test.
- Verification: `TestTerminal2153` PASS; `TestTerminal2150AcceptsMaximumUint256Amount` PASS; `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS with Go 1.23.2, `GOMODCACHE=/mnt/data/scavium-modcache`, `GOPROXY=off`, `GOSUMDB=off`, `GOTOOLCHAIN=local`. Global and race suites NOT RUN. Real blockchain/Wallet deferred.
- Cumulative working cut remains open. NO APLICAR. Historical estimate 82% implemented / 18% pending unchanged. Next: substantive X.7 persistent authority, crash recovery and journal atomicity, then full acceptance.

## Iter2154 — repair of empty adversarial regression table (2026-11-23)

- Audit finding: the cumulative working-tree `terminal_chain_counters_iter2153_test.go` had an empty composite-literal input table (`[]struct{name string; value any}{}`), so its nested `t.Run` loops executed **zero** cases despite the previous report claiming 24/24 PASS. This was a test coverage defect, not proof of an additional production bug. Corrected the table to negative INTEGER (-1), malformed TEXT, and BLOB inputs for each of `block_number` and `gas_used`, across the four modern/legacy confirm/fail routes: 2 x 3 x 4 = 24 actual subtests.
- Directed verification: `go test -count=1 -timeout=90s ./cmd/scavium-faucet/internal/store/sqlite -run TestTerminal2153RejectsCorruptPersistedChainCounters -v` PASS with all 24 named subtests shown in output. Follow-up directed regression `TestTerminal2153RejectsCorruptPersistedChainCounters|TestTerminal.*2150|TestPendingChronology2151` PASS; `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS. Go 1.23.2, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local, local module cache.
- The earlier assertion that 24 cases had run before this repair was inaccurate and is explicitly superseded by this verified evidence. The underlying Iter2153 production guard was unchanged. Global, race and real-chain suites NOT RUN.
- Cumulative working cut OPEN, NO APLICAR. Functional estimate remains historical 82% / 18% pending, not newly measured. Next substantive work: X.7 persistent fencing, crash recovery, journal and SQLite concurrency.

## Iter2155-2156 — cross-claim terminal receipt uniqueness (offline)

- Iter2155: `validateTerminalEvidence637` now rejects a transaction hash shared by any other claim inside the same SQLite terminal write transaction, using case-insensitive comparison. The existing watcher pending inventory rejected duplicate hashes among sent claims, but direct observed/legacy terminal entrypoints could bypass that inventory; SQLite's `UNIQUE(tx_hash)` does not protect against hex case variants. The fence includes terminal sibling rows because a payment already completed or failed cannot become evidence for a second claim. All errors roll back both status changes.
- Iter2156: adversarial matrix covers observed/legacy confirmation and failure with a sibling transaction in `sent`, `confirmed`, or `failed` status (12 cases), preserving each original status. Directed regressions include iter2153 counter corruption and iter2150 maximum uint256 boundary.
- Evidence: `go test -count=1 -timeout=90s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestTerminal2155RejectsCrossClaimReceiptReuse|TestTerminal2153RejectsCorruptPersistedChainCounters|TestTerminal2150AcceptsMaximumUint256Amount'` PASS; `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS; Go 1.23.2, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local, offline GOMODCACHE.
- Not run: full SQLite suite, global `./...`, global `-race`, actual blockchain/Wallet E2E. The estimated 82% functional completion / 18% pending remains historical, not recertified.
- Delivery: internal cumulative work only; DO NOT APPLY until additional substantive PhaseX blocks are closed and the final differential ZIP is verified.

### Iter2157 — Ack case-insensitive cross-claim payment ownership (internal WIP; not for application)

- Source: `cmd/scavium-faucet/internal/store/sqlite/store.go` (`Ack`).
- Finding: terminal receipt-bound transitions already reject a transaction hash shared by two claims, but `Ack` is an earlier durable sending-to-sent boundary. The SQLite UNIQUE constraint is case-sensitive for TEXT, so a sibling transaction with differently capitalized hexadecimal hash can evade exact uniqueness. The watcher then inherits ambiguous on-chain payment ownership.
- Change: before inserting a nonzero transaction hash, check `lower(tx_hash)=lower(?)` for all other request IDs within the same Ack write transaction; reject and roll back the entire Ack on collision. All sibling statuses are included. Existing zero-hash dry-run behavior remains unchanged.
- Adversarial witness: `ack_cross_claim_iter2157_test.go` covers sent, confirmed and failed sibling states, case-variant hashes, rejected acknowledgement, unchanged `sending` reservation and zero inserted transaction rows.
- Verification: `go test -count=1 -run '^TestAck2157' -timeout=90s ./cmd/scavium-faucet/internal/store/sqlite` PASS; directed `Test(Ack2157|Terminal2155|Terminal2153)` PASS; `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS. All offline Go 1.23.2 using `GOMODCACHE=/mnt/data/scavium-modcache`, `GOPROXY=off`, `GOSUMDB=off`, `GOTOOLCHAIN=local`.
- Not run: full SQLite, global, race, real chain and Wallet E2E. This iteration does not certify X.7 or the 46 E2E contracts.
- Status: internal accumulated work, NO APLICAR; keep historical estimated 82% / 18% until larger functional closure.

### Iter2158-2159 — Ack journal-first payment ownership (offline, cumulative WIP)

- Iter2158: `Store.Ack` now rejects a hash belonging to another claim's durable `signed_transaction_attempts` row, including a case-variant hash and resolved attempts. The guard runs inside the same SQLite write transaction as the sending-to-sent mutation and complements the `transactions` cross-claim guard from iter2157. Without this check, a direct legacy Ack could claim an already-signed payment before the journal owner had a `transactions` row. On failure the claim remains `sending` and no transaction row is inserted.
- Iter2159: an adversarial regression covers a legacy/corrupt BLOB-encoded journal hash and confirms that SQLite TEXT casting does not bypass ownership. Test cases use direct Ack deliberately, because normal DequeueBatch already blocks an unresolved journal or another sending reservation; testing only DequeueBatch would not exercise this boundary.
- Verification: `go test -count=1 -run 'Test(Ack2158|Ack2159|Ack2157|Terminal2155|Terminal2153|AckTransitionsToSent|AckRecordsTransactionRow)' -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite` PASS, and `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS with Go 1.23.2 offline. Global suites and real chain/Wallet tests NOT RUN. No formal E2E contract certified by this iteration.
- Implementation 26 remains immutable; this WIP must be applied only as one cumulative differential against complete base 2136 after integration approval, not stacked over overlapping incrementals.

## Iter2160-2162 — Signed-journal cross-claim ownership at terminal SQLite boundaries (2026-11-23)

- **2160 / production:** `validateTerminalEvidence637` now rejects a sent transaction whose canonical hash is owned by a *different* claim in `signed_transaction_attempts`, regardless of whether that signed attempt is resolved. The check is inside the same terminal SQLite transaction, after the existing transactions-table cross-claim check and before the terminal commit. It covers direct observed and legacy confirmation/failure entrypoints, including historic BLOB-stored journal hashes via `CAST(... AS TEXT)` and case-insensitive hexadecimal comparison. This closes the gap between the Ack journal fence (iter2158) and legacy terminal calls that can bypass watcher inventory.
- **2161 / adversarial matrix:** 16 cases across four terminal entrypoints, two signed resolution states and two journal storage classes. Every case rejects ambiguous ownership and leaves the claim and transaction in `sent`.
- **2162 / restart evidence:** a second independently reopened SQLite handle rejects a legacy terminal confirmation using a hash reserved in another claim's durable signed journal; no partial terminal writes.
- **Offline directed verification:** `go test -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestTerminal2160|TestTerminal2162|TestTerminal2155|TestAck2158|TestAck2159'` PASS with `GOMODCACHE=/mnt/data/scavium-modcache GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`, Go 1.23.2. No real blockchain/Wallet testing, no full-suite or race certification in this slice.
- **Remaining:** authority X.7 process fencing/handoff, crash recovery, signed-journal lifecycle, SQLite concurrency/rollback, memory parity, formal 46 E2E contracts, API/config and traceability. Historical functional estimate remains 82% implemented / 18% outstanding; not a new measured percentage.


## Iteraciones 2163-2164 — validacion de expiracion de tokens X.7

- 2163: las operaciones de renovar, liberar y validar el lease de reconciliacion rechazan un token sin ExpiresAt o cuyo ExpiresAt supera la expiracion persistida. No se exige igualdad de expiracion: el contrato historico permite liberar con el token original despues de renovar el mismo epoch. La comprobacion ocurre en la transaccion SQLite que lee el registro de autoridad.
- 2164: pruebas adversariales de expiracion ausente/futura y compatibilidad de liberacion con token original renovado. `go test -count=1 -timeout=90s ./cmd/scavium-faucet/internal/store/sqlite -run "TestFence2163|TestFence2164|TestReconciliationFenceAcquireRenewRelease255|TestReconciliationFenceRenewExtends268"`: PASS offline Go 1.23.2. `go vet ./cmd/scavium-faucet/internal/store/sqlite`: PASS. Suite amplia de reconciliacion: INTERRUMPIDA por limite de ejecucion; no declarar PASS.
- No se ejecutaron pagos reales, blockchain, Wallet ni suite global. Mantener estimacion historica 82% / 18% y 0/46 E2E certificados.

## Iteraciones 2165-2166 — sentinel de liberacion y autoridad X.7

- **2165 / produccion:** `validUnownedFence918` rechaza ahora la combinacion imposible de `owner` no vacio y `expires_at='1970-01-01T00:00:00Z'`. El sentinel de liberacion pertenece exclusivamente a un lease sin propietario; antes, Acquire podia tratar esta corrupcion parcial como expiracion ordinaria y reemplazar el epoch. La lectura y el UPDATE siguen ocurriendo en la misma transaccion SQLite.
- **2165 / prueba adversarial:** `TestFence2165RejectsOwnedReleaseSentinel` confirma rechazo de adquisicion y preservacion de propietario/generacion ante registro corrupto.
- **2166 / pruebas adicionales:** `TestFence2166OwnedSentinelRejectedAcrossConnections` comprueba que lectura, liberacion y renovacion tambien fallan cerradas para el mismo registro corrupto. Nota: esta prueba usa una conexion existente; no constituye una certificacion de dos procesos independientes.
- **Verificacion offline dirigida:** `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local GOMODCACHE=/mnt/data/scavium-modcache go test -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestFence216[356]|TestFence2164|TestFence2165|TestFence2166'` PASS. No se realizaron pagos reales, blockchain, Wallet ni certificacion E2E.
- **Pendientes:** X.7 fencing entre procesos y handoff, recuperacion de caidas, journal firmado, atomicidad/concurrencia SQLite, paridad memoria, 46 contratos E2E, API/configuracion y trazabilidad. Estimacion historica sin recalcular: 82% implementado / 18% pendiente; 0/46 E2E certificados.


## Iter2167-2168 — token expiry and RFC3339 regression (2026-11-23)

- Iter2167: renewed durable reconciliation lease must not extend the authorization deadline of a previously issued token. Renew, release, and guarded validation reject an expired caller token even if persisted expiry remains live. Recheck token expiry before renew/release commit.
- Iter2167 adversarial test: expired old token rejected on renewal, release and read validation; current renewed token remains valid.
- Iter2168: adjusted preexisting fractional RFC3339Nano test to use a token expiry preceding the externally updated durable expiry, respecting the Iter2163 impossible-future-token invariant while retaining the original chronological-ordering assertion.
- Offline Go 1.23.2: targeted TestFence216(3|4|7) and TestReconciliationFence PASS; go vet sqlite PASS. No real chain/wallet tests.
- X.7 still open; this is not an integration signoff.

### Iter2169-2170: renewing recovery token continuity (2026-11-23)

- Iter2169: fixed a cross-iteration regression introduced by strict token-expiration checks (Iter2167). A successful heartbeat updated durable SQLite expiry but the renewing batch, RPC observation and final release retained the initial token. A slow receipt crossing the original TTL could therefore fail despite healthy renewals. The heartbeat now publishes refreshed tokens under a mutex; the renewing batch obtains snapshots at authority boundaries and RPC observation refreshes its token after the network call, before reserving the SQLite writer. The direct caller-owned fenced API retains fixed-token semantics and cannot silently borrow a heartbeat.
- Iter2169 adversarial test: a 600ms TTL with 1600ms receipt inspection requires multiple heartbeat renewals; unresolved payout remains unchanged, no broadcast occurs, and the lease is released for a subsequent owner. Existing 4-second slow-receipt regression also passes.
- Iter2170: directed regression on renewing batch and `go vet` SQLite PASS with Go 1.23.2 offline. No real chain/Wallet tests. Remaining X.7 multi-process/recovery and signed journal closure not certified. This WIP is not approved for deployment.

### Iter2171-2172: fail-closed nil authority providers (2026-11-23)

- Iter2171: `inspectAndRecordSendingObservationWithToken2169` now rejects a missing live-token provider before invocation, preventing a panic at an internal recovery boundary. Existing legitimate live-token and fixed-token callers remain unchanged.
- Iter2172: `reconcileConfirmedSignedTransactionsWithToken2169` similarly rejects a missing provider before invocation, avoiding an operator recovery panic. Both new adversarial tests PASS; renewing RPC heartbeat regression PASS with offline Go 1.23.2.
- No real blockchain/Wallet operations. X.7 handoff, journal recovery, crash safety, parity, and formal E2E certification remain OPEN. This cumulative artifact is WIP and not approved to apply.

### Iter2173-2174: second canonical RPC authority refresh (2026-11-23)

- Iter2173: fixed another renewing-recovery boundary. `resolveRecordedConfirmedInspection322` previously captured the fence token before a second canonical RPC and passed the same potentially expired token to the final fenced resolution, even if the heartbeat had renewed the same lease. Introduced `resolveRecordedConfirmedInspectionWithToken2173` to take a live synchronized token provider and refresh it after RPC. The fixed-token compatibility wrapper remains fixed-token; SQLite still performs its own transactional authority validation at commit. The batch path now passes its synchronized provider into the second RPC resolver.
- Iter2174: missing provider fails closed before RPC. Adversarial test ensures the pending claim is unchanged. Directed tests for 2169/2171/2172/2174 and `go vet` SQLite PASS with offline Go 1.23.2. No real blockchain or Wallet tests. Further multiprocess takeover and confirmed-receipt race scenarios remain open; do not infer E2E certification from these tests.

### Iter2175-2176: preflight before consulting live authority (2026-11-23)

- Iter2175: `resolveRecordedConfirmedInspectionWithToken2173` now validates the SQLite handle, context, cancellation and basic invocation inputs before calling the live reconciliation token provider. Four adversarial cases cover nil store, nil context, canceled context and invalid RPC; all reject without invoking the provider or changing the claim.
- Iter2176: moved local recorded-inspection evidence validation before the live token callback and SQLite fence preflight. Malformed or detached evidence cannot invoke a potentially stateful heartbeat provider. The new directed regression initially failed (callback invoked once), then passed after the ordering fix. Directed 2174-2176 and 937 handover tests PASS using offline Go 1.23.2.
- Scope: internal fail-closed preflight, not completion of X.7. Global/race suites and real blockchain/Wallet tests not run. No claim of 46 E2E contract certifications.

### Iter2177: batch operator preflight before authority callback (2026-11-23)

- Fixed `reconcileConfirmedSignedTransactionsWithToken2169`: a supplied live-token provider was called before validating the store, context, cancellation, RPC client and batch limits. An invalid operator invocation could therefore execute an external callback (including a panicking or stateful callback) before returning an input error.
- Preserved the Iter2172 missing-provider rejection while moving invocation validation before consulting a non-nil provider. A valid provider is still checked against the durable SQLite fence; this does not weaken fencing.
- New adversarial `TestFencedBatch2177DoesNotInvokeProviderOnInvalidInput` checks nil store, nil context, invalid bounds and cancelled context. Initial directed run exposed error-priority regressions; corrected ordering and reran. Iter2177 and Iter2172 PASS on Go 1.23.2 offline. No blockchain/Wallet real tests.
- X.7 multiprocess handoff, crash recovery, signed journal, concurrency, parity and formal E2E remain OPEN. WIP, not approved to apply.


## Iter2178 - Batch cancellation before token callback

Moved the per-claim cancellation check before the live authority callback in `reconciliation_batch_fenced_iter321.go`, preventing a canceled operator pass from invoking a potentially side-effecting provider. Directed regression: PASS.

## Iter2179 - Observation validation before token callback

Moved the post-observation live token read behind the persisted claim-bound evidence check. Invalid observation results now fail closed before the external callback. Directed regression: PASS. These changes do not certify multiprocess handoff or real blockchain integration.

## Iter2180 - Cancellation before batch completion token callback

The fenced batch now checks `ctx.Err()` before calling the external live-token provider at the completion boundary. A cancelled operator cannot trigger this callback after the final claim RPC. Targeted SQLite regression compilation and tests: PASS. No new branch-specific adversarial test yet.

## Iter2181 - Cancellation before final resolved-proof token callback

The fenced batch now checks `ctx.Err()` after final journal/inventory validation and before requesting a live token for durable resolved-proof validation. This is a fail-closed callback ordering hardening, not a multiprocess handoff closure. Targeted SQLite regression compilation and tests: PASS. No new branch-specific adversarial test yet.


## Iter2182-2183 — Fenced recovery must retain initial lease identity

- Iter2182: `reconcileConfirmedSignedTransactionsWithToken2169` pins the initial `(Owner, Generation)` after its first successful persisted fence validation. Every subsequent live-token read, including nested RPC inspection and confirmation resolution, is mediated by `stableToken`; a switched owner or generation produces a zero token and fails closed. Renewed expiry for the same identity remains permitted. No new payout broadcast path was added.
- Iter2183: adversarial tests cover changed generation and changed owner, assert no terminal proof and no payout broadcast; historical SIGKILL batch recovery and operator input regressions pass.
- Offline verification: `go test -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestFencedBatch218[23]|TestFence1133SIGKILLBatchRecovery|TestFencedBatch2177'` PASS; `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS.
- Remaining: real multiprocess lease transfer tests, crash/restart/journal durability, parity and 46 E2E contract certification. Real chain/Wallet testing deferred.

## Iter2184-2185 — Snapshot-bound authority refresh and cross-connection handoff

- Iter2184: after listing the signed journal, fenced recovery now checks the live generation-pinned token, not the token captured before the potentially blocking SQLite read. This closes a stale-authority boundary before any claim RPC work.
- Iter2185: adversarial test opens a second SQLite connection, releases the original lease and acquires a successor at the snapshot boundary; the original recovery must reject the changed owner before RPC and leave the pending claim unchanged. A same-connection handoff test checks the same invariant.
- Offline Go 1.23.2 verification: targeted tests `TestFencedBatch218[2345]|TestFence1133SIGKILLBatchRecovery|TestFencedBatch2177` PASS; `go vet` sqlite PASS. No real blockchain/Wallet operations.
- Still pending: full independent-process handoff/revocation under concurrent RPC, durable signed-journal crash closure, broad concurrency/race suites, and formal X.1-X.7 certification.

## Iter2186-2187 — Final journal authority and in-flight RPC handoff (WIP)

- **2186 (implementation):** `reconciliation_batch_fenced_iter321.go` rechecks context and the generation-pinned live SQLite fence immediately after the final unresolved signed-attempt journal read. This avoids trusting a journal snapshot obtained during lease revocation/handoff. The final proof and final snapshot checks remain in place; no network transaction is broadcast.
- **2187 (adversarial regression):** `reconciliation_rpc_handoff_iter2187_test.go` blocks the receipt RPC, transfers the persisted lease using a second SQLite connection, and updates the live token provider to a valid successor. The original batch must fail without confirming the claim or broadcasting.
- **Verification:** Go 1.23.2, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local, offline GOMODCACHE. Directed tests `TestFencedBatch2187|TestFencedBatch218[2345]|TestFence1139` PASS; `TestFencedBatch218[2345]` PASS. Real blockchain/Wallet testing deferred. This is not a full X.7 or 46-contract E2E certification.
- **Pending:** genuine independent-process fencing/handoff and crash recovery; signed journal closure, SQLite concurrency and rollback, parity, E2E, API/config and final documentary evidence. **NO APLICAR** while cumulative work remains unintegrated.

### Iter2188 — independent OS process handoff during receipt RPC (2026-11-24)
- Added `reconciliation_process_handoff_iter2188_test.go`. The helper is launched via `os/exec` as a distinct OS process with a separately opened SQLite connection. While the original reconciler is blocked in receipt RPC, the helper releases the original generation and acquires a successor lease.
- The predecessor must reject the now-revoked fence, leave the claim pending, preserve the absence of terminal payout proof, and never broadcast. This is a targeted offline adversarial test, not a real chain test.
- Targeted Go 1.23.2 offline test PASS. No production-code changes required for this scenario.

### Iter2189 — successor-token substitution across process handoff (2026-11-24)
- Extended the independent-process harness to replace the live token provider with the successor's persisted token after handoff. The running batch must remain pinned to its original owner/generation and fail closed.
- Targeted Go 1.23.2 offline test PASS alongside 2182–2185 and 2187. This verifies one RPC handoff boundary, not full X.7 certification.
- Global suite, race suite, all 46 E2E contracts and real blockchain/Wallet tests remain pending. Historical implementation estimate remains 82%/18%.

### Iter2190 — Reject already-resolved signed journal during Ack
- Discovered a crash/replay inconsistency: a request still in `sending` could have a signed attempt with non-NULL `resolved_at`, and `Ack` would accept it, potentially overwriting durable resolution evidence.
- `Ack` now fails closed with `ErrUnresolvedSignedTransaction` before changing the request or inserting a transaction when the signed journal was previously resolved.
- Reproduced the original defect with an adversarial cross-connection test (initially FAIL: Ack unexpectedly succeeded); targeted test PASS after correction.

### Iter2191 — Explicit recovery and offline verification
- Extended the same cross-connection test to assert zero partial mutations on rejection, followed by explicit restoration of `resolved_at=NULL` and a successful single acknowledgement.
- Targeted regressions `TestAck2005RejectsCommittedFutureJournalFromOtherConnection`, `TestSignedAttemptDurableFailClosedAndAck`, `TestAck2012RejectsCrossConnectionSignedPayloadReplacement` PASS.
- `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS with Go 1.23.2 offline; global and race suites not run. Real blockchain/Wallet tests deferred.
- X.7 and journal recovery are not certified closed; historical estimate remains 82%/18%.


### Iterations 2192-2194 — signed journal Ack restart/concurrency/atomicity (offline)
- 2192: persisted resolved journal with sending claim rejects Ack after SQLite close/reopen; verifies no status, journal or transaction mutation.
- 2193: simultaneous signed Ack calls produce exactly one successful acknowledgement, one transaction and one resolved attempt.
- 2194: injected SQLite trigger aborts journal resolution; request transition and transaction insertion roll back atomically; clean retry succeeds once.
- Offline Go 1.23.2: `go test -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run TestAck219[0-4]` PASS; `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS. No real chain/Wallet tests. No production code changed in 2192-2194; coverage only.

### Iterations 2195–2197 — durable signed Ack crash boundaries (offline)

- **2195**: After a signed `Ack` commits, close the original SQLite store, reopen the database, reject a replay, and verify exactly one durable transaction, one resolved journal entry, and a `sent` claim. PASS.
- **2196**: Inject a SQLite trigger failure at the transaction-row INSERT boundary. `Ack` must roll back the `sending -> sent` transition and preserve the unresolved signed journal. Remove the trigger and verify a successful retry. PASS.
- **2197**: Race signed `Ack` on two separately opened SQLite Store handles against one file. Require exactly one successful acknowledgement and one durable transaction/resolution. PASS.
- These iterations introduce **adversarial tests only**, not production modifications. Offline Go 1.23.2 targeted `TestAck219[0-7]` and `go vet` SQLite PASS. A full `go test ./...` run exceeded the available execution window; **not certified**. No real blockchain or Wallet tests were executed. Formal E2E contracts remain 0/46 certified. Historical estimate remains 82%/18% until an entire workstream closes.


## Impl26 iterations 2198-2200 — Ack durable atomicity (offline)

- **2198:** Injected SQLite `RAISE(ABORT)` on signed-journal resolution; verified rollback of request status, transaction row and unresolved signed attempt, then successful retry after removing trigger. PASS.
- **2199:** Reproduced **production defect**: `RAISE(IGNORE)` on journal UPDATE silently returned success, allowing `Ack` to commit sent status and transaction with an unresolved signed attempt. Fixed `Ack` to require exactly one affected resolution row when a signed attempt was previously read, or zero when no attempt existed. Reproduction FAIL before fix, PASS after fix.
- **2200:** Reproduced **production defect**: `RAISE(IGNORE)` on transaction INSERT silently returned success, allowing sent status and signed resolution with no transaction row. Fixed `Ack` to require exactly one inserted row for a nonzero hash. Reproduction FAIL before fix, PASS after fix.
- Go 1.23.2 offline: targeted `TestAck(219[0-9]|2200)` PASS; `go vet` SQLite PASS. Global and race suites not certified. No live blockchain/Wallet tests.
- Still open: X.7 full cross-process handoff; uncertain-payment recovery, signed-journal durable closure, SQLite parity/concurrency, 46 E2E contracts, API/frontend, docs. Historical estimate 82/18 unchanged pending complete closure.


## Impl26 iterations 2201–2203 — Ack persisted postconditions (offline)

- **2201**: a SQLite AFTER INSERT trigger can delete a transaction row after INSERT reports one affected row. Ack now verifies the transaction hash/claim witness still exists in the same write transaction. Adversarial rollback and retry PASS.
- **2202**: a SQLite AFTER UPDATE trigger can restore signed_transaction_attempts.resolved_at to NULL despite one affected row. Ack now verifies no pending attempt remains for a signed claim. Adversarial rollback and retry PASS.
- **2203**: a SQLite AFTER UPDATE trigger can restore requests.status to sending after one affected row. Ack now verifies the claim is actually sent before committing. Adversarial rollback and retry PASS.
- **Compatibility finding**: historical Ack may insert a transaction with an empty status when the caller supplies no status; the new durable transaction witness checks claim/hash rather than imposing a new status contract.
- Go 1.23.2 offline targeted `TestAck(219[0-9]|220[0-3])` PASS; `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS. Global and race suites not certified. Real blockchain/Wallet tests deferred.
- Scope: postcondition hardening of Ack, not complete certification of journal recovery or SQLite corruption resilience. Historical completion estimate remains 82% / 18%; 0/46 E2E contracts formally certified.


## Impl26 iterations 2204–2207 — terminal postcondition atomicity (offline)

- 2204: introduced `verifyTerminalPostcondition2204` inside the same SQLite write transaction. It checks both the request and its single payment transaction actually retain the expected terminal status, rather than trusting SQLite `RowsAffected` after an AFTER trigger.
- 2205: applied the postcondition to observed-receipt confirmation and failure.
- 2206: applied the same protection to legacy confirmation and failure.
- 2207: added an eight-case adversarial matrix (`terminal_postcondition_iter2204_test.go`) spanning observed/legacy, confirmed/failed, and AFTER-trigger restoration of either requests or transactions. Every case verifies full rollback to `sent` and a successful retry after removing the fault.
- Offline checks: targeted terminal and Ack regressions PASS; `go vet` for SQLite PASS. No live chain or Wallet tests. Full suite and race not certified.
- These checks prevent partial terminal closure, but do not certify all PhaseX E2E contracts or the full recovery pipeline.


### Iter2208-2209 — Failed-send retry postconditions (offline)

- 2208: `Store.Fail` now verifies the persisted status (`queued` or `failed`), reason, retry counter, canonical updated timestamp, and exact retry deadline in the same SQLite transaction. It also verifies no signed attempts or payout transactions were introduced by a trigger. A successful `RowsAffected` alone cannot authorize a release of a `sending` reservation.
- 2208: eight adversarial `AFTER UPDATE` trigger cases (queued/terminal crossed with status, retry_count, deadline, reason), including full rollback and successful retry after removing injected corruption. PASS.
- 2209: `BEFORE UPDATE RAISE(IGNORE)` adversarial test rejects silent suppression and permits a safe retry after removing the trigger. PASS.
- Offline directed regression `TestFail220|TestFail1992|TestTerminal2204|TestAck220` PASS; SQLite `go vet` PASS. Global and race suites not certified. No live blockchain/Wallet testing.
- Remaining: crash recovery, durable signed journal, X.7 fencing, full SQLite parity, 46 formal E2E contracts, API/configuration and final documentation. Historical estimated completion 82%, not formally measured. **DO NOT APPLY** until a broader implementation closure.


## Impl26 iterations 2210-2212 — manual review persistence boundary (offline, WIP)

- **2210:** `MarkSendingForManualReview` rejects a nil SQLite store, nil context, and cancelled context before opening a transaction.
- **2211:** review insertion requires exactly one affected row and a matching physically persisted record within the same SQLite write transaction; catches `RAISE(IGNORE)` and AFTER INSERT deletion. The fence is revalidated and cancellation checked before commit.
- **2212:** adversarial AFTER INSERT mutations of decision, hash, or generation are rejected and rolled back. A repaired retry succeeds.
- Verified offline with Go 1.23.2, `GOPROXY=off`, `GOSUMDB=off`, `GOTOOLCHAIN=local`, shared dependency cache: targeted review tests PASS; `go vet` SQLite PASS. No blockchain/Wallet calls.
- Scope: manual review proof persistence only. Does not certify X.7 or all 46 E2E contracts.


### Iterations 2213-2215 — operator review action persistence and input safety (offline)
- 2213: `RecordManualReviewAction` rejects nil store, nil context and cancelled context before SQLite operations.
- 2214: after inserting an operator action, the write transaction requires one affected row and independently checks the exact persisted action, actor, note, canonical timestamp and fence generation. `RAISE(IGNORE)`, AFTER DELETE and AFTER UPDATE mutations fail closed; rollback and clean retry verified for seven trigger cases. A second fence validation precedes commit. No payout state is changed.
- 2215: `ListManualReviews` and `ListManualReviewActions` reject missing stores and contexts; cancelled contexts return their error.
- Offline checks: targeted `TestReviewAction221[345]`, `TestManualReviewAction*`, `TestReview221[012]` PASS; `go vet` SQLite PASS. Full global and race suites not certified. Real blockchain/Wallet tests intentionally deferred.
- Remaining: complete uncertain-payment recovery, signed-journal integrity, cross-process authority, SQLite parity, 46 E2E contracts, API/config and documentation. Historical estimate remains 82% implemented, 18% pending; 0/46 formally certified.

### Iterations 2216-2217 — operator action cardinality and rollback (offline)
- **2216:** reproduced a real integrity gap: an AFTER INSERT SQLite trigger could append a second apparently valid operator action while preserving the exact requested action. Existing matching-payload and full-timeline checks accepted both. `RecordManualReviewAction` now captures the number of actions for the review before the INSERT and requires exactly one additional row before commit, in the same writer transaction. It then rechecks physical integrity, the full timeline, the reconciliation fence and cancellation. The first adversarial run failed (bug reproduced); after correction the test passed with no partial audit or payout mutation, and clean retry passed.
- **2217:** tested the same failure with an existing acknowledged action and an attempted escalation. The injected extra action is rejected without erasing the historical action, and a clean escalation succeeds after removing the trigger.
- Offline checks: `TestReviewAction221[3467]`, historical lifecycle and journal inventory tests PASS; `go vet` SQLite PASS. No real blockchain or Wallet tests. Full global and race suites not certified.
- Scope: operator audit append atomicity. It does not certify all X.7, recovery or the 46 E2E contracts.


### Iterations 2218-2219 — manual-review inventory atomicity (offline)
- **2218:** `MarkSendingForManualReview` checks the total review inventory before and after inserting the requested review under one SQLite writer transaction. A trigger injecting a second unauthorized review now causes rollback. `TestReview2218RejectsInjectedAdditionalReview`: PASS.
- **2219:** an equal-size replacement can hide loss of earlier audit history; the method also records the pre-insert maximum ID and requires all pre-existing review IDs to remain present. `TestReview2219RejectsDeletionOfPriorReview`: PASS.
- Regression `go test -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestReview|TestManualReview'`: PASS. `go vet ./cmd/scavium-faucet/internal/store/sqlite`: PASS (Go 1.23.2, offline modules).
- Scope: SQLite transactional postconditions only; neither actual chain RPC nor Wallet tests performed. Formal E2E contract certification still 0/46; X.7 and crash recovery remain open.

### Iterations 2220-2221 — exact historical evidence preservation (offline)
- **2220:** a manual-review AFTER INSERT trigger could mutate a previous review's decision in place while keeping count, ID and the newly inserted review intact. `MarkSendingForManualReview` now snapshots the complete existing review evidence in the same SQLite writer transaction and requires it to remain identical after insertion. `TestReview2220RejectsMutationOfPriorEvidence`: PASS; rollback and clean retry verified.
- **2221:** a review-action AFTER INSERT trigger could alter a previous operator note while keeping cardinality, chronology and uniqueness valid. `RecordManualReviewAction` now snapshots the existing action evidence for that review before insertion and requires it unchanged afterwards. `TestReviewAction2221RejectsPriorNoteMutation`: PASS; rollback and clean retry verified.
- Offline targeted regressions (`TestReview2220|TestReviewAction2221|TestReview2218|TestReview2219|TestReviewAction2217|TestManualReviewActionLifecycle291`) PASS; `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS with Go 1.23.2 offline cache.
- These are local transactional integrity improvements, not certification of full crash recovery, global/race suites, live blockchain/Wallet or the 46 formal E2E contracts.


## Iterations 2222–2224 — Integrated uncertain-payment recovery, offline
- **2222:** TestRecovery2222ManualReviewThenCanonicalAcrossRestarts exercises the same durable signed payout through missing receipt, fenced manual-review evidence, physical SQLite close/reopen, another unknown-receipt recovery, canonical receipt, and repeated recovery. Asserts one confirmation, one retained review, no unresolved journal and no broadcast. PASS.
- **2223:** Extended the integration sequence with a separate physical restart and an orphaned successful receipt (receipt block hash differs from canonical header). Recovery rejects it and persists no confirmation. PASS.
- **2224:** Before restart, operator records an acknowledged manual-review action under the original fence; the action and review remain intact after canonical recovery and subsequent restart. PASS.
- No production code changed in 2222–2224; the preexisting behavior passed this integrated scenario. Do not claim full E2E certification or real-chain testing.
- Offline Go 1.23.2 targeted tests: TestRecovery2222, TestRecovery905, TestConfirmedRecovery594, TestReview2220, TestReviewAction2221 PASS. `go vet` SQLite PASS. Global and race suites not certified.
- Remaining: cross-process fencing end-to-end, signed journal crash recovery across more fault points, SQLite atomicity, parity, API/OpenAPI and 46 formal E2E contracts (0 certified). Historical estimate 82%/18%, not recalculated.


### Iterations 2225-2227 — operator final callback authority boundaries (offline)

- Iter2225: second independent SQLite handle replaces both lease owner and generation during final operator callback. Original renewing recovery fails closed; targeted test PASS.
- Iter2226: second handle replaces only lease owner during callback. Original renewing recovery rejects success; targeted test PASS.
- Iter2227: second handle replaces only lease generation during callback. Original renewing recovery rejects success; targeted test PASS.
- Existing operator final-callback and cancellation regressions PASS; SQLite `go vet` PASS.
- These iterations add adversarial coverage, not product-code changes. They do not certify crash recovery, real blockchain/Wallet, or all 46 E2E contracts.


### Iterations 2228-2231 — irreversible pinned recovery authority (offline)

- **2228 (production):** `reconcileConfirmedSignedTransactionsWithToken2169` now uses `pinnedRecoveryToken2228`. The first observed owner/generation mismatch permanently invalidates the bounded recovery pass, preventing an ABA-style authority provider from restoring the previous token. The helper stops consulting the provider after authority loss. Expiration-only renewals for the same generation remain supported.
- **2229 (test):** generation-only takeover is latched while legitimate same-generation expiry renewal remains valid.
- **2230 (integration test):** actual signed `sending` journal and SQLite lease reject a provider owner handoff before RPC; the claim remains `sending`, no broadcast.
- **2231 (integration test):** normal unresolved signed recovery retains the same owner/generation and returns one unresolved observation without a broadcast.
- **Verification:** targeted offline Go 1.23.2 tests `TestRecovery(2222|2225|2226|2228|2229|2230|2231|941)|TestFencedBatch(321|2177)` PASS; `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS. Global and race suites not certified. Real blockchain/Wallet tests deferred.
- **Limit:** this is a hardening of the bounded authority callback, not certification of X.7 or all 46 E2E contracts.

## Iterations 2232–2234 — Monotonic heartbeat token authority (2026-11-24)

- **2232 (production + adversarial test):** `pinnedRecoveryToken2228` now remembers the latest observed expiry and irrevocably rejects a regression of `ExpiresAt`, even when owner/generation remain identical. A later ABA restoration cannot revive the same recovery pass. This protects against stale publication after a successful heartbeat renewal.
- **2233 (adversarial test):** a matching owner/generation token with zero expiry invalidates the batch permanently; the provider is not called again after this loss.
- **2234 (integrated SQLite test):** with a real sending claim and signed journal, the callback performs a durable `RenewReconciliationFence` and then returns the prior token. The batch fails closed without changing the claim or broadcasting. The test exercises real renewal rather than a fabricated future expiry.
- **Offline evidence:** `go test -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestRecovery22(28|29|30|31|32|33|34)'` PASS; `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS (Go 1.23.2, GOPROXY=off). A separate full `go test ./...` attempt exceeded execution time and **is not certified**. No real chain or Wallet tests performed.
- **Residual:** X.7 multiprocess closure, crash recovery, signed-journal integrity, SQLite concurrency, in-memory parity, 46 E2E contracts, API/config and documentation. Historical directional estimate remains 82% / 18%; not a measured certification.

## Iterations 2235–2239 — Regression stabilization (WIP)

- 2235: offline verifier setup checks installed Go >=1.23.2, preserves explicit GOMODCACHE or uses Go's configured cache, disables network/toolchain downloads and resolves repository root. Chain/faucet timeout raised to 900s to match acceptance. SQLite batch entrypoint shares setup.
- 2236: historical positive expired-owner fixtures 917/918 now use a canonical non-sentinel past timestamp. Iter2165/2166 corruption rejection remains unchanged.
- 2237: openTempStore registers cleanup to close historical test handles even when callers omit Close. This addresses a possible resource accumulation mechanism, not proof of the global timeout root cause.
- 2238: historical process tests use wider test-only TTLs and wait for persisted expiry after SIGKILL; heartbeat test requires a durable expiry extension beyond the observed initial expiry. Successor tests 1137/1142 use a 15s test lease. Production lease semantics unchanged.
- 2239: dedicated offline stabilization verifier includes normal, race and vet checks. Local targeted normal tests covering reported failures and 2165/2166 PASS (34.511s); separate sentinel and 2228–2234 regressions PASS (0.242s); SQLite vet PASS. Full suite, complete batches and race not certified at packaging. No live chain/Wallet tests. Historical estimate 82%/18%, no new formal E2E certification.

### Iter2240–2242 — post-2239 stabilization

- 2240: resolve cached Go toolchain with GOPROXY=off before forcing local selection; preserve module cache validation.
- 2241: opt-in CONTINUE_ON_FAILURE=1 runs subsequent SQLite batches, retains nonzero aggregate exit and removes stale PASS markers. Mock three-batch test (middle failure) verified continuation and exit 1.
- 2242: align 1146/1147/1149 with the six-second child lease introduced in 2238. Wait for persisted expiry after SIGKILL; 1147 crosses the initial expiry and requires durable renewal. No production authorization changes.
- User 2239 evidence: global suite completed in 361.357s for SQLite, with three failures above; other packages passed. Full race and full batch certification remain pending. No real blockchain tests.

---
# Prompt maestro histórico 2136 íntegro (no ejecutar instrucciones de base obsoletas)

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
