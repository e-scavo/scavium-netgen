# SCAVIUM Faucet — Prompt original recuperable e historia hasta iter786

**Proveniencia:** el prompt inicial literal no se encuentra disponible en el ZIP ni en el historial accesible. El contenido histórico siguiente se conserva de `impl26-iter421-original-prompt-and-history.md`; allí se reproduce el primer prompt **recuperable** de `.agent/current-prompt.md`, sin presentarlo como el primer mensaje literal. Para instrucciones vigentes, prevalece `impl26-iter786-master-prompt.md`.

## Continuidad 422–786

Desde el corte 421 se trabajó sin cambiar implementación 26, acumulando incrementales hasta 785. El registro técnico exhaustivo de iteraciones está en `phasex-impl26-static-implementation-audit.md` (incluidas 778–785). La prioridad pasó a seguridad de pagos EVM: journaling firmado durable, validación de cadena/hash/nonce/firma, inspección canónica, reorg/finality, fencing/heartbeat SQLite, restart, no doble pago y errores fail-closed. Entre 778–784 se corrigieron regresiones tras aplicar grandes acumulativos; en 785 se estabilizó el test de renovación con race. El usuario presentó **PASS completo normal y race en 785** el 2026-11-16. 786 se reserva para documentación y traspaso de chat. **Siguiente iteración 787**.

---

## Material histórico recuperado, conservado del corte 421

# SCAVIUM Faucet — Archivo histórico de prompts preservados al corte 421

**Nota de procedencia:** el primer mensaje literal original de la conversación no está recuperable en las fuentes del repositorio. El documento de iter113 identifica el prompt original *recuperable* de `.agent/current-prompt.md`, no el original literal. Los siguientes documentos se reproducen íntegramente, sin presentar inferencias como originales. Las reglas más recientes del maestro 421 prevalecen.

---

# SCAVIUM Faucet — PROMPT HISTÓRICO RECUPERADO Y MAESTRO ANTERIOR, preservados literalmente

**Advertencia de procedencia:** el primer prompt literal de este chat no está disponible. El primer bloque reproduce el archivo histórico `impl26-iter35-original-prompt-recovered.md`, que fue recuperado de `.agent/current-prompt.md`. El segundo bloque reproduce íntegramente el maestro consolidado iter35 del ZIP. Son fuentes históricas, no instrucciones vigentes cuando contradicen las reglas posteriores (especialmente **no comandos Git**, implementación 26 y próxima iteración 114).

---

## A. Prompt original recuperable (copia textual exacta del repositorio)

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


---

## B. Prompt maestro consolidado histórico iter35 (copia textual exacta)

# SCAVIUM Faucet — PROMPT MAESTRO CONSOLIDADO (impl26, iter35)

> Documento autocontenido para abrir un nuevo chat, preparado el 2026-11-14. **NO es una transcripción literal del prompt original del chat**: el prompt inicial completo de esta conversación no está disponible en el ZIP ni en el contexto accesible. El archivo `impl26-iter35-original-prompt-recovered.md` reproduce literalmente el `cmd/scavium-faucet/.agent/current-prompt.md` hallado en el ZIP, que es un prompt histórico del repositorio orientado a Phase20.5.0. Este documento consolida las decisiones y el estado conocido de la conversación actual y del repositorio.

## Instrucción inicial obligatoria para el siguiente chat

Trabajamos EXCLUSIVAMENTE en **SCAVIUM Faucet**, repositorio `scavium-netgen`, **implementación 26**. No cambiar el número de implementación: todos los siguientes trabajos serán incrementales de `impl26` (la siguiente iteración de código es **36**, pues 35 ya fue aplicada). El ZIP completo más reciente aportado por el usuario, `scavium-netgen-phaseX.impl26.iter35.zip`, es la única fuente de verdad del código y contiene todas las iteraciones hasta 35 inclusive. Si el usuario adjunta otro ZIP actualizado, ese nuevo ZIP sustituye al anterior como fuente de verdad. No mezclar este proyecto con SCAVIUM Wallet, GERYON ni otras conversaciones. La integración Wallet es parte del alcance del Faucet, no autorización para cambiar otro repositorio.

**Antes de implementar:** abrir el ZIP real, leer instrucciones y documentación, identificar capacidades y caminos existentes; no asumir nada desde memoria. Hacer auditoría amplia, varias pasadas internas, corregir conjuntamente los hallazgos relacionados, actualizar pruebas y documentación y entregar un **ZIP parcial** con solamente archivos nuevos/modificados, preservando rutas. No entregar el repositorio completo. No prometer cierre sin evidencia. No modificar producción ni ejecutar despliegues. Mantener cambios mínimos, compatibles y seguros. Preservar `POST /api/v1/claim`, idempotencia, envelopes y cabeceras documentadas.

**Antes de cualquier modificación:** informar archivos leídos, archivos que se tocarán y plan mínimo. **Al terminar:** enumerar archivos modificados, resultados reales de pruebas, limitaciones, instrucciones precisas de aplicación y comandos Git completos. No reescribir ni suprimir controles de seguridad para conseguir tests verdes. Si una prueba queda obsoleta, justificar el contrato nuevo y comprobarlo con regresión.

## Estado exacto del corte

- Base: `scavium-netgen-phaseX.impl26.iter35.zip` (ZIP completo con iteraciones 1–35 incorporadas).
- **Última iteración aplicada: 35**. No crear otro artefacto de código denominado «iter35»; la entrega documental de este corte no altera la implementación. Próximo incremento de código: **iter36**.
- El usuario ejecutó en su entorno Go compatible: `go test -count=1 ./...` y aportó salida con **todos los paquetes PASS / sin pruebas**, sin `FAIL`. Se acredita **suite existente verde en el entorno del usuario**, no cobertura exhaustiva ni aceptación productiva.
- En el entorno de empaquetado previo se disponía de Go 1.23.2 y `go.mod` requiere Go 1.24.0. No atribuir pruebas locales no ejecutadas.
- No se ha autorizado despliegue productivo, ni se ha demostrado aceptación end-to-end de todos los requisitos PhaseX.1–X.7.
- La iteración 35 corregía exclusivamente tests de capacidades: se separó la elegibilidad atómica de campaña del presupuesto atómico de campaña. El ZIP completo recibido incluye esa corrección.

## Reglas persistentes de proyecto

Leer obligatoriamente `cmd/scavium-faucet/.agent/rules.md`, `commands.md`, los `stepX.*.md` pertinentes, `docs/scavium-faucet/phasex-extensions-roadmap.md`, `phasex-impl26-static-implementation-audit.md`, `phasex7-onchain-authority.md`, `api.md`, `openapi.yaml`, `configuration.md`, `security.md`, `index.md` y documentación histórica pertinente. Consultar también `docs/scavium_faucet_public_features.md`, `docs/scavium_faucet_public_phase-roadmap-post14.md`, `docs/scavium-faucet/implementation-roadmap-after-phase19.md`. El documento histórico `current-prompt.md` referencia `step20.5.0.md` y NO debe desplazar el corte actual PhaseX/impl26.

Preservar seguridad: admin protegido; nginx termina TLS y proxy a Go localhost; no registrar secretos, tokens, claves, idempotency keys ni payloads sensibles; compatibilidad de token por defecto; no incorporar dependencias pesadas; Go `gofmt`; migraciones/deployment solo con necesidad probada; pruebas con `-count=1` y SQLite `-timeout 300s` si corresponde.

## Resumen de lo implementado/auditado durante las iteraciones previas

1. **Iteraciones 1–20:** paridad parcial de endpoints/documentación; transacciones SQLite para creación/actualización/deshabilitación de campañas owner, tokens admin, allowlist, blocklist, invitaciones, runtime policy y auditoría; validaciones de autorización y registro; mejoras de paginación y precedencia estática.
2. **21–22:** presupuesto diario de token dinámico y precedencia de políticas; rechazo fail-closed de almacenes sin escritura atómica para presupuesto diario/campaña; eliminación de fallback lectura/escritura no atómico.
3. **23–25:** consumo de invitación, elegibilidad de campaña y presupuesto de campaña validados dentro de la misma transacción SQLite de claim; registro Wallet con auditoría atómica, sin fallback no transaccional.
4. **26:** catálogo SQLite de tokens habilitados en un SELECT ordenado y consistente; paginación alternativa sin garantía snapshot aún abierta.
5. **27–29:** idempotencia vinculada a dirección, token, campaña, invitación, importe y metadatos del contrato; conflicto ante reutilización incompatible; rechazo de importes negativos en writers relevantes.
6. **30–31:** relectura de políticas runtime y presupuestos de tokens dinámicos en transacción; token dinámico deshabilitado falla cerrado; precedencia de token estático y overrides.
7. **32:** idempotencia del claim sin presupuesto protegida por `BEGIN IMMEDIATE`; token omitido resuelto contra token predeterminado.
8. **33:** corrección de errores Go por `err` redeclarado y variable `store` sin uso.
9. **34:** corrección de pruebas de presupuesto e invitación, y verificación previa de capacidad atómica de registro Wallet antes de consumir desafío.
10. **35:** pruebas independientes de fail-closed de elegibilidad y presupuesto de campaña. **Suite completa verde según salida aportada por el usuario.**

Estas descripciones son un mapa de trabajo, no sustituyen la lectura del código y tests actuales. El registro detallado se encuentra en `phasex-impl26-static-implementation-audit.md`.

## Pendientes que NO deben darse por cerrados solo porque la suite esté verde

- **X.3 — catálogo y stores alternativos:** determinar si se exige equivalencia snapshot cross-page o fail-closed; inventariar todos los stores soportados, rutas de lectura/escritura y precedencia estática/dinámica; validar contratos y regresiones.
- **X.4 — Wallet registration:** revisión de autorización, pruebas de challenge de un solo uso, rechazo seguro, auditoría atómica, aprobaciones manuales/on-chain, condiciones de carreras y coherencia entre implementaciones in-memory/SQLite.
- **X.5 — presupuestos y concurrencia:** auditar cada ruta heredada y nueva de claim, presupuesto global/token/campaña, cambios concurrentes, reintentos idempotentes y los efectos de cambios de política sobre claims ya creados; añadir pruebas dirigidas si faltan.
- **X.6 — HTTP/OpenAPI:** matriz real ruta+método+auth+request+response+errores frente a `api.md`, `openapi.yaml`, handlers y tests; reparar divergencias verificadas sin inventar endpoints.
- **X.7 — operaciones privilegiadas y autoridad on-chain:** revalidación de autoridad al activar tokens/campañas; roles AccessControl, proxy/EIP-1271 y vigencia de evidencia. El roadmap documenta barreras fail-closed para ERC20 autoaprobados; **NO confundir contención con verificación completa**.
- **X.1–X.2 — matriz de requisitos y aceptación:** cotejar alcance aprobado, frontend admin, documentación y pruebas, señalando implementado/verificado/diferido/pendiente.
- **Validación final:** `go test -count=1 ./...`, `go build ./cmd/scavium-faucet`, pruebas de concurrencia/`-race` cuando sean viables, smoke e integración controlados, seguridad y revisión de despliegue antes de considerar cierre productivo. No desplegar sin autorización.

## Secuencia recomendada al reanudar

1. Leer el ZIP actualizado del usuario y los documentos de corte; validar integridad y `go.mod`; verificar si ya hay cambios posteriores.
2. Elaborar matriz verificable X.1–X.7 con referencias concretas a código/test/docs y priorizar fallos reales.
3. Resolver en una misma iteración interna los hallazgos conexos (no micro-entregas de un solo cambio), con pruebas y docs.
4. Repetir revisión interna hasta que la entrega represente un bloque cerrado; reportar explícitamente las limitaciones.
5. Empaquetar incremental **36** (si hay cambios de código), solo archivos modificados/nuevos. No repetir los 35 incrementales ya aplicados.
6. Pedir al usuario `go test -count=1 ./...` si no puede ejecutarse en el entorno del asistente; usar sus resultados para el siguiente ciclo.
7. Solo recomendar aplicación de un incremental cuando esté íntegro, coherente y con validación declarada; distinguir aplicación en desarrollo de despliegue a producción.

## Comandos de referencia

```bash
go version
go test -count=1 ./...
go test -race -count=1 ./cmd/scavium-faucet/internal/faucet/... ./cmd/scavium-faucet/internal/store/sqlite/... -timeout 300s
go build ./cmd/scavium-faucet
git status --short
```

## Formato de entrega

- Resumen de hallazgos y correcciones con evidencia.
- ZIP parcial `scavium-phasex-impl26-incremental-iter36.zip` o sucesivo (solo si se hicieron cambios).
- Tabla de validaciones realizadas vs. no realizadas.
- Estado de pendientes, con criterios de cierre verificables.
- Instrucciones de aplicación sobre ZIP completo actualizado y comandos Git completos, sin cambiar la implementación 26.

## Precaución histórica

No afirmar que este documento reproduce literalmente un «prompt maestro original» no disponible. El único prompt preexistente verificable en el ZIP es `.agent/current-prompt.md`, reproducido separadamente sin alteraciones. Este consolidado sí puede utilizarse como prompt maestro del siguiente chat y debe evolucionar incrementalmente en `docs/scavium-faucet/`.


---

# Maestro de iter113 (copia histórica íntegra)

# SCAVIUM Faucet — PROMPT MAESTRO AUTOCONTENIDO — Implementación 26, corte iter113

**Fecha del corte:** 2026-11-14. **Próxima iteración de código: 114.** Este archivo es el punto de entrada obligatorio para el próximo chat. El ZIP completo del usuario `scavium-netgen-phaseX.impl26.iter112.zip` contiene el código fuente de verdad hasta 112; el incremental 113 de este corte solo añade documentación. En el siguiente chat el usuario debe aportar el ZIP completo actualizado, que prevalecerá sobre cualquier resumen.

## Mensaje para iniciar el siguiente chat

Continuamos EXCLUSIVAMENTE SCAVIUM Faucet, repositorio `scavium-netgen`, PhaseX, **implementación 26 inmutable**. No cambiar la implementación hasta terminar todos los pendientes. Último ZIP completo recibido: `scavium-netgen-phaseX.impl26.iter112.zip`; incremental documental 113 ya aplicado o por aplicar. Próxima iteración de código: **114**. Leer obligatoriamente `docs/scavium-faucet/impl26-iter113-master-prompt.md`, `impl26-iter113-handoff.md`, `impl26-iter113-original-prompt-and-history.md`, `phasex-impl26-static-implementation-audit.md`, `phasex-extensions-roadmap.md`, `phasex7-onchain-authority.md`, las reglas `.agent/rules.md` y `.agent/commands.md`, y código/tests reales antes de decidir cambios. El ZIP más reciente que adjunte el usuario es la única fuente de verdad. No mezclar SCAVIUM Wallet ni GERYON.

**Contrato de trabajo:** iterar internamente varias veces y resolver bloques coherentes; entregar ZIP incremental parcial con solo archivos intervenidos/nuevos y rutas exactas, nunca el repositorio entero. Mantener compatibilidad de APIs, transacciones y seguridad fail-closed; actualizar tests y docs, no cambiar producción ni afirmar aceptación sin evidencia. Antes de editar, identificar archivos leídos, cambios previstos y plan. Informar tests ejecutados realmente y limitaciones. **NO PROPORCIONAR COMANDOS GIT** hasta que el usuario declare terminada la implementación 26; esta instrucción posterior prevalece sobre el texto histórico de `.agent/rules.md` y los prompts anteriores. Sí se permiten comandos Go de test/build. No renumerar 113 como 11: el usuario corrigió expresamente ese error.

## Evidencia de validación en el corte

El usuario ejecutó con Go 1.24.13 (según traza previa) sobre el ZIP completo de iter112:

- `go test -count=1 ./... -timeout 300s` — **PASS en todos los paquetes con tests**, sin FAIL.
- `go test -race -count=1 ./... -timeout 300s` — **PASS en todos los paquetes con tests**, sin FAIL.
- No se adjuntó salida de `go build ./cmd/scavium-faucet` en este turno; no afirmar que se ejecutó.
- Esto certifica la suite actual y el detector de carreras en el entorno del usuario; **no** certifica por sí mismo integración EVM real, recuperación de procesos ni producción.

## Historial incremental y puntos de seguridad

- Iter1–35: admin, tokens dinámicos, Wallet proof, campañas/invitaciones, idempotencia, presupuestos y escrituras SQLite atómicas. El maestro histórico completo se reproduce sin alterar en el documento `impl26-iter113-original-prompt-and-history.md`.
- Iter36–52: endurecimiento de paginación, claims, idempotencia, preflight, token Wallet y transacciones; iter52 fue base de los ZIP acumulativos posteriores.
- Iter53–68: validaciones de claim, idempotencia y cola SQLite, transiciones y recuperación fail-stop.
- Iter69–76: broadcast incierto, validaciones EVM (chain, nonce, gas, monto, destinatario, firma y remitente).
- Iter77–94: journal persistente de transacción firmada antes de broadcast, inspección RPC read-only, conciliación canónica, confirmación atómica, índice único de intento pendiente, validación criptográfica de escritura y lectura del journal.
- Iter95–104: reserva exclusiva SQLite entre conexiones, bloqueo ante `sending`, serialización del camino legado, inventario de reservas abandonadas, barreras ante historial firmado resuelto y reintentos inseguros.
- Iter105–110: confirmaciones también para recibos revertidos, verificación de bloque canónico, doble consulta de recibo/cabecera, watcher no reencola reservas abandonadas.
- Iter111: correcciones de fixtures y compilación de tests; el usuario aclaró que el número correcto era **111**, no 11.
- Iter112: corrección del parser SQL de migraciones que omitía DDL precedido de comentarios; migración `013_repair_single_unresolved_signed_attempt.sql` repara el índice único para bases ya migradas; correcciones de fixtures de token/presupuesto/idempotencia/cola. Suite normal y race PASS según usuario.
- Iter113: **corte documental únicamente**, sin cambios de runtime; entrega de archivos Markdown y ZIP parcial.

## Riesgos y pendientes reales, no declarar cerrados

**P0 / X.5 pagos:** recuperación controlada y auditada de reservas `sending` abandonadas sin doble pago; coordinación de workers entre procesos y otras bases, leases/fencing y nonces; política de reorg posterior a confirmación; auditoría de firma/broadcast y validación con RPC/testchain; validar migración 013 en base actual y base histórica con duplicados (debe fallar cerrada). Una reserva sin journal NO demuestra ausencia de broadcast. No habilitar retransmisión automática por timeout. No confundir doble chequeo canónico con finalidad absoluta.

**X.7 on-chain:** autorización privilegiada, roles/AccessControl, proxies/EIP-1271, evidencia y revalidación tras transferencias; no activar autoaprobación sin evidencia actual, políticas y pruebas. **X.4 Wallet:** pruebas transversales de challenge de un uso, campaña/invitación y auditoría atómica. **X.6 HTTP:** matriz handlers/OpenAPI/docs/errores/auth. **X.3 catálogo:** stores alternativos, consistencia snapshot, precedencia. **X.1–X.2 admin:** matriz final de aceptación, frontend/observabilidad. **Cierre general:** build, pruebas de reinicio/multiproceso, integración EVM, smoke controlado, auditoría de seguridad y aprobación de despliegue.

## Próxima tarea concreta (iter114)

Priorizar un bloque verificable de **X.5 recuperación segura**: (1) inventariar `sending`, journal firmado, watcher, worker, `Ack`, `Fail`, `ReleaseUnsentClaim`, `DequeueBatch`, `DequeueOneForPayout`, reconciliación y startup gate; (2) diseñar un procedimiento **solo lectura** para clasificar casos y documentar resolución manual con evidencia RPC; (3) si se añade transición de recuperación, exigir prueba positiva de no-broadcast y protección transaccional/fencing, nunca reencolar por mera ausencia de journal; (4) pruebas SQLite y entre conexiones; (5) docs/runbook y ZIP parcial 114. Si falta evidencia para automatizar una resolución, implementar solo diagnóstico y declarar explícitamente el bloqueo.

## Archivos de referencia y aplicación

- Fuente completa: ZIP actualizado que aporte el usuario (último: `scavium-netgen-phaseX.impl26.iter112.zip`).
- Documentación de corte 113: los tres archivos `docs/scavium-faucet/impl26-iter113-*.md`.
- Auditoría detallada: `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md` (incluye cronología hasta iter112).
- Aplicar ZIP 113 en desarrollo sobre iter112, conservando rutas. No desplegar en producción por este corte documental.
- En siguiente chat, si se aporta ZIP completo con 113 aplicado, **no repetir** archivos ni iteraciones; empezar en 114.

## Regla sobre el prompt original

El texto literal del primer mensaje de este chat no está disponible. No inventarlo. `impl26-iter35-original-prompt-recovered.md` contiene la copia recuperada de `.agent/current-prompt.md` y está preservada íntegramente en el documento de historia adjunto. El maestro iter35 también se preserva íntegro. La instrucción de comandos Git del original es **histórica y está expresamente anulada** durante impl26.


---

# Handoff de iter113 (copia histórica íntegra)

# SCAVIUM Faucet — CORTE DE CHAT Y CONTINUIDAD — impl26 / iter113

## Corte y procedencia

- Fecha: 2026-11-14.
- Proyecto único: SCAVIUM Faucet, repositorio `scavium-netgen`.
- Implementación: **26**, invariable hasta completar pendientes.
- Último ZIP completo del usuario: `scavium-netgen-phaseX.impl26.iter112.zip`, ya incorpora 112.
- Entrega actual: **incremental 113 documental**, solo archivos `.md`, sin cambios de runtime.
- Próximo código: **incremental 114**.
- El número `11` usado en una entrega anterior fue un error reconocido: era `111`. No volver a reiniciar numeración.

## Evidencia de pruebas recibida

En el último mensaje el usuario mostró ejecución completa, secuencial y satisfactoria de:

```bash
go test -count=1 ./... -timeout 300s && go test -race -count=1 ./... -timeout 300s
```

Ambas suites terminaron sin `FAIL`; entre los paquetes validados: `internal/admin`, `app`, `chain`, `faucet`, `httpapi`, `store/sqlite`, `worker` y demás. Esto valida el estado iter112 **en el entorno del usuario**. No implica cobertura total, tests EVM reales, ni autorización de producción. No hay salida de build independiente en este turno.

## Correcciones de iter111 e iter112

- 111: fixtures admin de transición `queued`/`sending`; inicialización de servicio faucet; corrección de referencia `rpc` en test de reconciliación.
- 112: seis fallos SQLite resueltos: presupuesto de campaña y token inválido; idempotencia de monto; índice único de intento firmado sin resolver; transición admin de cola; expectativa de reservas atascadas. Causa de producción: parser de migraciones omitía DDL precedido de comentarios. Añadida migración reparadora `013_repair_single_unresolved_signed_attempt.sql`, que falla cerrada si hay múltiples pendientes.
- El usuario confirmó PASS normal + race tras aplicar 112.

## Riesgos abiertos (orden de prioridad)

1. **X.5 P0:** clasificación y resolución de `sending` abandonados sin doble pago; coordinación multiproceso/fencing/nonce; reorg posterior a confirmación y reconciliación real RPC.
2. **X.7:** autoridad on-chain continua, AccessControl, proxies y casos de firma contract-wallet, validación operativa.
3. **X.4:** flujo Wallet challenge/registro/campañas/invitaciones y auditoría atómica de punta a punta.
4. **X.6:** concordancia de OpenAPI, handlers, auth y tests.
5. **X.3:** catálogo SQLite, stores alternativos y snapshot.
6. **X.1–X.2:** aceptación admin/operación y matriz de requisitos.
7. **General:** build, integración, seguridad, smoke controlado y despliegue solo autorizado.

## Primera tarea del próximo chat

Leer el ZIP completo actualizado, documentos de corte y código real. Auditar el circuito X.5 de reservas abandonadas; proponer y ejecutar un bloque cerrado de diagnóstico, documentación operativa y tests de no retransmisión. **No implementar reencolado automático por ausencia de journal.** Entregar incremental **114** parcial. Mantener impl26 y evitar comandos Git hasta finalizarla.

## Archivos a leer obligatoriamente

- `docs/scavium-faucet/impl26-iter113-master-prompt.md`
- `docs/scavium-faucet/impl26-iter113-original-prompt-and-history.md`
- `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md`
- `docs/scavium-faucet/phasex-extensions-roadmap.md`
- `docs/scavium-faucet/phasex7-onchain-authority.md`
- `cmd/scavium-faucet/.agent/rules.md` y `.agent/commands.md` (la regla posterior **sin Git** prevalece).
- `cmd/scavium-faucet/internal/store/sqlite/`, `internal/worker/`, `internal/chain/`, `internal/app/`.

## Aplicación

Aplicar el ZIP incremental 113 sobre el repositorio iter112 en **desarrollo**, preservando rutas. No modifica código ni esquemas. Guardar el ZIP completo resultante para el nuevo chat. El siguiente incremental de código será 114.
