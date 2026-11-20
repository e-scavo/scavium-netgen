# SCAVIUM Faucet — Prompt maestro autocontenido — implementación 26 / corte aplicado 1285

**Instrucción al nuevo chat:** este documento incorpora el prompt maestro anterior íntegro y lo complementa, sin sustituir sus reglas de seguridad, iteración interna, entregas acumulativas y trazabilidad. Las referencias del prompt histórico a “1050 aplicado” y “próxima 1051” son HISTÓRICAS: prevalece el corte 1285 indicado a continuación.


## Corte aplicado por el usuario — 1285 (20/11/2026)

**Fuente de verdad nueva:** ZIP COMPLETO adjuntado por el usuario `scavium-netgen-phaseX.impl26.iter1051-1285.zip`, que declara implementación 26 con todos los incrementales 1051–1285 ya aplicados. Su CRC/ZIP comprobado: PASS. `go.mod` declara Go 1.23.2. **No volver a aplicar 1285** ni partir de 1050. Cualquier cambio futuro será diferencial respecto de este ZIP completo aplicado, con numeración **1286 en adelante**. El ZIP de dependencias no forma parte del diferencial.

**Regla de cierre documental solicitada:** el usuario pidió que el ZIP de entrega de este chat se etiquete como incremental 1285; al ser el 1285 ya aplicado, el corte entregado es exclusivamente documental, sin cambios productivos ni reenumeración ficticia. El próximo chat iniciará cambios de implementación en 1286.

### Resultados reales del usuario

El usuario ejecutó `scripts/verify-impl26-all-after1050.sh`, creado manualmente para ejecutar scripts `.sh`, `.py`, `.js` que incluyan `iterNNNN` con NNNN >1050. Resultado reportado en el log aportado: **107 ejecuciones; 65 PASS; 42 FAIL; 0 SKIP**. No afirmar PASS general. El script invoca Python directamente sin argumentos y ejecuta certificadores que requieren archivos temporales de otra sesión; no es un verificador end-to-end autosuficiente.

Causas observadas en el log:
- Muchos FAIL: `go: could not create module cache: mkdir /mnt/data: permission denied` o `mkdir /mnt/data` (portabilidad del entorno).
- Otros FAIL: `usage` de scripts Python con argumentos requeridos (`attest-impl26-iter1231.py`, `test-attest-impl26-iter1234.py`, `attest-impl26-iter1244-sqlite-contracts.py`, etc.).
- Otros FAIL: faltan `tests.txt`, `shard-XX.regex`, inventarios JSON y rutas temporales `/mnt/data/scavium-...` (evidencia histórica no incluida en el repositorio).
- **Dos FAIL no resueltos y no atribuibles sin prueba al entorno:** `verify-impl26-iter1204.sh` / `TestCampaign1202AuthorizedClaimSIGKILLDuringSQLiteWriteThenRecover` y `verify-impl26-iter1209.sh` / `TestCampaign1205StaleKilledWriterCannotResolveAuthorizedClaim`: `writer never reached uncommitted checkpoint`. Repetir focalizados, sin silenciar fallos, y estudiar temporización/checkpoint del proceso.
- Los scripts JavaScript `test-impl26-iter1277-admin-decimals.js` y `test-impl26-iter1282-admin-invalid-decimals.js` PASS.

El usuario indicó que luego ejecutó un `go test` general y un `-race`, pero **no aparecen sus salidas finales verificables en el archivo de log aportado**; su estado en este corte es **pendiente de corroborar**. La certificación histórica SQLite 893/893 con `-race` corresponde a una revisión anterior (1269), NO se debe extrapolar automáticamente al ZIP aplicado 1285.

### Estado técnico heredado

- 1051–1088: recuperación, journal, fencing, SIGKILL/reinicio, SQLite, cronología.
- 1089–1129: confirmación, ERC-20, autoridad X.7, administración, campañas.
- 1130–1225: recuperación multiproceso, journal durable, lease y fencing, SQLite rollback, commit antes/después, cronología de pruebas de confirmación; defectos productivos 1170, 1220 y 1224 corregidos.
- 1227–1251: matriz X.1–X.7 de 46 contratos; 34/46 con evidencia focalizada, 12 sin mapeo, 0/46 certificados integralmente.
- 1252–1269: suite SQLite 893/893 con `-race` certificada para revisión 1269 (16 shards, inventario individual); no equivalente a cobertura total.
- 1270–1285: defectos productivos corregidos en decimales ERC-20 (0 válido, rango 0..255), `TOKENS_JSON` explícitamente vacío, panel administrativo, validación previa de NaN/Infinity/fracciones; regresiones de Go y JS. Último ZIP incremental histórico 1285 fue aplicado por el usuario.

**Estimaciones históricas, no medición:** persistencia/journal 97%; recuperación/concurrencia 96%; reorg/finality 95%; PhaseX.5 97%; global PhaseX **82% implementado / 18% pendiente**. No incrementar sin evidencia.

### Pendientes priorizados y próxima tarea

1. **Primera tarea 1286:** inspeccionar ZIP completo aplicado y auditoría; revisar portabilidad de scripts históricos con `/mnt/data`, diseñar runner que clasifique `standalone`, `requiere argumentos`, `requiere artefactos previos`, `no portable` y ejecutar verificaciones representativas; priorizar especialmente reproducir los dos fallos 1204/1209 en entorno Go 1.23.2 y sin dependencias de rutas de otra máquina.
2. Auditar rutas productivas de autorización X.7 y activación de campañas (todos los endpoints y bypass), configuración dinámica de tokens, validación de importes/decimales; escribir pruebas adversariales que fallen antes de la corrección y pasen después. **No gastar todo el bloque en verificadores**.
3. Cerrar aceptación X.1–X.7: 12 requisitos sin evidencia focalizada y 46 sin certificación integral; no asociar tests débilmente relacionados a requisitos.
4. Atomicidad: interrupción durante `COMMIT` productivo (distinta de kill antes/después), preservar invariantes del journal y fencing.
5. Reejecutar suite general y `-race` sobre 1285 o posterior, y SQLite por shards cuando sea necesario. Validación navegador/Wallet/EVM real permanece diferida hasta autorización explícita.
6. Varias iteraciones internas **reales, acumulativas, con código productivo cuando se justifique**, pruebas y auditoría; entregar un único ZIP incremental diferencial contra ZIP completo 1285, recomendar aplicación solo al cierre de un bloque suficientemente amplio. Mantener audit `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md` actualizado.

## Entorno Go 1.23.2 y dependencias offline del proyecto

**Obligatorio, adicional a todas las reglas históricas.** Buscar primero entre las Fuentes compartidas del proyecto SCAVIUM Faucet el archivo `scavium-go123-dependencies-impl26-v2.zip` (166 módulos Go y metadatos, incluidos `.mod` históricos). Comprobar que el ZIP completo se puede leer y extraer: figurar en Fuentes no prueba acceso a bytes. En el corte 1285 de este chat los bytes sí estuvieron accesibles y el ZIP contiene `cache/download/...` (formato de caché Go). Verificar estructura e integridad antes de restaurar.

Restaurar la caché de módulos en una ruta **escribible y local del entorno activo** (por ejemplo `$HOME/.cache/scavium-go-mod`), sin asumir que `/mnt/data` existe en la máquina del usuario. Para un ZIP con raíz `cache/download`, extraerlo dentro de `$GOMODCACHE` de modo que quede `$GOMODCACHE/cache/download/...`; usar `GOPROXY=off`, `GOSUMDB=off`, `GOTOOLCHAIN=local` en verificaciones offline. Para Go 1.23.2 verificar `go version` y que `go.mod` declara `go 1.23.2`. No actualizar `go.mod`, `go.sum` ni dependencias innecesariamente. Si el ZIP no es accesible, pedir que se adjunte antes de pruebas con módulos faltantes. No volver a generar ni solicitar 166 módulos si funciona. Mantener el ZIP de dependencias separado de ZIPs incrementales. Distinguir PASS, FAIL, SKIP y no ejecutado, con comandos y evidencia.

**Advertencia:** `GOPROXY=off` requiere que los módulos ya estén disponibles en la caché restaurada. No tratar un ZIP de caché como un servidor HTTP de proxy; no inventar un servidor local. El siguiente chat puede usar la caché Go offline sin tráfico de red.

---

# ANEXO A — Prompt maestro del corte 1050 preservado íntegramente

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

