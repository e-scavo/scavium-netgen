# SCAVIUM Faucet — PROMPT MAESTRO AUTOCONTENIDO — corte 1619 (2026-11-21)

**Uso:** pegar este archivo completo en el chat nuevo. Adjuntar el ZIP completo del usuario indicado abajo. Este documento incorpora literalmente el prompt original recuperado y el maestro histórico 1004, además del corte 1619. Las reglas posteriores prevalecen donde el estado histórico se haya actualizado.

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

## Referencias obligatorias dentro del repositorio

- `cmd/scavium-faucet/.agent/rules.md` y `.agent/commands.md`, roadmap y documentos de autoridad.
- `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md` (auditoría histórica extensa; no eliminarla).
- `docs/scavium-faucet/phasex-impl26-iter1227-1229-crossphase-acceptance-matrix.md` (46 contratos).
- `docs/scavium-faucet/phasex-extensions-roadmap.md`, `phasex7-onchain-authority.md`.
- Handoffs previos `phasex-impl26-iter1550-handoff.md`, `phasex-impl26-iter1527-handoff.md`, `scavium-faucet-impl26-iter1004-handoff.md` y documentos de hitos 1557–1619. La historia completa de implementación está en el ZIP del usuario.
- Scripts de aceptación `scripts/verify-impl26-iter1576-resumable-full-acceptance.sh`, `scripts/verify-impl26-iter1461-contract-evidence.py` y scripts de regresión 1602–1619.

## Prompt original recuperado — transcripción literal del archivo histórico

> **Advertencia de procedencia:** el archivo del repositorio `impl26-iter35-original-prompt-recovered.md` es el texto original *recuperado* en la historia, no necesariamente el prompt maestro inicial íntegro de todas las conversaciones. No afirmar recuperación literal de texto inexistente.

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


## Prompt maestro histórico de corte 1004 — conservado literalmente

# SCAVIUM Faucet — PROMPT MAESTRO AUTOCONTENIDO — implementación 26 / corte 1004

**Fecha:** 2026-11-18. **Proyecto exclusivo:** SCAVIUM Faucet / PhaseX. **Repositorio:** `scavium-netgen`. **Implementación inmutable:** 26. **Última base completa confirmada:** `scavium-netgen-phaseX.impl26.iter1003.zip`, SHA256 `88cff76667e9cb8ab1f3def94a5ff55a8a6762b40eb9bcca570668adbef2c15f`. **Corte documental entregado:** incremental 1004, SOLO diferencias contra 1003. **Próxima iteración:** 1005, una vez aplicado 1004. No confundir 1004 documental con una nueva corrección de runtime.

## PROMPT PARA PEGAR ÍNTEGRAMENTE EN EL NUEVO CHAT

Continuamos EXCLUSIVAMENTE SCAVIUM Faucet, PhaseX, repositorio `scavium-netgen`, **implementación 26, sin renumerar**. El usuario adjuntará un ZIP completo actualizado que incorpora el incremental 1004; ese ZIP es la única fuente de verdad de código. No usar como base un incremental antiguo, ni mezclar Wallet, GERYON u otros proyectos. Si el ZIP completo aún no fue adjuntado, pedirlo antes de editar. El siguiente incremental es **1005**, parcial y diferencial SOLO frente al ZIP completo más reciente del usuario, preservando rutas relativas y excluyendo archivos sin cambios; no volver a incluir 946–1003 ya aplicados.

**Última evidencia comprobable del usuario, iter1003:** `bash scripts/verify-impl26-iter1003.sh` PASS en sus dos comandos (SQLite 11.601 s normal, 22.530 s race); `go test -count=1 -timeout 900s ./...` PASS todos los paquetes (SQLite 201.676 s); `go test -race -count=1 -timeout 900s ./...` PASS todos los paquetes (SQLite 440.072 s). Estos son PASS **reportados por el usuario**, no pruebas locales del asistente. No hay pruebas EVM reales ni aceptación integral. Los tests 888, 906, 908, 909 y 910 presentaron anteriormente fallos intermitentes por vencimiento/pérdida de lease de 1 s; 1001–1003 elevaron a 15 s el lease de rutas de recuperación canónica exitosas, sin alterar pruebas adversariales de expiración ni código productivo. Los dos comandos globales de iter1003 PASS en la última ejecución; NO equivale a prueba formal de ausencia de flakiness ni a garantía productiva.

**Método innegociable:** inspeccionar ZIP real y documentación, auditar pendientes X.1–X.7, hacer múltiples iteraciones INTERNAS productivas, acumulativas y reales de código, regresiones, pruebas y auditoría; preferir cerrar un bloque funcional amplio antes de entregar UN ZIP parcial. No numerar falsamente ni entregar microparches triviales si hay un conjunto coherente de problemas relacionados. Repetir tests focalizados, suites completas y race cuando sea viable. Si no hay defectos demostrados, informar honestamente sin inventar cambios. Actualizar `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md`, handoff y verificador de iteración. Comparar bytes contra el ZIP completo de entrada, no contra un parcial anterior. Validar CRC y lista de rutas. No usar Git/commit mientras el usuario no lo autorice.

**Invariantes de seguridad:** comportamiento fail-closed ante RPC ambiguo/timeout, receipt ausente, reorg, drift de ChainID/hash/sender/nonce/firma, journal corrupto y lease/fence perdido. No emitir pagos duplicados ni rebroadcast automático de transacciones inciertas. Preservar estados `sending`, journal firmado durable, idempotencia, restricciones UNIQUE, transacciones SQLite atómicas, fencing multiproceso y auditoría. No relajar tests adversariales para lograr PASS. No desplegar ni usar fondos reales. Mantener APIs y migraciones compatibles, evitar cambios innecesarios de dependencias.

**Primera tarea concreta (1005):** auditoría transversal de recuperación/finality bajo contención y de la lógica de renovación del reconciliation fence, no solo de los TTL de tests. Inspeccionar heartbeat, vencimiento y transferencias de lease, temporización de RPC, reintentos `SQLITE_BUSY`, snapshots, journal y finality. Identificar mediante pruebas repetidas y/o inyección controlada si la pérdida de fence es comportamiento seguro esperado o defecto productivo; reparar un bloque amplio si existe defecto demostrable. Añadir pruebas de reinicio físico, dos handles, contención, cancelación, lease transfer y ausencia de doble payout. Después completar la matriz de aceptación PhaseX.1–X.7, especialmente X.7 autoridad on-chain y transiciones SQLite/worker/finality. **Pruebas EVM reales diferidas hasta terminar implementación**, según decisión expresa del usuario; se permiten pruebas locales simuladas y de integración sin nodo real.

**Documentos obligatorios:** este prompt, `scavium-faucet-impl26-iter1004-handoff.md`, `scavium-faucet-impl26-iter1004-prompt-original-recuperado.md`, `phasex-impl26-static-implementation-audit.md`, `phasex-extensions-roadmap.md`, `phasex7-onchain-authority.md`, `.agent/rules.md`, `.agent/commands.md`, prompts históricos 421/786/904 y código/tests afectados. La fuente original literal no está recuperable: `impl26-iter421-original-prompt-and-history.md` preserva el material histórico recuperable. No afirmar lo contrario.

**Estimaciones históricas, NO certificadas:** persistencia/journal 97% (3% pendiente); recuperación/concurrencia 96% (4%); reorg/finality 95% (5%); PhaseX.5 97% (3%); PhaseX global 82% (18%). No elevar cifras por PASS de suites ni por cambios documentales. Estado de aplicación: 1003 ya aplicado y probado por usuario; aplicar 1004 como corte documental; siguiente ZIP 1005 solo tras trabajo real. Recomendar aceptación de producción únicamente cuando haya evidencia integral suficiente.

## Entorno Go 1.23.2 y dependencias offline del proyecto

**Requisito obligatorio y adicional, sin reemplazar reglas previas.** El repositorio recibido declara `go 1.23.2` en `go.mod`. El proyecto dispone en Fuentes compartidas de `scavium-go123-dependencies-impl26-v2.zip`, descrito por el usuario como archivo de **166 módulos** Go con metadatos de resolución y archivos `.mod` históricos. El archivo de dependencias es independiente del código y NUNCA debe incorporarse al ZIP incremental.

1. Buscar PRIMERO `scavium-go123-dependencies-impl26-v2.zip` entre las Fuentes compartidas del proyecto SCAVIUM Faucet; comprobar acceso efectivo a bytes completos y extracción (un listado o referencia no basta). El archivo estuvo accesible en este corte en `/mnt/data/scavium-go123-dependencies-impl26-v2.zip`, pero esa ruta NO se debe asumir persistente en otro chat.
2. Si está disponible, comprobar integridad del ZIP, extraer en un directorio de trabajo aislado y restaurar el caché/proxy local de módulos Go. La estructura verificada incluye `cache/download/...` y `go.mod`/`go.sum`. Puede configurarse `GOMODCACHE=<ruta>/cache` si el contenido corresponde al cache de Go; para un proxy local basado en `cache/download`, usar `GOPROXY=file://<ruta>/cache/download` durante la fase de resolución/preparación, sin acceso a Internet. Después ejecutar pruebas con `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`, apuntando a `GOMODCACHE` ya preparado. Si es necesario, usar `go mod download` con el proxy `file://` antes de cambiar a `off`, sin modificar `go.mod` ni `go.sum`.
3. Si no puede abrirse o extraerse, solicitar al usuario que lo adjunte a la conversación ANTES de intentar pruebas que necesiten dependencias ausentes. No reconstruir ni volver a pedir los 166 módulos si el archivo compartido funciona.
4. Mantener compatibilidad con **Go 1.23.2**. No actualizar toolchain, `go.mod`, `go.sum` ni dependencias innecesariamente. Separar la versión de Go del sistema remoto de la versión requerida por este repositorio.
5. Registrar en el handoff cada comando efectivamente ejecutado y su resultado **PASS / FAIL / NO EJECUTADO / INTERRUMPIDO**, distinguiendo pruebas del usuario de las locales. No afirmar PASS basándose solo en que hay caché o en un ZIP válido.

## Historial de continuidad condensado (sin reemplazar documentos históricos)

- 1–421: evolución de API, campañas, SQLite, worker, idempotencia, journal, recovery y correcciones de fixtures; ver material original recuperado y maestro 421. 420 optimizó plantilla SQLite de tests. 421 corte documental.
- 422–827: implementación iterativa de recuperación, leases, RPC incierto, invariantes y auditorías; ver maestro/handoff 786 y 827 del ZIP.
- 828–864: validaciones de admin/SQLite y transacciones; ver auditoría estática y handoffs.
- 865–903: DSN, journal histórico, RPC ambiguo, fence transfer, reorg, snapshots, reinicios físicos y fixtures corruptos; ver maestro/handoff 904.
- 904: corte documental. 905–945: mejoras y aceptación de recovery firmada y journal; base completa histórica 945.
- 946–971: inspección durable firmada, recovery SQLite, cancelación, límites y fencing.
- 972–984: autoridad X.7 y contextos/RPC typed-nil, más cancelación y lectura de inventario.
- 985–991: validación de fechas de campañas owner, guards SQL, precommit, normalización, rollback y regresiones.
- 992–1000: guards de cancelación antes de commits en operaciones administrativas, claims, reconciliación firmada, reserva exclusiva, observación RPC, inventario y auditoría; cobertura focalizada, sin afirmar que toda cancelación es atómica con commit.
- 1001–1003: **solo estabilidad de tests**: lease de recuperación canónica exitosa de 1 a 15 segundos en tests 908/910, 906/888 y 909, respectivamente; código productivo no modificado. El usuario reportó en 1003 suites completas normal y race PASS.
- 1004: exclusivamente documentación de continuidad, entorno offline y verificador; no modificar código productivo ni alterar contratos.

**Próximo paso operativo:** recibir ZIP completo 1004, verificar checksum/estructura y dependencias, ejecutar tests focalizados y suites cuando sea posible, investigar el heartbeat de fencing y avanzar funcionalmente en 1005+ con múltiples pasadas internas acumulativas. Al final entregar un único ZIP parcial y handoff actualizado, indicando cuándo aplicarlo.

