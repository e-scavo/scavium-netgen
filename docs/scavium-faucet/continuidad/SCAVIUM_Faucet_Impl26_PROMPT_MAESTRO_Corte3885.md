# SCAVIUM Faucet — Prompt maestro autocontenido — Implementación 26, corte 3849

## Mandato y base
Continuar SCAVIUM Faucet, repositorio `scavium-netgen`, **Implementación 26 / PhaseX**, sin reiniciar trabajo ni cambiar numeración. Base integral aplicada y confirmada por usuario: **3616**. Último incremental acumulativo de esta conversación: **3826**, que incorpora todos los archivos modificados/nuevos respecto de 3616; NO está aplicado. Próxima iteración **3827**. Para continuar en otro chat, cargar base integral 3616 + incremental 3826 (o un ZIP integral ya fusionado confirmado por el usuario); NO aplicar incrementales anteriores sobre 3826 ni asumir que 3826 está aplicado. El ZIP incremental tiene rutas relativas a la raíz del repo. Leer auditoría `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md` y verificar el código real antes de modificarlo.

## Reglas obligatorias
- Priorizar implementación funcional real y cierres generales sobre nuevas herramientas de verificación, tests redundantes o aumentos de timeout.
- Iterar internamente varias veces: inspección, cambio productivo cuando corresponda, regresiones focales, correcciones y auditoría; no inventar avances ni pruebas.
- ZIP acumulativo relativo a base 3616, solo archivos intervenidos/nuevos, incluyendo auditoría actualizada. No pedir aplicación hasta un hito general suficientemente cerrado. Indicar explícitamente cuándo aplicar.
- Informar pendientes reales por PX1.1, PX1.2, PX1.3, PX6.1, X.5 y 46 E2E; global histórico 82% estimado / 18% pendiente; X.5 sin porcentaje individual certificable. No elevar porcentajes sin evidencia.
- **Acuerdo expreso del usuario:** DIFERIR SQLite integral y race general para ejecución posterior en su servidor; no gastar iteraciones locales intentando certificarlas. Conservar pruebas focales y vet pertinentes. Tampoco declarar Go general, E2E ni RPC/EVM externo como PASS.
- Mantener y actualizar siempre los tres archivos de continuidad: PROMPT_MAESTRO, HANDOFF y PROXIMA_TAREA. Anticipar cambio de chat por volumen.
- No ejecutar transacciones blockchain con fondos reales ni despliegues sin autorización.

## Estado funcional hasta 3823
- PX1.3: se consolidaron pruebas focales de lease/contención SQLite bajo race, inventario de 1852 tests superiores, ejecución segmentada de brecha de 854 tests (854 PASS en shards, no ejecución integral única). SQLite integral quedó inconclusa por límites de tiempo; diferida por usuario. Política histórica: prioridad snapshot > accounting_at > created_at, sin inventar fecha de aprobación; corrupción fail-closed y errores con ID de claim en `store.go` (iter3818). No afirmar PX1.3 cerrado: aceptación funcional y estabilidad general siguen abiertas.
- PX6.1: iter3821 corrige `worker.go`: worker con auditoría canónica habilitada, sin recuperación confirmada, conserva en `sending` un error RPC genérico ambiguo y detiene lote, sin Fail/requeue ni segundo envío. Regresión `worker_canonical_sender_iter3821_test.go`, focal y paquete worker PASS en iter3822; falta integración RPC->journal->ACK multiproceso, crash/Commit, finality/reorg y certificación externa.
- PX1.1/PX1.2: criterios semánticos y aceptación integrada abiertos; consultar auditoría para detalle real, no asumir que faltan implementaciones específicas sin inspección.
- X.5: no hay medición individual verificable. 46 E2E externos: 0/46 certificados formalmente.
- En iter3824–3826 se actualizaron continuidad y auditoría para evitar perder corte, sin cambios productivos ni nuevas certificaciones. La siguiente tarea debe ser funcional.

## Entorno Go 1.23.2 y dependencias offline del proyecto
Go `1.23.2` linux/amd64, módulo `scavium-netgen` con `go.mod` Go 1.23.2, `go-ethereum v1.15.11`, `modernc.org/sqlite v1.37.0`. Archivo compartido `scavium-go123-dependencies-impl26-v2.zip` (166 módulos). Entorno de esta conversación: `GOMODCACHE=/mnt/data/scavium-modcache`, `GOPROXY=file:///mnt/data/scavium-modcache/cache/download`, `GOSUMDB=off`, `GOTOOLCHAIN=local`. Estas rutas pueden cambiar en otro chat; comprobar antes de usarlas.

## Referencias de continuidad
Leer `SCAVIUM_Faucet_Impl26_HANDOFF_Corte3849.md`, `SCAVIUM_Faucet_Impl26_PROXIMA_TAREA_Corte3849.md`, `docs/scavium-faucet/phasex-impl26-validation-deferred-3822.md`, `docs/scavium-faucet/phasex-impl26-legacy-accounting-policy.md` y la auditoría estática. Corte 3826 no implica aplicar el ZIP todavía.


## Actualización acumulativa iter3830 (2026-11-28)

Base aplicada 3616; último incremental acumulativo 3830 **no aplicado**. Iter3828 agrega regresión de ACK incierto después de broadcast con hash en worker canonical-only: detiene lote, no reencola ni difunde un segundo pago. Regresiones focales PASS x3. Iter3829 repite pruebas de integración RPC/SQLite y recuperación multiproceso 2986/3272 PASS x2; go vet worker PASS. **No hubo cambio productivo en 3828–3830**. SQLite integral y race general diferidos para el servidor del usuario. PX6.1 externo, PX1.1/PX1.2, PX1.3 y X.5 siguen abiertos. Global estimado 82%; X.5 sin medición. Próxima tarea: identificar defecto real en journal/ACK ante interrupción de Commit o finality/reorg; no reiterar únicamente regresiones. Conservar estos tres archivos dentro del ZIP incremental.

### Actualizacion iter3833 (2026-11-28)
- Base aplicada: 3616. Incremental acumulativo actual: 3833, **no aplicado**.
- Iter3831: cambio productivo en worker.go para preservar cancelacion del contexto junto a errores de evidencia posbroadcast (hash ausente, evidencia contradictoria, hash repetido); evita ocultar el estado de shutdown en rutas fail-closed.
- Iter3832: regresiones nuevas para sender que cancela el contexto y devuelve hash ausente o estado contradictorio; focal PASS x2, paquete worker PASS, go vet worker PASS.
- Iter3833: auditoria y empaquetado. SQLite integral y race general diferidos para el usuario. PX1.1/PX1.2/PX1.3/PX6.1/X.5 generales abiertos; 46 E2E externos pendientes. Global 82% estimado, X.5 no medido.
- Proxima prioridad: cambios funcionales verificables de PX6.1 en puntos de interrupcion de Commit y recuperacion RPC -> journal -> ACK; evitar iteraciones dedicadas solo a herramientas de test. Conservar los tres documentos de continuidad dentro del ZIP incremental.


## Actualización obligatoria — corte 3849 (2026-11-28)

- Base integral aplicada por usuario: **3616**. Incremental acumulativo actual: **3836**, todavía NO aplicado; todos los archivos del ZIP deben colocarse sobre esa base.
- Iter3834: cambio productivo en `cmd/scavium-faucet/internal/worker/worker.go`: `validateSenderPayoutEvidence2557` rechaza un importe de claim nil cuando el sender proporciona `ValueWei`, sin panic y sin autorizar ACK de evidencia contradictoria.
- Iter3835: regresión `worker_evidence_nil_amount_iter3834_test.go`; focal `TestWorker(3834|3831|3828|3821)` PASS x2; paquete worker completo PASS; `go vet` worker PASS.
- Iter3836: actualización de auditoría, **tres documentos de continuidad actualizados al mismo corte** y empaquetado incremental acumulativo.
- **Acuerdo de validación:** SQLite integral y race general diferidos para el servidor del usuario. Mantener pruebas focales, no declarar certificación general.
- **Hitos abiertos:** PX6.1 (Commit/RPC/journal/ACK multiproceso, finality/reorg y certificación EVM real), PX1.1/PX1.2 (aceptación semántica integrada), PX1.3 (aceptación funcional y estabilidad prolongada), X.5 (sin porcentaje individual medido), 46 E2E externos (0 certificados). Global estimado 82%, sin recálculo.
- **Próxima tarea prioritaria:** revisar fallos reales de persistencia del journal y ACK con inyección de error de Commit; corregir defectos productivos reproducibles; después inspeccionar PX1.1/PX1.2. No solicitar aplicación del ZIP hasta un cierre funcional general.
- **Empaquetado:** incluir `docs/scavium-faucet/continuidad/SCAVIUM_Faucet_Impl26_PROMPT_MAESTRO_Corte3849.md` y verificar su contenido, además de auditoría y código acumulativo.


## Actualización obligatoria — corte 3849 (2026-11-28)

- Base integral aplicada: **3616**. Incremental acumulativo **3840**, todavía NO aplicado.
- Iter3837: cambio productivo en `cmd/scavium-faucet/internal/worker/worker.go`: cuando falla ACK y `InspectDurableAck2749` devuelve `(false, nil)`, el error explicita que no se observó commit durable; **no** significa que el broadcast no haya ocurrido. Se detiene lote sin Fail/requeue ni segundo envío.
- Iter3838: regresiones `TestWorker3837NegativeAckReadbackDoesNotAuthorizeRetry` y `TestWorker3838NegativeReadbackPreservesCancellation` (cancelación simultánea). Focal con regresiones ACK previas PASS `-count=2`; paquete worker completo PASS; `go vet` worker PASS.
- Iter3839–3840: auditoría y continuidad actualizadas; ZIP acumulativo con los tres documentos de **corte 3849**.
- SQLite integral y race general diferidos para el servidor del usuario. No afirmar certificación externa RPC/EVM ni 46 E2E.
- Hitos generales PX1.1/PX1.2/PX1.3/PX6.1/X.5 abiertos. Global estimado **82%**, X.5 sin medición propia.
- Próxima tarea: estudiar ventanas reales de Commit en journal/ACK y reconciliación tras reinicio; corregir defectos productivos reproducibles, luego avanzar criterios funcionales PX1.1/PX1.2. No aplicar incremental hasta cierre general.


## Actualización iter3841–3843 (2026-11-28)

- Base aplicada por usuario: **3616**. Incremental acumulativo: **3843**, aún NO aplicado.
- **Iter3841:** `worker.go` exige inspección durable de claim/hash después de `Ack` exitoso cuando el store implementa `InspectDurableAck2749`. Ausencia de commit o error de inspección detiene el lote y exige reconciliación, sin Fail/requeue ni segundo pago.
- **Iter3842:** nueva regresión `worker_ack_success_readback_iter3841_test.go` cubre ausencia de commit, error de lectura y commit verificado. Se actualizó el fixture histórico 3194 para representar correctamente el primer ACK durable. `go test ./cmd/scavium-faucet/internal/worker -count=2` PASS; `go vet` worker PASS.
- **Iter3843:** auditoría y continuidad actualizadas. SQLite integral y race general diferidos para el servidor del usuario. PX6.1 externo (Commit, reinicios, RPC/EVM, finality, reorg) continúa abierto; PX1.1/PX1.2/PX1.3/X.5 y 46 E2E también. Global estimado **82%**, X.5 sin medición.
- **Próxima tarea:** validar ACK durable y journal con integración SQLite focal, investigar ventanas de Commit y reinicio; continuar criterios funcionales PX1.1/PX1.2. No aplicar el ZIP hasta cierre general.
- **Empaquetado:** incluir obligatoriamente los tres documentos de continuidad `Corte3849.md` dentro del ZIP y verificar su contenido.

## Actualización corte 3849 (2026-11-28)

### Iter3844–3846 — PX6.1: ACK SQLite y respuesta perdida (2026-11-28)
- Iter3844: `worker_ack_commit_boundary_iter3844_test.go` integra worker real con SQLite para ACK normal y respuesta perdida despues del commit. El segundo pago no se emite ante error ambiguo; conexion nueva verifica la persistencia del primer ACK.
- Iter3845: regresion focal TestWorker3844 y TestAck2749InspectCommittedAndInterrupted PASS -count=2; go vet worker PASS. No SQLite integral ni race general, diferidos al usuario.
- Iter3846: auditoria y documentos de continuidad al corte; ZIP acumulativo relativo a base aplicada 3616. Sin cambio productivo en esta ronda; PX6.1 externo y otros hitos generales abiertos.
- Global 82% estimado, X.5 no medido, 46 E2E externos no certificados. No aplicar todavia.

Próxima prioridad: cubrir fallo de commit previo a ACK, reanudación tras reinicio y reconciliación RPC/EVM; no repetir suite integral ni race general en este entorno. Mantener ZIP acumulativo desde 3616 y actualizar los tres documentos en cada entrega.


## Actualización corte 3849 — integración SQLite ACK precommit
- Iter3847–3848: integración SQLite real con dos ventanas de rechazo de ACK (INSERT transacción y UPDATE estado sent), rollback íntegro, preservación de sending, inspección durable negativa y reinicio sin retransmisión; pruebas focales PASS.
- Iter3849: validación focal 3844/3847 PASS ×3 y go vet SQLite PASS. No hubo cambios de lógica productiva en esta ronda.
- SQLite integral y race general diferidos al servidor del usuario. PX6.1 sigue abierto: reconciliación externa RPC/EVM, finality/reorg y certificación multiproceso completa. PX1.1/PX1.2 y PX1.3 pendientes de aceptación integrada. X.5 sin porcentaje medido; 46 E2E externos pendientes. Global estimado 82%.
- Base aplicada 3616; este incremental es acumulativo; no aplicar todavía.

## Actualización acumulativa al corte 3852 — 2026-11-28

- Base aplicada por usuario: **impl26 iter3616**; el incremental 3852 es acumulativo desde 3616. No aplicar todavía.
- Iter3850: integración SQLite real `worker_ack_restart_iter3850_test.go`: después de commit ACK confirmado con respuesta perdida, se cierra la conexión, se abre SQLite de nuevo y el worker no retransmite el primer reclamo; sí puede enviar el segundo, con ACK durable. PASS -count=2.
- Iter3851: integración focal combinada 3850/3847/3844, recuperación multiproceso 3272 y RPC SQLite 2986 PASS -count=2; `go vet` sqlite PASS. **No se ejecutaron SQLite integral ni race general**, diferidos al usuario.
- Iter3852: auditoría y continuidad actualizadas; ZIP acumulativo. Sin cambios productivos en esta ronda: cobertura de aceptación del circuito ACK y reinicio; PX6.1 general sigue abierto.
- Pendientes de PX6.1: finality/reorg y certificación RPC/EVM externa, aceptación integrada de reconciliación entre procesos y ventanas de crash adicionales. PX1.1/PX1.2: aceptación integrada y criterios funcionales. PX1.3: estabilidad prolongada de leases y aceptación. X.5: medición individual/certificación. 46 E2E externos: no certificados. Global 82% estimado, X.5 no medido.


## Actualización acumulativa — corte 3855 (2026-11-28)
Base aplicada: 3616. Último incremental acumulativo generado: 3855; no aplicar todavía.
Iter3853: prueba SQLite de marcador RPC persistente tras cierre y reapertura; ACK bloqueado, sending preservado, ninguna transacción.
Iter3854: prueba de exclusión global: un marcador de otro reclamo también bloquea ACK tras reinicio. Pruebas focales PASS -count=2, go vet SQLite PASS.
Iter3855: empaquetado y auditoría actualizada. Sin cambios productivos en esta ronda.
Pendientes de cierre: PX6.1 reconciliación integral RPC→journal→ACK, aceptación multiproceso y finality/reorg EVM externo; PX1.1/PX1.2 aceptación integrada y criterios funcionales; PX1.3 estabilidad de leases y aceptación; X.5 medición y certificación; 46 E2E externos sin certificar. SQLite integral y race general diferidos al usuario. Global estimado 82%, X.5 no medido.
Próxima tarea: identificar brecha productiva concreta en reconciliación RPC/EVM y ejecutar regresiones focales sin suites integrales.


## Actualización del corte 3858 (2026-11-28)
- Base aplicada por usuario: **3616**. Último incremental acumulativo producido: **3858**. **No aplicar todavía**.
- Iter3856: cambio productivo en `cmd/scavium-faucet/internal/store/sqlite/ack_receipt_inspection_iter2749.go`: readback ACK `sent` rechaza confirmación operativa si existe cualquier ventana `broadcast_inflight` global sin resolver. Regresión `ack_inspection_global_fence_iter3856_test.go` verifica bloqueo y rehabilitación tras reconciliación.
- Iter3857: pruebas focales 3856/3854/3853/2749/2751/2986 PASS `-count=3`, `go vet` SQLite PASS. No ejecutar SQLite integral ni race general en este entorno; el usuario los realizará localmente.
- Iter3858: ZIP incremental acumulativo y auditoría actualizados. Se mantienen los tres documentos de corte **3858** dentro del ZIP.
- Pendientes: PX6.1 aceptación completa de RPC/EVM → journal → ACK multiproceso y finality/reorg externos; PX1.1/PX1.2 aceptación integrada; PX1.3 estabilidad de leases y aceptación; X.5 medición y certificación; 46 E2E externos; validación final local.
- Global estimado **82%** (18% pendiente). X.5 sin porcentaje medido. Próxima tarea: estudiar reconciliación de finality/reorg y ventanas multiproceso buscando defectos productivos concretos, no sumar pruebas redundantes.

## Actualización del corte 3861 (2026-11-28)

- Base integral aplicada por usuario: **3616**. Incremental acumulativo: **3861**, todavía **NO aplicar**.
- Iter3859: cambio productivo en `cmd/scavium-faucet/internal/store/sqlite/broadcast_chain_evidence_iter2703.go`. La inspección RPC comprueba ChainID contra el journal firmado antes y después de leer recibo/cabecera cuando el proveedor expone esa capacidad. No se elimina barrera ni se autoriza retransmisión ante cambio de red.
- Iter3860: regresión `broadcast_chain_identity_iter3859_test.go` con red errónea, cambio de red y red estable. Focal TestBroadcast(3859|2742|2743|2703|2704|2736|2740) PASS -count=3; go vet SQLite PASS. No SQLite integral ni race general, diferidos al usuario.
- Iter3861: actualización de auditoría, continuidad y ZIP acumulativo.
- PX6.1 sigue abierto: reconciliación RPC/EVM integral multiproceso, finality/reorg externa y aceptación E2E. PX1.1/PX1.2: aceptación integrada; PX1.3: estabilidad prolongada de leases; X.5: medición individual y certificación; 46 E2E externos no certificados.
- Progreso global estimado **82%**, pendiente **18%**; X.5 sin medición propia. Próxima tarea: estudiar ventanas de reorg y aceptación integrada de los hitos, priorizando defectos productivos reproducibles.


## Actualización acumulativa corte 3864 (2026-11-28)

Base aplicada: incremental 3616. Último incremental acumulativo preparado: 3864, **todavía no aplicar**. Iter3862: `sending_rpc_inspection_iter235.go` conserva la causa original de errores ChainID RPC, antes y después de inspeccionar evidencia; distingue error del proveedor de discrepancia de red. Regresión `sending_rpc_error_iter3862_test.go`; pruebas focales PASS -count=3; go vet SQLite PASS. No SQLite integral ni race general, diferidos al usuario.

Pendientes reales: PX6.1 certificación RPC/EVM externa, reconciliación multiproceso y finality/reorg; PX1.1/PX1.2 aceptación integrada; PX1.3 estabilidad de leases y aceptación; X.5 medición individual y certificación; 46 E2E externos; validación final integral/race local. Global 82% estimado, X.5 sin porcentaje verificable. Próxima tarea: analizar brechas de finality/reorg y reconciliación productiva; priorizar cierre de hito general, no sólo regresiones.


### Actualizacion iter3865-3867 (2026-11-28)
- Iter3865: correccion productiva en broadcast_chain_evidence_iter2703.go: segunda lectura de recibo y cabecera canonica antes de publicar finality positiva; si hay drift/reorg, se rechaza sin liberar broadcast_inflight. Nueva regresion broadcast_finality_recheck_iter3865_test.go (estable, receipt drift, header reorg).
- Iter3866: cancelacion prioritaria del contexto despues de lecturas RPC de recibo, altura y cabecera; errores de ChainID RPC conservan la causa original. Pruebas focales TestBroadcast(3865|2703|3859|2760|2704|2705) PASS -count=3; go vet SQLite PASS.
- Iter3867: auditoria y documentos de continuidad al corte; ZIP acumulativo relativo a base aplicada 3616. SQLite integral y race general diferidos al usuario. No certifica EVM externo, 46 E2E, ni PX6.1 general. Progreso global estimado 82%, X.5 no medido. No aplicar todavia.
- Proxima tarea: revisar otras ventanas de reorg y aceptacion integrada PX6.1; precisar criterios PX1.1/PX1.2/PX1.3 y X.5 sin declarar cierre general.


## Actualización acumulativa — corte 3870 (2026-11-28)
- Base aplicada por usuario: 3616. Último incremental acumulativo no aplicado: 3870.
- Iter3868: revalidación productiva de altura RPC (`BlockNumber`) antes de confirmar finality diagnóstica, detectando rollback y error del proveedor; barrera `broadcast_inflight` preservada.
- Iter3869: regresiones focales de broadcast/finality PASS -count=3; go vet SQLite PASS. No se ejecutó SQLite integral ni race general, diferidos al usuario.
- Iter3870: auditoría y ZIP acumulativo actualizados. Global 82% estimado, 18% pendiente; X.5 sin porcentaje medido; 46 E2E externos no certificados.
- PX6.1 pendiente: aceptación integral de reconciliación RPC/EVM, recuperación multiproceso, finality/reorg externo. PX1.1/PX1.2: criterios funcionales y aceptación integrada; PX1.3: leases prolongados y aceptación; X.5: medición y certificación.
- Próxima tarea: analizar otros defectos productivos verificables de reorg/recuperación y cerrar criterios de aceptación. No aplicar todavía.

## Actualización acumulativa — corte 3873 (2026-11-28)
- Base aplicada: 3616; último incremental acumulativo aún no aplicado: 3873.
- Iter3871: cambio productivo en `ReleaseVerifiedBroadcastBarrier2705` para detectar rollback de altura después de la comprobación de profundidad, dentro de la transacción SQLite, antes de borrar la barrera. Regresión real `TestBroadcast3871LateHeadRollbackRetainsMarker` PASS -count=2.
- Iter3872: regresiones focales 3871/2736/2737/2738/3865/3868/2705 PASS -count=3 y go vet SQLite PASS. No se ejecutó SQLite integral ni race general, diferidos al usuario.
- Iter3873: auditoría y ZIP acumulativo actualizados. Global 82% estimado, 18% pendiente; X.5 sin medición individual verificable; 46 E2E externos pendientes.
- Hitos abiertos: PX6.1 aceptación de reconciliación RPC/EVM multiproceso y finality/reorg externa; PX1.1/PX1.2 aceptación funcional integrada y criterios; PX1.3 estabilidad prolongada de leases; X.5 medición y certificación.
- Próxima tarea: examinar la ruta productiva de liberación/reconciliación después del cambio de altura y criterios de aceptación restantes; no aplicar el ZIP hasta cierre general.


## Actualización acumulativa — corte 3879 (2026-11-28)
Base aplicada: 3616. Incremental acumulativo sin aplicar: 3876.
Iter3874: comprobación final de altura después de DELETE y triggers, antes de commit, con rollback ante reorg tardío.
Iter3875: prueba de error RPC tardío, preservando la causa y restaurando barrera.
Pruebas focales 3865/3868/3871/3874/3875 PASS -count=3; go vet SQLite PASS.
No se ejecutaron SQLite integral ni race general, diferidos a validación local del usuario.
Estado: PX6.1 ABIERTO; falta aceptación completa multiproceso, RPC/EVM externo, finality/reorg; PX1.1/PX1.2 aceptación funcional; PX1.3 leases prolongados; X.5 medición y certificación; 46 E2E externos. Global estimado 82%, X.5 sin porcentaje verificable.
Próxima tarea: examinar transición RPC-journal-ACK tras liberación y aceptación funcional integrada; no aplicar ZIP hasta cierre general.


## Actualización acumulativa — corte 3879 (2026-11-28)
- Base aplicada por usuario: **3616**. Último incremental acumulativo generado: **3879**, que incluye todas las rutas cambiadas de 3617 a 3879. **NO aplicar aún**.
- Iter3877: `ReleaseVerifiedBroadcastBarrier2705` comprueba ChainID nuevamente tras DELETE/triggers, antes de Commit; si hay cambio de red o error RPC, rollback preserva barrera. Regresión `TestBroadcast3877PostDeleteChainSwitchRollsBack` PASS ×2.
- Iter3878: pruebas focales 3877/3874/3875/3871/2742/2705/2736/2737/2738 PASS ×3; `go vet` SQLite PASS. No SQLite integral ni race general: diferidos al usuario.
- Hitos: PX6.1 **ABIERTO** por certificación RPC/EVM externa, aceptación multiproceso y finality/reorg real; PX1.1/PX1.2 requieren criterios funcionales y aceptación integrada; PX1.3 requiere aceptación y estabilidad de leases; X.5 sin medición individual verificable; 46 E2E externos no certificados.
- Progreso global **82% estimado**, restante **18%**; X.5 porcentaje **no medido**.
- Próxima tarea: estudiar transición posterior a liberación de barrera hasta reconciliación y ACK, y cerrar criterios verificables de PX1.1/PX1.2/PX1.3. Priorizar código productivo con defecto reproducible.
- Entorno Go: Go 1.23.2, GOMODCACHE offline, GOTOOLCHAIN=local. Dependencias compartidas `scavium-go123-dependencies-impl26-v2.zip` (166 módulos).

## Actualización acumulativa — corte 3885 (2026-11-28)
- Base aplicada por usuario: **3616**. Incremental acumulativo **3882**; NO aplicar todavía.
- Iter3880: corrección productiva en `broadcast_recovery_release_iter2705.go`: tras DELETE de barrera y triggers, segunda comprobación de recibo y cabecera canónica antes de Commit. Reorg tardío y fallos RPC revierten el DELETE y preservan barrera.
- Iter3881: regresión SQLite real `broadcast_release_postdelete_canonical_iter3880_test.go`: recibo cambiado, cabecera cambiada, errores RPC de ambas consultas y recuperación estable. PASS -count=2.
- Iter3882: regresiones focales `TestBroadcast(3880|3877|3874|3871|3868|3865|3859|3856|3218|2986)` PASS -count=3; `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS. No SQLite integral ni race general por acuerdo.
- Hitos: PX6.1 **ABIERTO** por certificación RPC/EVM externa, aceptación multiproceso y finality/reorg real; PX1.1/PX1.2 aceptación funcional integrada; PX1.3 estabilidad de leases; X.5 medición y certificación; 46 E2E externos pendientes. Global estimado 82%, restante 18%; X.5 sin porcentaje verificable.
- Próxima tarea: estudiar el circuito de reconciliación después de liberar la barrera hasta ACK durable, y concretar criterios de aceptación funcional PX1.1/PX1.2/PX1.3. Priorizar cambios productivos con defecto reproducible.
- Entorno: Go 1.23.2 offline, `GOTOOLCHAIN=local`, dependencias compartidas `scavium-go123-dependencies-impl26-v2.zip` (166 módulos).


## Actualización acumulativa corte 3885 — 2026-11-28
- Base aplicada por usuario: **3616**. Último incremental acumulativo generado: **3885**; **no aplicar todavía**.
- Iter3883: integración real SQLite, release verificado de barrera RPC → cierre/reapertura → reconciliación con fence → confirmación durable única → reapertura idempotente; sin retransmisión.
- Iter3884: fallo inducido del DELETE de barrera impide handoff y adquisición de fence; después del reinicio y corrección del fallo, liberación y reconciliación únicas.
- Iter3885: pruebas focales PASS -count=3 y go vet SQLite PASS. No se modificó código productivo en este lote.
- PX6.1 ABIERTO: certificación externa RPC/EVM, finality/reorg de cadena real, aceptación general multiproceso. PX1.1/PX1.2: criterios y aceptación integrada; PX1.3: leases prolongados y aceptación; X.5: medición individual; 46 E2E externos: sin certificar.
- Progreso global estimado **82%**, restante **18%**. **X.5 sin porcentaje medido**, no inventarlo.
- SQLite integral y race general diferidos por acuerdo; el usuario los ejecutará localmente al final.
- Próxima tarea: diseñar y ejecutar aceptación integrada de transición RPC → journal → ACK con fallos/reinicios y analizar defectos productivos concretos; evitar limitarse a pruebas repetidas.
