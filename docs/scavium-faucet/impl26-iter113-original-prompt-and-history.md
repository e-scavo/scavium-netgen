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
