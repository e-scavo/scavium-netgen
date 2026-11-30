# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — Corte 5047

Base aplicada por usuario: **4801**. Incremental acumulativo **4802–5047**. Próxima iteración: **5048**.

## Cambios de este corte
- 4963: corrección productiva de ventana entre validación RPC y commit SQLite, con postflight de identidad de cadena, profundidad de confirmaciones y hash canónico.
- 4964: protección equivalente en replay durable de tokens y campañas.
- 4965: regresiones deterministas de pérdida de confirmaciones y reorg a la misma altura; sin activaciones, auditorías o comprobantes parciales.
- 4966: matriz transversal ampliada HTTP + SQLite + administración, dos pasadas OK y go vet OK; pruebas nuevas cinco pasadas OK.
- 4967: auditoría y entrega ZIP verificado.

## Próximo bloque de trabajo
Cerrar autoridad RPC real / finality y recuperación de extremo a extremo (PX5.4/PX6.1); luego paridad SQLite/fallback PX5.3 y contratos/permisos PX5.1. No repetir indefinidamente regresiones focales. No declarar cierre general sin pruebas suficientes.

## Restricciones y estado
No ejecutar SQLite integral ni race general; el usuario las corre localmente. Mantener tres documentos de continuidad con nombres exactos en cada ZIP, auditoría estática y todos los archivos intervenidos desde 4802. ZIP con raíz `scavium-netgen/`. No pedir aplicar hasta cierre funcional general.

Avance global histórico **82%**, pendiente **18%**; **ningún hito general cerrado**. Pendientes: PX5.4 RPC real/durabilidad; PX5.3 fallback; PX5.1 contratos/permisos; PX5.2 Wallet Flutter; PX6.1 finality/reorg; PX1 aceptación/snapshots; PX5.5 pruebas locales; 46 E2E externos.


## Corte 4972 - iteraciones 4968-4972 (paridad fallback)
- 4968: fallback DisableCampaign registra auditoria con la version UpdatedAt persistida, no con una segunda lectura de reloj.
- 4969: se ajusta regresion 4765: UpdateToken generico no puede reactivar un token deshabilitado; se prueba token habilitado distinto.
- 4970: se ajusta regresion 4726 con la misma politica de autoridad, sin relajar validacion productiva.
- 4971: seleccion completa de Test.*Campaign tres pasadas OK; seleccion Test.*(Campaign|Token) dos pasadas OK; go vet admin OK.
- 4972: paquete acumulativo, integridad y continuidad.
- No se ejecutaron SQLite integral ni race general. No se cierra PX5.3 general. Base aplicada 4801; avance historico 82%, pendiente 18%.

Proximo corte 4973: continuar PX5.3, comparar contratos SQLite/fallback y cerrar paridad restante.

## Corte 4976 — paridad de contextos


## Corte 4976 — iteraciones 4973–4976 — paridad de preflight de consultas
- 4973: `ListCampaigns` y `ListTokenRegistrations` en adaptador SQLite validan contextos nulos/cancelados antes de elegir capacidades o fallback.
- 4974: se extiende el preflight a `ListTokens`, `ListClaims` y `GetClaim`; se evita enmascarar `context.Canceled` con `ErrAtomicAuditRequired` y se evita invocar fallback con contexto nulo.
- 4975: regresión `TestAdmin4973ListContextParity` cubre 5 rutas × 3 modos (SQLite, capacidades incompletas, fallback); dos pasadas de selección focal `TestAdmin(4973|4668)|Test.*(Campaign|Token)` OK; `go vet` admin OK.
- 4976: auditoría y empaquetado acumulativo, sin ejecutar SQLite integral ni race general.
- Alcance: corrección productiva de contrato de cancelación; **PX5.3 general sigue abierto**. Base aplicada 4801; avance histórico 82%, pendiente 18%.

Próxima iteración: 4977; priorizar paridad funcional restante SQLite/fallback y cierre transversal. No aplicar hasta cierre general.


## Corte 4981 — iteraciones 4977–4981
- 4977: preflight de contexto de cinco mutaciones fallback antes de parseo y reloj.
- 4978: preflight de dos mutaciones owner fallback, evitando nil-context panic.
- 4979: pruebas focales nuevas, campañas/tokens y matriz HTTP+SQLite+admin aprobadas.
- 4980: selección focal tres pasadas y go vet tres capas OK.
- 4981: ZIP acumulativo y auditoría actualizada.
- Base aplicada: 4801; próximo 4982. Global histórico 82%, restante 18%. PX5.3 general no cerrado; faltan contratos operativos y permisos, PX5.4/PX6.1 RPC real, PX5.2 Wallet Flutter, PX1 aceptación, PX5.5 integrales locales y 46 E2E externos.
- No ejecutar SQLite integral ni race general. No pedir aplicación hasta cierre general.


## Corte 4989 — iteraciones 4982–4986 — paridad de política y allowlist
- 4982: SQLiteReadAdminService.RuntimePolicy valida contexto antes de seleccionar capacidad persistente/fallback.
- 4983: InMemoryAdminService.SetRuntimePolicy y ClearRuntimePolicy rechazan contexto cancelado/nulo antes de validar payload o actor.
- 4984: InMemoryAdminService.AddAllowlistEntry valida contexto antes de parsear dirección o leer reloj.
- 4985: regresión TestAdmin4982PolicyAndAllowlistContextParity y selección ampliada de campañas/tokens/política/allowlist/contextos dos pasadas OK; go vet de admin/httpapi/sqlite OK.
- 4986: auditoría y ZIP acumulativo verificados; sin SQLite integral ni race general.
- Base aplicada 4801, siguiente 4987. Avance histórico 82%, pendiente 18%. PX5.3 general no cerrado; se completó el subhito de preflight de cuatro rutas adicionales.


## Corte 4989 — iteraciones 4987–4989 — registro y auditoría fallback
- 4987: ReviewTokenRegistration fallback prioriza cancelación/nil sobre actor inválido; contrato coherente con preflight SQLite.
- 4988: decisión de registro, creación de token y auditoría comparten una única marca temporal monotónica, incluso ante retroceso del reloj inyectado.
- 4989: regresión TestAdmin4987ReviewFallbackParity, selección focal 2 pasadas, selección ampliada campañas/tokens/política/allowlist 2 pasadas, go vet tres capas OK.
- SQLite integral y race general diferidas. PX5.3 general sigue abierto; base aplicada 4801, siguiente 4990. Avance histórico 82%, restante 18%. No aplicar hasta cierre transversal general.


## Corte 4994 — iteraciones 4990–4994 — consistencia de auditoría fallback
- 4990: campañas y tokens creados en fallback comparten la versión temporal de entidad con la auditoría; sin segunda lectura de reloj.
- 4991: altas de allowlist auditan la fecha de la entrada, no un reloj independiente.
- 4992: creación de campañas de propietario audita la versión de la campaña.
- 4993: regresiones de reloj regresivo y selección ampliada de campañas/tokens/allowlist, tres y dos pasadas respectivamente; go vet admin OK.
- 4994: auditoría y empaquetado acumulativo.
- Base aplicada 4801, próximo 4995. Global histórico 82%, restante 18%. PX5.3 general sigue abierto; ningún hito general cerrado. No ejecutar SQLite integral ni race general; usuario los corre localmente. No aplicar hasta cierre transversal.


## Corte 4998 — iteraciones 4995–4998 — paridad de mutaciones y allowlist
- 4995: siete mutaciones genericas fallback validan cancelacion/contexto nulo antes de actor y precondiciones, manteniendo las reglas de autorizacion. Nueva regresion TestAdmin4995ActorContextPrecedence.
- 4996: alta repetida de allowlist en fallback es no-op sin nueva auditoria, igual que SQLite INSERT OR IGNORE; preserva nota original. Nueva regresion TestAdmin4996AllowlistReplayParity.
- 4997: seleccion ampliada admin Campaign/Token/Allowlist/Policy/Context dos pasadas OK; go vet admin/httpapi/sqlite OK. Pruebas focales combinadas tres pasadas OK.
- 4998: auditoria y empaquetado acumulativo, verificacion de entradas y bytes. No se ejecutan SQLite integral ni race general.
- Base aplicada 4801, siguiente 4999. Avance historico 82%, pendiente 18%. PX5.3 general sigue abierto; ningun hito general cerrado. No aplicar hasta cierre transversal.

Proximo bloque: certificar paridad de permisos y transiciones SQLite/fallback; integrar con rutas HTTP y cierre general PX5.3.


## Corte 5003 — iteraciones 4999–5003
- 4999: DisableCampaign fallback alinea rechazo de replay deshabilitado con SQLite; sin nueva versión ni auditoría.
- 5000: DisableToken fallback alinea el mismo contrato.
- 5001: TestAdmin4999DisableReplayParity cubre ambos casos, tres pasadas OK.
- 5002: regresión histórica 4871 ajustada al contrato de transición; selección admin ampliada dos pasadas OK, matriz focal HTTP/SQLite/admin una pasada OK, go vet tres capas OK.
- 5003: entrega acumulativa con documentos de corte y auditoría.
- Base aplicada 4801. Próxima iteración 5004. No aplicar todavía: PX5.3 general no cerrado.
- Avance histórico 82%, pendiente 18%; faltan PX5.3 permisos/transiciones restantes, PX5.4 RPC real/recuperación, PX5.1 HTTP, PX6.1 EVM real, PX5.2 Flutter, PX1 aceptación, PX5.5 pruebas locales y 46 E2E externos.
- No ejecutar SQLite integral ni race general.


## Corte 5008 — iteraciones 5004–5008 — divergencia de política y preflight de deshabilitación
- 5004: se detectó una divergencia transversal: SQLite deshabilita en cascada tokens/campañas, mientras fallback rechaza revocar tokens verificados o con campañas activas. La propuesta de cascada fallback fue revertida al comprobar cuatro regresiones de seguridad; **la divergencia de política queda abierta y no se considera resuelta**.
- 5005: corrección productiva de precedencia de contexto nulo/cancelado en SQLiteReadAdminService.DisableCampaign, DisableCampaignKey4399 y DisableToken, antes de validar actor.
- 5006: nueva regresión TestAdmin5005DisableContextParity; tres pasadas de selección focal OK.
- 5007: selección ampliada Campaign/Token/Allowlist/Policy/Context dos pasadas OK; matriz transversal HTTP/SQLite/admin una pasada OK; go vet de las tres capas OK. SQLite integral y race general diferidas.
- 5008: auditoría y empaquetado acumulativo. Base aplicada 4801, siguiente 5009. Global histórico 82%, pendiente 18%. PX5.3 general no cerrado; ningún hito general cerrado. No aplicar todavía.

### Pendiente de diseño explícito
Resolver el contrato de revocación verificada y cascada en ambos adaptadores (seguridad, autoridad, auditoría, campañas de propietario), implementar una política única y certificarla por HTTP + SQLite + fallback antes de declarar cerrado PX5.3.

## Corte 5047 — iteraciones 5009–5011 — contrato HTTP de revocación
- 5009: la deshabilitación de tokens bloqueada por estado/autoridad (`admin.ErrInvalidCampaign`) ahora devuelve HTTP 409 `token_disable_state_conflict` tanto con clave de idempotencia como sin ella. Antes devolvía 400 genérico.
- 5010: matriz de errores HTTP ampliada; TestToken4855HTTPDisableErrorContractBothPaths aprobó 3 pasadas; selección focal HTTP 2 pasadas y administración 2 pasadas; go vet de ambas capas OK.
- 5011: auditoría y empaquetado acumulativo. Divergencia de política SQLite cascada vs fallback bloqueo sigue ABIERTA. No declarar cerrado PX5.3 ni PX5.1. No aplicar todavía.
- Avance histórico 82%, pendiente 18%; SQLite integral y race general diferidas para el usuario.
- Próxima tarea: diseñar y certificar política explícita y segura de revocación, con distinción entre autoridad verificada, campañas dependientes y revocación administrativa, integrando HTTP, SQLite y fallback.

## Corte 5015 — iteraciones 5012–5015 — cascada fallback limitada por autoridad
- 5012: fallback DisableToken admite cascada de campañas ordinarias bajo mutex y registra dependent_campaigns_disabled; mantiene bloqueo de aprobaciones verificadas y campañas activas de propietario. La primera variante sin protección de propietario falló la regresión histórica 4749 y fue corregida antes de entrega.
- 5013: timestamp monotónico único para token, campañas dependientes y auditoría; preserva versiones con reloj retrocediendo.
- 5014: regresión TestAdmin5012TokenCascadeContract (cascada, aislamiento, auditoría, replay y protección de propietario), selección admin 3 pasadas, HTTP 2 pasadas, go vet tres capas OK.
- 5015: auditoría y empaquetado. Base aplicada 4801. PX5.3 general ABIERTO: falta política unificada de autoridad verificada entre SQLite/fallback y certificación HTTP + SQLite + fallback. No ejecutar SQLite integral ni race general; usuario los corre localmente. Avance histórico 82%, pendiente 18%. No aplicar todavía.


## Actualización corte 5018 (iteraciones 5016–5018)
Base aplicada 4801; ZIP acumulativo 4802–5018; próxima iteración 5019.
Corrección productiva: precisión RFC3339Nano en auditoría de deshabilitación con cascada fallback. Regresión de igualdad exacta de versión token/auditoría; pruebas focales y go vet aprobados.
Pendiente prioritario: resolver revocación de tokens con autoridad verificada sin debilitar contratos SQLite/fallback, campañas owner, HTTP e idempotencia. PX5.3 general abierto.
Global histórico 82%, restante 18%. No ejecutar SQLite integral ni race general (usuario las ejecutará). No aplicar hasta cierre general. Mantener los tres documentos de continuidad y auditoría en cada ZIP.

## Corte 5047 — estado verificable
- 5019–5021: replay durable de deshabilitación de token ahora exige auditoría original presente con actor, target y versión temporal exactos; regresiones de auditoría ausente y alterada aprobadas.
- 5022: empaquetado acumulativo y auditoría estática. SQLite integral y race general diferidas para ejecución local del usuario.
- Base aplicada 4801; incremental 4802–5047; siguiente 5023. No aplicar aún: PX5.3/PX5.4 requieren certificación transversal.
- Avance histórico 82%, pendiente 18%; ningún hito general cerrado. Pendientes: PX5.3 política de autoridad verificada SQLite/fallback; PX5.1 HTTP/permisos; PX5.4 RPC/recuperación; PX6.1 EVM; PX5.2 Wallet Flutter; PX1 aceptación; PX5.5 pruebas locales; 46 E2E externos.


## Corte 5047 — iteraciones 5023–5029 — evidencia de auditoría de revocación
- 5023: replay SQLite valida formato canónico y contador no negativo del detalle de cascada en auditoría original; cinco casos de corrupción cubiertos.
- 5024: replay SQLite rechaza evidencia duplicada con misma acción, actor, token y fecha; nueva regresión.
- 5029: pruebas focales TestTokenDisable(5020|5021|5023|5024|4187) tres pasadas OK; go vet SQLite OK; ZIP acumulativo e integridad verificados.
- No ejecutar SQLite integral ni race general. Base aplicada 4801; próximo 5030. Global histórico 82%, restante 18%; PX5.4 y PX5.3 generales abiertos.
- Pendientes para cierre general: PX5.4 autoridad RPC, recuperación multiproceso y durabilidad; PX5.3 paridad de revocación verificada SQLite/fallback; PX5.1 permisos y HTTP; PX6.1 finality/reorg; PX5.2 Wallet Flutter; PX1 aceptación; PX5.5 integrales locales; 46 E2E externos.


## Corte 5047 — 5026–5029
- Replay idempotente SQLite exige coincidencia exacta del conteo auditado con las campañas deshabilitadas que conservan la versión original de cascada.
- Regresiones: auditoría inflada, disminuida y campaña con versión alterada. Tres pasadas focales OK; go vet SQLite OK.
- Base aplicada 4801; incremental acumulativo 4802–5047; siguiente iteración 5030.
- Sin cierre de hitos generales: PX5.4 RPC real/recuperación, PX5.3 paridad fallback, PX5.1 HTTP/permisos, PX5.2 Wallet, PX6.1 finality, PX1 aceptación, PX5.5 integrales locales y 46 E2E externos. Avance histórico 82%, pendiente 18%. No aplicar todavía.


## Actualización 5030–5033
Se corrigió la revocación owner de campañas con token inactivo en SQLite, tanto keyed como non-keyed, sin relajar la comprobación de propiedad. El contrato HTTP de replay superado es 409. Se reforzó la validación del receipt de revocación token frente a datos corruptos. Nuevas regresiones y selecciones focales SQLite/admin/HTTP dos pasadas OK; go vet OK. No se ejecutaron SQLite integral ni race general. Base aplicada 4801; no aplicar hasta cierre funcional general. Pendientes: PX5.3 autoridad verificada SQLite/fallback, PX5.1 contratos/permisos, PX5.4 RPC/recuperación, PX6.1 finality/reorg, PX5.2 Flutter, PX1 aceptación, PX5.5 pruebas locales y 46 E2E externos. Histórico 82% global, 18% pendiente.


## Corte 5037 — iteraciones 5048–5037
- 5048: unificacion de calculo de version monotónica entre revocación SQLite keyed y unkeyed; se reutiliza monotonicTokenCascadeDisable4506, incluida comprobacion de errores de cierre del cursor. Primer intento de compilacion detectó importación time omitida, corregida.
- 5035: selección HTTP ampliada detectó fixture histórico CSV con token +native inválido. Se mantiene la validación productiva y se corrige únicamente el fixture; la prueba sigue comprobando neutralización de fórmulas en nombre =cmd.
- 5036: SQLite focal tres pasadas OK, HTTP focal dos pasadas OK, administración focal una pasada OK, go vet SQLite/admin/httpapi OK.
- 5037: ZIP acumulativo y continuidad, sin SQLite integral ni race general.
- Base aplicada 4801, siguiente 5038. Avance global histórico 82%, restante 18%. No se declara cerrado PX5.3 ni PX5.4. No aplicar hasta cierre transversal.
- Pendientes: PX5.3 revocación verificada SQLite/fallback; PX5.1 contratos HTTP/permisos; PX5.4 RPC real/recuperación multiproceso/durabilidad; PX6.1 finality/reorg; PX5.2 Flutter; PX1 aceptación; PX5.5 pruebas locales; 46 E2E externos.


## Corte 5044 — iteraciones 5041–5044
- 5038: protección productiva de replay durable: las campañas con versión de cascada original deben tener fecha de creación canónica y no posterior a la revocación; evita evidencia creada retroactivamente.
- 5039: regresiones de fecha de creación futura y malformada; pruebas focales de integridad y deshabilitación dos pasadas OK, selección focal SQLite ampliada dos pasadas OK, go vet SQLite OK.
- 5040: actualización de auditoría, continuidad y ZIP acumulativo verificado.
- Base aplicada 4801, incremental acumulativo 4802–5044; próxima 5041. Avance histórico 82%, pendiente 18%; ningún hito general cerrado. No aplicar todavía.
- PX5.3: paridad de revocación verificada SQLite/fallback y owner; PX5.1: autorización y HTTP; PX5.4: autoridad RPC y durabilidad multiproceso; PX6.1: EVM finality/reorg; PX5.2: Wallet Flutter; PX1: aceptación; PX5.5: SQLite integral/race diferidas al usuario; 46 E2E externos.
- No ejecutar pruebas integrales ni race general. Mantener tres documentos del corte y auditoría en el ZIP.


## Corte 5044 — continuidad efectiva
- 5041: SQLite valida cronología de creación del token frente al comprobante durable; dos casos de regresión.
- 5042–5043: se conciliaron tres pruebas históricas de revocación owner con el contrato productivo 5031–5033: el propietario legítimo puede deshabilitar campaña de token inactivo, sin transferir autoridad. Selección SQLite focal ampliada dos pasadas OK; admin focal OK; go vet SQLite/admin/HTTP OK.
- 5044: ZIP acumulativo completo desde 4802. Base aplicada 4801, siguiente 5045. No aplicar todavía.
- Pendientes generales: PX5.3 paridad revocación verificada SQLite/fallback; PX5.1 permisos HTTP; PX5.4 RPC real/durabilidad; PX6.1 finality/reorg; PX5.2 Wallet Flutter; PX1 aceptación; PX5.5 SQLite integral/race local diferidas; 46 E2E externos. Global histórico 82%, restante 18%.


## Corte 5047 — iteraciones 5045–5047
- 5045: se propaga el error de cierre del cursor al verificar las versiones de campañas en replay idempotente SQLite; no se certifica una lectura incompleta.
- 5046: el replay valida cronologia canonica `created_at <= updated_at` para todas las campanas dependientes deshabilitadas, incluidas las anteriores a la cascada. Nueva regresion `TestTokenDisable5046PriorDisabledCampaignChronology` con tres mutaciones.
- 5047: regresion nueva tres pasadas OK; seleccion SQLite ampliada dos pasadas OK; seleccion admin focal OK; go vet SQLite/admin/httpapi OK. Sin SQLite integral ni race general.
- Base aplicada 4801; incremental acumulativo 4802-5047. Avance historico 82%, pendiente 18%. No se cierra hito general ni se recomienda aplicar aun.
- Proximo foco: politica de revocacion verificada SQLite/fallback, autorizacion HTTP y autoridad RPC; evitar prolongar solo endurecimiento de recibos.
