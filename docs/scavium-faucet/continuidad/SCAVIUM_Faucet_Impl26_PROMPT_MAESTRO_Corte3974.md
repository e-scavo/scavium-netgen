# SCAVIUM Faucet — Impl26 — Prompt maestro autocontenido — Corte 3888

Continuar repo `scavium-netgen`, implementación 26 PhaseX, **base integral aplicada 3616** y **ZIP incremental acumulativo 3888 NO aplicado**. No solicitar aplicación hasta cerrar hito general. Leer auditoría `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md` y continuidad histórica incluida en ZIP. Mantener ZIP acumulativo relativo a 3616, cambios de código + pruebas focales + documentación, iterar internamente antes de entrega. Diferir SQLite integral y race general para usuario; no declarar PASS.

Entorno Go 1.23.2 y dependencias offline del proyecto: `scavium-go123-dependencies-impl26-v2.zip`, 166 módulos, GOTOOLCHAIN=local, GOMODCACHE offline; no descargar dependencias.

Progreso global estimado 82%, restante 18%; X.5 individual no medido; 46 E2E externos no certificados. PX6.1 abierto por certificación RPC/EVM real, reorg/finality y aceptación multiproceso general. PX1.1/PX1.2 aceptación integrada; PX1.3 leases prolongados; X.5 medición y certificación.


## Actualización acumulativa — Corte 3891 (2026-11-28)

- Base aplicada por usuario: **impl26 iter3616**. Último incremental acumulativo no aplicado: **iter3891**, relativo a 3616; no solicitar aplicación aún.
- Iter3889: integración real SQLite post-handoff con reorg canónico: bloquea reconciliación, conserva journal y luego confirma una vez al recuperar cadena válida. PASS -count=2.
- Iter3890: integración post-handoff con ChainID incorrecto: rechaza confirmación, restaura red y reconcilia una vez. Regresiones focales PASS -count=3; go vet SQLite PASS.
- Iter3891: auditoría y continuidad. Sin cambios productivos en este lote; son nuevas pruebas de integración.
- Pendientes PX6.1: aceptación multiproceso general y RPC/EVM real (finality/reorg); PX1.1/PX1.2: criterios y aceptación funcional integrada; PX1.3: estabilidad prolongada de leases y aceptación; X.5: medición y certificación; 46 E2E externos sin certificar. SQLite integral y race general **diferidos para ejecución local del usuario**.
- Progreso global **82% estimado**, 18% pendiente. X.5 sin porcentaje medido. No atribuir cierre general ni certificación externa.
- Próxima tarea: estudiar casos de reconciliación con cambios de evidencia entre procesos, y criterios verificables PX1.1/PX1.2/PX1.3; priorizar correcciones productivas sustentadas en defectos reproducibles.


## Actualización acumulativa corte 3894 (2026-11-28)

Base aplicada por el usuario: iter3616. Último incremental acumulativo producido: iter3894; **no aplicar todavía**.

- Iter3892: prueba real de dos handles SQLite para handoff de barrera y competencia de lease; la suposición inicial de aislamiento por handle era incorrecta y se corrigió la prueba. El fence es una credencial durable por owner/generation/expiry, no por conexión.
- Iter3893: rechazo de token falsificado y token obsoleto después de cambio de operador, reconciliación única y replay sin broadcast. Pruebas focales PASS -count=3; go vet SQLite PASS.
- Iter3894: nueva matriz de aceptación `docs/scavium-faucet/phasex-impl26-acceptance-matrix-3894.md`, separa garantías focales de condiciones pendientes de cierre general. Sin cambios productivos en este lote.
- PX6.1 abierto: RPC/EVM real, reorg/finality real, multiproceso con procesos independientes, E2E. PX1.1/PX1.2 abiertos por aceptación integrada; PX1.3 por soak/leases y aceptación; X.5 sin inventario ni porcentaje verificable; 46 E2E externos pendientes.
- SQLite integral y race general diferidos para el usuario. Global estimado 82%, restante 18%; no asignar porcentaje X.5 sin medición.
- Próxima tarea: diseñar y ejecutar aceptación multiproceso real sobre la transición de fence, analizar rutas productivas de reconciliación con evidencia variable y concretar criterios PX1.1/PX1.2/PX1.3.

## Actualización acumulativa corte 3897 (2026-11-28)

- Base aplicada: **iter3616**. Incremental acumulativo **iter3897** todavía no aplicado.
- Iter3895: reconciliación durable entre procesos OS independientes tras liberar barrera RPC; primer hijo confirma y segundo no duplica. PASS -count=2 tras corregir import en la prueba.
- Iter3896: ChainID incorrecto en un proceso, error explícito sin confirmar; otro proceso con ChainID correcto reconcilia una vez; sucesor idempotente. PASS -count=3 y go vet SQLite PASS.
- Iter3897: documentación, auditoría y ZIP acumulativo; sin cambio productivo en este lote.
- PX6.1 abierto: RPC/EVM real, reorg/finality real y aceptación multiproceso simultánea integral. PX1.1/PX1.2 abiertos: criterios de producto y aceptación integrada. PX1.3: soak leases. X.5: inventario y medición individual. 46 E2E externos pendientes.
- SQLite integral y race general diferidos por acuerdo para el usuario. **Global estimado 82%, restante 18%; X.5 no medido. No aplicar todavía.**
- Próxima tarea: procesos simultáneos con fallos inyectados, identificar defecto productivo concreto, precisar criterios PX1.1/PX1.2/PX1.3, y avanzar sin ejecutar suite SQLite integral ni race general.


## Actualización obligatoria — Corte 3900 (2026-11-28)

Base aplicada por usuario: **3616**. Último incremental acumulativo preparado: **3900** (sin aplicar). Continúa Implementación 26 / PhaseX.

Iter3898: `broadcast_handoff_concurrent_iter3898_test.go` ejecuta cuatro procesos OS independientes simultáneos con SQLite real y RPC simulado; un único operador reconcilia, una prueba durable, cero rebroadcast, journal resuelto. PASS -count=2.
Iter3899: pruebas focales multiproceso y reconciliación PASS -count=3; go vet SQLite PASS.
Iter3900: continuidad, auditoría y matriz actualizadas. **No se modificó código productivo en este lote.**

Pendientes reales: PX6.1 certificación RPC/EVM real, reorg/finality real, fallos inducidos durante competencia simultánea y aceptación general; PX1.1/PX1.2 aceptación funcional integrada; PX1.3 soak de leases; X.5 inventario y porcentaje verificable; 46 E2E externos (0 certificados); SQLite integral y race general diferidos al usuario. Global estimado 82%, restante 18%; X.5 sin porcentaje medido. **No aplicar todavía**. Próxima tarea: fallos/crash multiproceso durante fence/reconciliación y aceptación de hitos generales.

Ver matriz `docs/scavium-faucet/phasex-impl26-acceptance-matrix-3894.md` y auditoría estática para evidencia y condiciones.


## Actualización acumulativa — corte 3904 (2026-11-28)
- Base aplicada por usuario: **iter3616**. Incremental acumulativo **iter3904**, no aplicar todavía.
- Iter3901–3902: prueba real de SIGKILL de proceso OS después del handoff RPC y con fence adquirido; lease vivo bloquea sucesor, expiración simulada habilita sucesión; una confirmación durable, cero rebroadcast y replay idempotente. `TestBroadcast3901KillAfterHandoffSuccessorReconciles` PASS -count=3 con regresiones multiproceso y reorg; `go vet` SQLite PASS. Sin cambios productivos.
- Iter3903: matriz de aceptación actualizada. Esta evidencia local no equivale a RPC/EVM real ni prueba prolongada de expiración.
- Pendientes: PX6.1 aceptación externa RPC/EVM, finality/reorg real y fallos durante commit; PX1.1/PX1.2 aceptación funcional integrada; PX1.3 estabilidad de leases prolongada; X.5 inventario y medición individual; 46 E2E externos no certificados. SQLite integral y race general diferidos al usuario. Global estimado 82%, X.5 sin porcentaje verificable.
- Próxima tarea: estudiar el tramo de commit de reconciliación y simular SIGKILL durante escritura, buscando brechas productivas; cerrar criterios funcionales PX1.x y medir X.5 con evidencia, sin convertir pruebas focales en certificación externa.


## Actualización acumulativa — corte 3907 (2026-11-28)
- Base aplicada: **3616**. Incremental acumulativo **3907**, aún sin aplicar.
- Inspección real del código: la terminación de proceso durante commit de reconciliación ya se había cubierto en iter2720–2722 con checkpoints pre/postcommit. No se repitió como funcionalidad nueva.
- Nuevo verificador `scripts/verify-impl26-px61-crash-boundaries.sh`: cobertura focal de commit crash, handoff, lease SIGKILL, competencia de cuatro procesos y ChainID erróneo; PASS -count=2 con Go 1.23.2 offline. `bash -n` y `go vet` SQLite PASS. No se corrieron SQLite integral ni race general, por acuerdo. Sin cambios productivos.
- PX6.1 sigue abierto exclusivamente para certificación externa RPC/EVM y finality/reorg real y aceptación E2E/operativa restante; PX1.1/PX1.2 requieren criterios y aceptación integrada, PX1.3 soak real, X.5 inventario y medición, 46 E2E externos pendientes. Global 82% estimado, X.5 sin medición.
- **Próxima tarea:** priorizar brechas productivas de PX1.1/PX1.2/PX1.3 basadas en requisitos originales; evitar duplicar cobertura local existente de commit. No aplicar todavía.

## Actualización acumulativa corte 3919
- Base aplicada por usuario: 3616. Último incremental acumulativo: 3910. No aplicar todavía.
- Iter3908–3910: revisión del roadmap y matriz histórica; PX1.1 roadmap, PX1.2 siete alcances, PX1.3 no introducir runtime durante X.1. **Corregida la atribución errónea del soak de leases a PX1.3.**
- Nuevos: `scripts/verify-impl26-px1-doc-contract.py`, `docs/scavium-faucet/phasex-impl26-px1-traceability-3908.md`. Evidencia documental reproducible PX1.1/PX1.2; falta diff histórico para PX1.3.
- Próxima tarea: ubicar baseline/commit histórico de X.1 y comprobar diff; inventariar PX5.1–PX5.5 con pruebas de aceptación reales, seguir con certificación RPC/EVM externa y finality/reorg de PX6.1. No duplicar pruebas ya cubiertas.
- Estado: 82% global estimado, 18% pendiente; X.5 sin porcentaje medido; 46 E2E externos pendientes. SQLite integral y race general diferidos para servidor del usuario.


## Actualización acumulativa corte 3919

Base aplicada 3616; último incremental acumulativo 3913 (no aplicado). Iter3911: cinco testigos PX5.1–PX5.5 PASS -count=2, evidencia focal 5/5, certificación integral 0/5. Iter3912: tests adversariales de validadores históricos PX1.3 y semántico PX1 PASS; falta par original de snapshots para certificación PX1.3. Ver `docs/scavium-faucet/phasex-impl26-px5-evidence-3912.md`. PX6.1 requiere certificación RPC/EVM real; 46 E2E externos pendientes; global estimado 82%, X.5 no medido. No ejecutar SQLite integral ni race general en este entorno (diferidos para usuario). No pedir aplicar hasta cierre funcional general. Próxima tarea: implementar/certificar las brechas completas PX5.1–PX5.5, empezando por lifecycle owner, wallet proof y paridad SQLite/fallback, con cambios productivos solo si se detectan defectos reales.


## Actualización acumulativa corte 3919 (2026-11-28)
- Base aplicada por usuario: 3616. Incremental acumulativo actual: 3916 (incluye 3617–3916); no aplicar todavía.
- Iter3914: corrección productiva de exposición de errores internos en Wallet owner campaigns create/update/disable (`cmd/scavium-faucet/internal/httpapi/handler.go`), nueva prueba `owner_campaign_error_iter3914_test.go`. Los errores externos mantienen código/status 400 pero omiten `reason` interno.
- Iter3915: pruebas focales HTTP PASS count=2; verificador X.5 (5 testigos) PASS count=2; go vet httpapi PASS. SQLite integral y race general diferidos para el usuario.
- Iter3916: auditoría y continuidad actualizadas. PX1.3 requiere snapshots históricos; PX6.1 requiere RPC/EVM externo, reorg/finality real; X.5 requiere aceptación integral de PX5.1–PX5.5, rollback, concurrencia, Wallet E2E; 46 E2E externos pendientes.
- Global 82% estimado (18% pendiente); X.5 sin porcentaje de implementación verificable, 5/5 testigos focales y 0/5 criterios certificados integralmente. Próxima tarea: integrar pruebas de ciclo completo Wallet/owner y fallos de auditoría con persistencia, priorizando defectos productivos.


## Actualización acumulativa corte 3919 (2026-11-28)
- Base aplicada por usuario: 3616. Último incremental acumulativo NO aplicado: 3919.
- Iter3917: cambio productivo en `cmd/scavium-faucet/internal/httpapi/handler.go`: `GET /api/v1/wallet/campaigns` ahora admite `offset` entero no negativo, validado antes del challenge de un solo uso; se pasa a `ListOwnerCampaigns` (antes se fijaba cero). Documentación `api.md` y `openapi.yaml` actualizada.
- Iter3918: `Test(OwnerCampaign3917|OwnerCampaign3914|WalletOwnerCampaignDispatch|AdminCampaignEndpointsRequireAuth)` PASS -count=3; `go vet` HTTP API PASS. SQLite integral y race general diferidos para el usuario.
- Iter3919: ZIP acumulativo relativo a base 3616, incluye auditoría y tres documentos de continuidad al corte 3919. No aplicar todavía.
- Pendientes: PX1.1/PX1.2 aceptación documental; PX1.3 snapshots históricos; X.5 integración Wallet completa, auditoría, rollback, concurrencia, presupuesto y E2E; PX6.1 RPC/EVM externo y finality/reorg real; 46 E2E; soak leases; validación integral y race locales.
- Global 82% estimado, 18% pendiente. X.5 5/5 testigos focales, 0/5 certificados integralmente; porcentaje de implementación individual no verificado.

## Actualización acumulativa corte 3922

### Iter3920–3922 — X.5: paginación Wallet estricta (2026-11-28)
- Iter3920: corrección productiva de `GET /api/v1/wallet/campaigns`: `limit` ahora se valida antes de consumir la prueba Wallet de un solo uso. Rechaza valores vacíos, no numéricos, <=0, >500 y parámetros repetidos; default 100. `TestOwnerCampaign3920StrictLimit` PASS -count=2.
- Iter3921: rechazo de `offset` repetido para evitar ambigüedad, prueba `TestOwnerCampaign3921DuplicateOffsetRejected`, regresiones focales PASS -count=3; `go vet` HTTP API PASS. API y OpenAPI actualizados.
- Iter3922: auditoría y continuidad acumulativa; sin SQLite integral ni race general por acuerdo. Base aplicada 3616; no aplicar aún. X.5 5/5 testigos focales, 0/5 certificados integralmente, porcentaje individual no verificado; global estimado 82%, 46 E2E externos pendientes.
- Próxima tarea: probar integración Wallet real de ciclo create/list/update/disable con servicio SQLite y challenge de un solo uso, rollback/auditoría, concurrencia y presupuesto; no confundir cobertura focal con certificación integral. PX1.3 requiere snapshots históricos; PX6.1 RPC/EVM real.


## Actualización acumulativa corte 3928 (2026-11-28)
Base aplicada 3616. Incremental acumulativo 3925 no aplicado. Iter3923: validación productiva de parámetros únicos owner_address, wallet_challenge_id y wallet_signature antes de consumir prueba Wallet; HTTP PASS -count=3 y go vet PASS. Iter3924: ciclo SQLite real create/update/disable y tres auditorías, rechazo de duplicación PASS -count=2. Iter3925: auditoría y continuidad. Pendientes: integración HTTP Wallet con challenge real y SQLite, fallos transaccionales, concurrencia y presupuesto X.5; PX1.3 snapshots históricos; PX6.1 RPC/EVM externo y finality/reorg; 46 E2E. Global 82% estimado, X.5 sin porcentaje verificable, 5/5 testigos focales, 0/5 integralmente certificados. SQLite integral y race general diferidos para usuario. No aplicar todavía.


## Actualización acumulativa corte 3928 (2026-11-28)
- Iter3926: nueva prueba SQLite real con ocho actualizaciones concurrentes de presupuesto; cada commit exitoso tiene exactamente una auditoría. PASS -count=2.
- Iter3927: rechazo de presupuesto negativo sin cambio de campaña ni auditoría; regresiones 3926/3927/3924/1295 PASS -count=3 y go vet SQLite PASS.
- Iter3928: auditoría y empaquetado incremental acumulativo desde base aplicada 3616; no se modificó código productivo en este lote. No se corrieron SQLite integral ni race general, diferidos por acuerdo.
- No aplicar todavía. Global estimado 82%, pendiente 18%. X.5: 5/5 criterios con testigos focales, 0/5 certificados integralmente; porcentaje de implementación X.5 no medido. 46 E2E externos pendientes.
- Próxima tarea: integración HTTP Wallet -> desafío de un solo uso -> servicio -> SQLite con create/list/update/disable y rollback ante fallos de auditoría; ensayos externos. PX1.3 requiere snapshots históricos; PX6.1 certificación RPC/EVM externa y finality/reorg.


## Actualización acumulativa corte 3931 (2026-11-28)

- Base aplicada: 3616. ZIP acumulativo: iter3931, no aplicar todavía.
- Iter3929: validación productiva de identidad del recurso PUT antes de consumir wallet challenge: discrepancia URL/body rechazada.
- Iter3930: validación preflight de ID en disable; regresiones HTTP PASS -count=3 y go vet HTTP PASS.
- Iter3931: auditoría y continuidad acumulativa. SQLite integral y race general diferidos por acuerdo.
- Pendientes: X.5 HTTP Wallet→challenge real→servicio→SQLite, rollback/auditoría, concurrencia, presupuestos y E2E; PX1.3 snapshots históricos; PX6.1 RPC/EVM externo, finality/reorg; 46 E2E externos.
- Progreso global estimado 82%, X.5 5/5 criterios con testigos focales y 0/5 certificados integralmente, porcentaje de implementación X.5 no verificable.


## Actualización acumulativa corte 3946 (2026-11-28)
- Base aplicada por usuario: **iter3616**. Último incremental acumulativo no aplicado: **iter3934**. No solicitar aplicación todavía.
- Iter3932: corrección productiva de validación semántica de campañas Wallet create/update antes de consumir challenge de un solo uso; se reutiliza `admin.campaignFromRequest` vía `ValidateOwnerCampaignRequest3932`.
- Iter3933: pruebas Admin/HTTP de presupuesto negativo, presupuesto inválido, nombre/scope y fechas inválidas; handler HTTP devuelve 400 `invalid_campaign` sin intentar verificar challenge. Focales PASS -count=3; `go vet` Admin y HTTP PASS.
- Iter3934: auditoría y continuidad. SQLite integral y race general diferidos para el servidor del usuario.
- Pendientes: integración completa HTTP Wallet -> desafío real -> servicio -> SQLite (create/list/update/disable), auditoría y rollback bajo fallos, competencia y presupuestos; PX1.3 requiere snapshots históricos; PX6.1 RPC/EVM real y reorg/finality real; 46 E2E externos sin certificar.
- Progreso global estimado 82%, restante 18%; X.5 cinco testigos focales, cero certificados integralmente, porcentaje individual de implementación no verificable.


## Actualización acumulativa corte 3946 (2026-11-28)
- Base aplicada por usuario: 3616; incremental acumulativo de trabajo: 3937. No aplicar aún.
- Iter3935: fix productivo en disable Wallet: `body.ID` opcional debe coincidir con ID de ruta; rechazo antes de consumir prueba Wallet.
- Iter3936: prueba instrumentada verifica cero consumos de prueba ante ID contradictorio y llamada real al verificador ante IDs válidos. Focales HTTP PASS -count=3; go vet HTTP PASS.
- Iter3937: auditoría/continuidad y empaquetado. SQLite integral y race general diferidos para ejecución local por usuario.
- Global 82% estimado, 18% pendiente. X.5: 5/5 testigos focales; 0/5 criterios certificados integralmente; porcentaje de implementación individual sin medición verificable. 46 E2E externos pendientes.
- Próxima tarea: integrar HTTP Wallet, challenge real, servicio administrativo y SQLite en un recorrido completo; verificar auditoría, rollback, concurrencia, presupuesto y ownership; no repetir garantías ya cubiertas. PX1.3 requiere snapshots históricos; PX6.1 certificación RPC/EVM real.


## Actualización acumulativa corte 3946
- Base aplicada: 3616; último incremental acumulativo 3946, NO aplicar aún.
- Iter3938: prueba HTTP owner campaigns -> SQLiteReadAdminService -> SQLite real create/update/disable y persistencia, PASS -count=2; verificador Wallet instrumentado, no firma real.
- Iter3939: ajuste de fixture: PUT debe indicar enabled=true para no deshabilitar la campaña. Semántica productiva sin modificar, requiere aceptación de contrato.
- Iter3946: regresiones focales HTTP PASS -count=3 y go vet HTTP PASS. SQLite integral y race general diferidos para ejecución local del usuario.
- Siguiente prioridad: challenge criptográfico real en flujo HTTP owner -> SQLite, comprobar auditoría/rollback desde handler, definir semántica de enabled en PUT y certificar E2E.
- PX1.1/PX1.2 aceptación documental; PX1.3 snapshots históricos; PX6.1 RPC/EVM externo; 46 E2E pendientes. Global 82% estimado; X.5 5/5 testigos focales, 0/5 certificados integralmente, porcentaje de implementación sin medición.


## Actualización acumulativa corte 3946
- Base aplicada 3616; último incremental acumulativo 3946. No aplicar todavía.
- Iter3941: firma ECDSA real y desafío persistente consumido una sola vez por HTTP Wallet para crear campaña en SQLite; replay rechazado.
- Iter3942: firma inválida no consume desafío; firma válida posterior crea; replay rechazado.
- Iter3946: pruebas focales HTTP PASS -count=3; go vet HTTP PASS. Sin cambios productivos; SQLite integral y race general diferidos.
- Pendientes: X.5 update/disable firmados en E2E único, rollback de auditoría inducido desde HTTP, concurrencia autenticada y certificación externa; PX6.1 RPC/EVM real y finality; PX1.3 snapshots históricos; 46 E2E externos. Global estimado 82%, X.5 5/5 testigos focales y 0/5 certificados integralmente; porcentaje individual no verificable.


## Actualización acumulativa corte 3946

- Base aplicada: 3616. Incremental acumulativo: 3946. No aplicar todavía.
- Iter3944: prueba integrada HTTP Wallet con tres desafíos y firmas ECDSA reales, create/update/disable y persistencia SQLite, PASS -count=2.
- Iter3945: segundo disable con nuevo desafío válido rechazado; regresiones focales PASS -count=3; go vet HTTP API PASS.
- Iter3946: actualización de auditoría y continuidad; no cambios productivos en este lote.
- Pendientes X.5: fallo inducido de auditoría desde HTTP, concurrencia autenticada y certificación E2E externa. PX6.1: RPC/EVM real y finality/reorg. PX1.3: snapshots históricos. SQLite integral y race general diferidos al usuario.
- Global 82% estimado; X.5 5/5 con evidencia focal, 0/5 certificación integral, porcentaje de implementación no verificable. 46 E2E externos pendientes.


## Actualización acumulativa corte 3949

- Base aplicada 3616. Incremental acumulativo 3949; no aplicar todavía.
- Iter3947: integración HTTP Wallet con firma ECDSA real, trigger SQLite que rechaza auditoría en create/update/disable y rollback de estado. Primera compilación corregida: trigger desde conexión database/sql independiente. PASS -count=2.
- Iter3948: verificación de cero auditorías tras cada fallo y una sola tras recuperación y nuevo desafío firmado. Regresiones focales PASS -count=3; go vet HTTP API PASS.
- Iter3949: auditoría y continuidad acumulativas; sin cambio productivo.
- Pendientes X.5: concurrencia autenticada desde HTTP, certificación E2E externa y aceptación integral PX5.1–PX5.5. PX6.1: RPC/EVM externo y finality/reorg. PX1.3: snapshots históricos. 46 E2E externos; SQLite integral y race general diferidos al usuario.
- Global 82% estimado; X.5 5/5 testigos focales, 0/5 certificados integralmente; porcentaje individual no verificable.


## Actualización acumulativa corte 3952 (Iter3950–3952)
- Base aplicada por usuario: iter3616; incremental acumulativo pendiente de aplicar: iter3952 (incluye 3617–3952). No aplicar todavía.
- Nuevo test HTTP Wallet `owner_campaign_concurrent_iter3950_test.go`: seis desafíos persistentes y firmas ECDSA reales, POST disable concurrentes, a lo sumo una respuesta exitosa, estado SQLite deshabilitado y exactamente una auditoría durable. Fixture corregido para `enabled:true`.
- Pruebas focales 3950/3947/3944/3942/3941 PASS -count=8 y go vet HTTP API PASS. No SQLite integral ni race general (diferidos para usuario).
- Siguiente trabajo prioritario: evaluar errores de contención y recuperación HTTP, certificar E2E externos de PX5.1–PX5.5; PX6.1 RPC/EVM real; PX1.3 snapshots históricos; PX1.1/PX1.2 aceptación documental. 46 E2E externos sin certificar. Global estimado 82%, X.5 5/5 testigos focales, 0/5 certificados integralmente; porcentaje individual X.5 no verificable.


## Actualización acumulativa corte 3955 (Iter3953–3955)
- Base aplicada por usuario: 3616; incremental acumulativo pendiente: 3955. No aplicar todavía.
- Test de concurrencia HTTP Wallet con seis firmas ECDSA extendido: después de contención, nueva campaña creada con nuevo desafío firmado y persistida en SQLite. PASS -count=3 junto a regresiones 3947/3944/3942; go vet HTTP API PASS.
- Sin cambios productivos. SQLite integral y race general diferidos al usuario.
- Pendientes: X.5 certificación E2E externa y aceptación integral PX5.1–PX5.5; PX6.1 RPC/EVM real finality/reorg; PX1.3 snapshots históricos; PX1.1/PX1.2 aceptación documental; 46 E2E externos; pruebas prolongadas. Global estimado 82%, X.5 5/5 testigos focales y 0/5 certificados integralmente; porcentaje X.5 no verificable.


## Actualización acumulativa corte 3959 (Iter3956–3959)
- Base aplicada por usuario: iter3616. Incremental acumulativo actual: iter3959 (3617–3959). No aplicar todavía.
- Nuevo test HTTP Wallet `owner_campaign_signed_list_iter3956_test.go`: GET firmado ECDSA real con desafíos persistentes y SQLite, dos campañas con paginación sin duplicados, replay rechazado, paginación inválida sin consumo de desafío, aislamiento de una segunda billetera con firma válida.
- Regresiones focales 3956/3950/3947/3944/3942/3941 PASS -count=3; go vet HTTP API PASS. Sin cambios productivos. No SQLite integral ni race general por acuerdo.
- Pendientes de cierre: X.5 aceptación integral PX5.1–PX5.5 y E2E externos; PX6.1 RPC/EVM real y finality/reorg; PX1.3 snapshots históricos; PX1.1/PX1.2 aceptación documental; 46 E2E externos y pruebas prolongadas. Global 82% estimado, X.5 5/5 testigos focales, 0/5 certificados integralmente; porcentaje X.5 no verificable.


## Actualización acumulativa corte 3962 (2026-11-28)
Base aplicada 3616. Acumulativo 3617–3962 NO APLICADO. Iter3960: prueba HTTP con firma ECDSA y desafío SQLite real: segunda billetera autenticada no puede actualizar ni deshabilitar campaña ajena. Iter3961: confirma persistencia intacta y posterior actualización válida del dueño; regresiones focales PASS -count=3 y go vet HTTP API PASS. Iter3962: matriz de brechas `docs/scavium-faucet/phasex-impl26-px5-acceptance-gap-iter3962.md`.
Próxima tarea 3963: cubrir roles/cambios de propiedad y evaluar contratos E2E PX5.1–PX5.5; priorizar correcciones productivas cuando se detecten defectos. SQLite integral y race general diferidos al usuario; EVM RPC real, snapshots PX1.3 y 46 E2E pendientes. Global 82% histórico estimado /18% restante; X.5 5/5 focal, 0/5 integral, porcentaje individual no verificable. NO APLICAR TODAVÍA.


## Actualización acumulativa corte 3965 (2026-11-28)
- Base aplicada por usuario: iter3616. Incremental acumulativo iter3965 aún NO aplicado.
- Iter3963: creación firmada rechazada para titular antiguo después de transferencia de token; nuevo titular puede crear. Cero campaña/auditoría no autorizadas.
- Iter3964: PUT/disable firmados del titular antiguo rechazados tras transferencia, incluso para campaña anterior; estado y auditoría intactos. Regresiones HTTP -count=3 y go vet PASS.
- Iter3965: documentación y ZIP acumulativo; sin cambio productivo en esta ronda.
- X.5 PX5.3: propiedad y transferencia con evidencia focal local; pendientes aceptación E2E externa, matriz formal de roles y certificación integral. PX5.1/PX5.2/PX5.4/PX5.5 requieren aceptación integral y escenarios externos.
- PX1.1/PX1.2: aceptación documental; PX1.3: snapshots históricos; PX6.1: RPC/EVM real y finality/reorg; 46 E2E externos; leases prolongados. SQLite integral y race general diferidos para usuario.
- Global 82% histórico estimado (18% pendiente); X.5 cinco testigos focales y cero certificados integralmente, porcentaje individual no verificable. NO APLICAR TODAVÍA.


## Actualización acumulativa — Corte 3968 (2026-11-28)
Base aplicada 3616; último incremental acumulativo 3968, **no aplicar todavía**. Iter3966: prueba firmada del nuevo titular tras transferencia; no puede mutar campaña histórica, sí crear campaña nueva. Iter3967: se detecta que la campaña histórica sigue persistida pero queda fuera del listado Wallet de ambos titulares tras transferencia. Decisión funcional abierta sobre consulta/retención administrativa de campañas históricas y transferencia explícita; no modificar automáticamente ownership. Regresiones focales PASS -count=3; go vet HTTP API PASS. Iter3968: documentación y ZIP. Sin cambios productivos. SQLite integral y race general diferidos al usuario. Global estimado 82%, restante 18%; X.5 5/5 evidencia focal, 0/5 integral, porcentaje individual no verificable; 46 E2E externos pendientes. PX1.1/PX1.2 aceptación documental, PX1.3 snapshots originales, PX6.1 RPC/EVM real y finality/reorg. Próxima tarea: definir y validar el contrato de consulta histórica tras transferencia y continuar brechas PX5.1–PX5.5 sin declarar aceptación integral.


## Actualización acumulativa corte 3971 (2026-11-28)
- Base aplicada por usuario: iter3616. ZIP acumulativo actual: iter3971, NO aplicar todavía.
- Iter3969: devolución del token restaura lectura y capacidad de actualización firmada del propietario histórico; antiguo titular intermedio pierde acceso. Prueba focal PASS.
- Iter3970: cambio PRODUCTIVO en SQLite `DisableOwnerCampaignWithAudit` exige token habilitado, cerrando brecha de autorización frente a update/create. Prueba HTTP firmada y auditoría PASS.
- Iter3971: regresiones HTTP de titularidad, lectura, rollback y concurrencia PASS -count=3; go vet HTTP/SQLite PASS. SQLite integral y race general diferidos para ejecución local del usuario.
- Pendiente X.5: contrato de consulta administrativa de campañas históricas tras transferencias; aceptación integral PX5.1–PX5.5, 46 E2E externos, certificación multiproceso y pruebas finales. PX1.1/PX1.2 aceptación documental, PX1.3 snapshots históricos, PX6.1 RPC/EVM real con reorg/finality. Global 82% histórico estimado, X.5 5/5 testigos focales y 0/5 certificados integralmente; porcentaje X.5 no verificable.
- Próxima tarea: estudiar opciones de acceso administrativo histórico sin permitir secuestro de propiedad; ampliar controles de token deshabilitado y regresiones focales, sin ejecutar SQLite integral ni race general.


## Actualización acumulativa — corte 3974 (2026-11-28)
Base aplicada 3616; incremental acumulativo 3974 NO aplicado. Iter3972: corrección productiva en `UpdateOwnerCampaignWithAudit` para exigir token fuente habilitado. Prueba HTTP con firma ECDSA verifica rechazo sin auditoría. Iter3973: reactivación restaura permiso de actualización y genera una auditoría durable. Pruebas focales PASS -count=3 y go vet HTTP API/SQLite PASS. Iter3974: actualización de auditoría y continuidad. SQLite integral y race general diferidos para el usuario. Global estimado 82%, 18% pendiente; X.5 5/5 evidencia focal, 0/5 certificación integral; 46 E2E externos pendientes. No aplicar todavía. Próxima tarea: analizar autorización de cambios de token en update y contrato de administración histórica, cerrar criterios locales restantes y preparar aceptación externa.
