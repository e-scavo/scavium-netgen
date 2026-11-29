# SCAVIUM Faucet - Implementacion 26 - PROMPT MAESTRO Corte 4276

Continuar Implementacion 26 PhaseX del repo scavium-netgen. Base aplicada hasta 3974. Incremental acumulativo NO APLICADO 3975-4276. Comenzar 4277.
Iterar internamente con implementaciones reales, pruebas focales, correcciones y auditoria antes de entregar ZIP incremental acumulativo relativo a 3974. No pedir aplicar hasta cierre funcional amplio.
Diferir suites SQLite integral y race general; usuario las ejecuta localmente. Informar hitos y porcentajes sin inventar certificaciones.
Corte 4276: ledger de modo administrativo SQLite+Admin+HTTP con CAS, replay, conflictos, stale y triggers de inmutabilidad; focal PASS x3; go vet PASS. Falta multiproceso y recuperacion postcommit.
Hitos pendientes: PX1.1-1.3 documental, PX5.1 API integral, PX5.2 Wallet real, PX5.3 roles/fallback, PX5.4 otras mutaciones, PX5.5 Wallet/certificacion, PX6.1 RPC/EVM, 46 E2E externos.
Avance historico 82% completo / 18% pendiente; PX5.5 5/5 focal, 0/5 integral.


## Corte 4279 - continuidad
Base aplicada 3974; incremental acumulativo 3975-4279 NO APLICADO. NO APLICAR TODAVIA.
4277: tres procesos mismo modo/clave, unico receipt/auditoria PASS x3.
4278: tres procesos modos conflictivos/clave compartida, unico receipt/auditoria PASS x3.
4279: go vet SQLite/Admin/HTTP PASS, regresiones focales combinadas PASS x2.
Siguiente 4280: reconciliacion postcommit, autorizacion y mutaciones restantes.
Global historico 82%/18%; PX5.5 5/5 focal, 0/5 integral. SQLite integral y race general diferidos.


## Corte 4282 - iteraciones 4280-4282
Base aplicada 3974; incremental acumulativo 3975-4282 NO APLICADO. NO APLICAR TODAVIA.
- 4280: regresion nueva de respuesta perdida despues del commit y reinicio SQLite; replay recuperado sin duplicar auditoria, invalidez de receipt antiguo aun tras restaurar mismo modo. PASS x2.
- 4281: correccion de AdminService para reconciliar el modo local tras conflicto de clave/stale, sin duplicar mutacion. Regresion nueva PASS x3 (primer escenario corregido para reproducir conflicto real).
- 4282: regresiones focales de modo SQLite/multiproceso PASS x2, suites Admin y HTTP PASS, go vet Admin/HTTP/SQLite PASS. ZIP acumulativo e integridad comprobados.
- Hito focal completado: recuperacion por replay despues de perder respuesta y reinicio; reconciliacion de modo local al perder por conflicto. No equivale a inyeccion completa de fallo de publicacion postcommit ni certificacion integral.
- Pendientes: PX1.1/PX1.2 aceptacion documental, PX1.3 snapshots, PX5.1 API integral, PX5.2 Wallet real, PX5.3 roles/paridad, PX5.4 mutaciones restantes y fallo de publicacion postcommit, PX5.5 Wallet/certificacion, PX6.1 RPC/EVM, 46 E2E externos.
- Global historico 82% completo, 18% pendiente (sin recalcular). PX5.5 5/5 criterios focales y 0/5 certificados integralmente. SQLite integral y race general diferidos.
- Proxima iteracion 4283: inyeccion controlada de fallo de lectura postcommit y recuperacion de runtime, autorizacion HTTP del modo, otras mutaciones.


## Corte 4285 - iteraciones 4283-4285
Base aplicada 3974; incremental acumulativo 3975-4285 NO APLICADO. NO APLICAR TODAVIA.
- 4283: nueva prueba de fallo doble de lectura postcommit, con confirmacion persistente y recuperacion por replay sin duplicar auditoria; PASS x3.
- 4284: nueva prueba de fallo transitorio de lectura durante conflicto y reconciliacion al segundo intento; PASS x3.
- 4285: suites Admin y HTTP PASS, go vet Admin/HTTP/SQLite PASS. Integridad de ZIP comprobada.
- Alcance: pruebas de inyeccion de fallo, no nueva funcionalidad de produccion; no declarar PX5.4 cerrado. Falta cobertura de fallo persistente de publicacion y otras mutaciones.
- Pendientes: PX1.1/PX1.2 aceptacion documental, PX1.3 snapshots, PX5.1 API integral, PX5.2 Wallet real, PX5.3 roles/paridad, PX5.4 otras mutaciones y fallo persistente de publicacion postcommit, PX5.5 Wallet/certificacion, PX6.1 RPC/EVM, 46 E2E externos.
- Global historico 82% completo, 18% pendiente (sin recalcular). PX5.5 5/5 criterios focales y 0/5 certificados integralmente. SQLite integral y race general diferidos.
- Proxima iteracion 4286: fallo persistente de reconciliacion y revision de otras mutaciones administrativas.


## Corte 4288 — Iteraciones 4286–4288

Se incorpora clasificación explícita ErrModeReconciliationRequired para fallos de lectura posteriores a una transición de modo confirmada o conflictiva. HTTP devuelve 503 mode_reconciliation_required, preservando la clave para un reintento seguro. Pruebas focales 4286–4287 PASS x3; suites Admin/HTTP PASS y go vet Admin/HTTP PASS. SQLite integral y race general diferidas para validación local. No aplicar todavía.


### Corte 4290 — validación de claves en invitaciones y allowlist

- Iter4289: las mutaciones de invitaciones y allowlist ahora utilizan claimControlKey4247, validación común de Idempotency-Key. Se rechazan espacios internos, comas, controles, no ASCII, valores mayores a 128 bytes y encabezados múltiples.
- Iter4290: regresión TestAdminKey4289InvitationAndAllowlistRejectAmbiguousKeys PASS x2; suites HTTP/Admin PASS; go vet HTTP/Admin PASS. Una primera compilación falló por referencias de variable introducidas durante el cambio y fue corregida antes de estas verificaciones.
- La mejora es funcional y acotada; no implica cierre integral PX5.4. No se ejecutaron SQLite integral ni race general, por acuerdo.
- Pendientes: PX1.1–1.3 aceptación/snapshots, PX5.1 certificación API, PX5.2 Wallet real, PX5.3 roles/paridad, PX5.4 mutaciones administrativas restantes y publicación runtime, PX5.5 Wallet/certificación, PX6.1 RPC/EVM, 46 E2E externos.
- Global histórico 82% completado, 18% pendiente. PX5.5: 5/5 criterios focales y 0/5 certificados integralmente.
- Próxima iteración 4291: revisar uniformidad de validación y garantías durables de otras mutaciones, priorizando cierres funcionales. No aplicar todavía.


### Corte 4293 — uniformidad de validación administrativa

- Iter4291: blocklist POST/DELETE y token update/disable adoptan claimControlKey4247 para validación uniforme de Idempotency-Key; se rechazan claves con espacios internos, controles, comas, bytes no ASCII, longitud mayor a 128 y encabezados múltiples. Se conserva el comportamiento legacy sin clave y la selección de adaptadores persistentes.
- Iter4292: regresión TestAdminKey4291BlocklistRejectAmbiguousKeys PASS x3, incluidos encabezados duplicados. Suites completas de paquetes HTTP y Admin PASS, go vet HTTP/Admin PASS.
- Iter4293: auditoría y continuidad acumulativa, empaquetado con integridad ZIP. No se ejecutaron SQLite integral ni race general, diferidas por acuerdo.
- Este bloque de uniformidad de claves es parcial: faltan revisar durabilidad, reconciliación y publicación del runtime de otras mutaciones.
- Pendientes: PX1.1–1.3 aceptaciones/snapshots; PX5.1 certificación API; PX5.2 Wallet real; PX5.3 roles/paridad; PX5.4 mutaciones y publicación; PX5.5 Wallet/certificación; PX6.1 RPC/EVM; 46 E2E externos.
- Global histórico 82% completado, 18% pendiente. PX5.5: 5/5 criterios focales y 0/5 certificados integralmente. No aplicar todavía.
- Próxima iteración 4294: revisar persistencia y reconciliación de mutaciones administrativas adicionales.


### Corte 4296 — validación duradera de claves en creación de tokens

- Iter4294: POST /api/v1/admin/tokens deja de utilizar una comprobación permisiva de Idempotency-Key y adopta claimControlKey4247, como actualización/deshabilitación. Se rechazan comas, espacios internos, controles, no ASCII y longitud superior a 128 bytes antes de mutar.
- Iter4295: regresiones con SQLite real TestTokenCreate4294RejectsAmbiguousIdempotencyKeys y TestTokenCreate4295RejectsDuplicateKeys PASS x3; suites HTTP/Admin PASS; go vet HTTP/Admin PASS. Se restauró la caché Go offline antes de ejecutar pruebas.
- Iter4296: actualización de auditoría estática, documentos de continuidad y ZIP acumulativo sobre base aplicada 3974.
- Hito parcial: validación consistente de claves para creación, actualización y deshabilitación de tokens. No certifica recuperación postcommit de todas las mutaciones.
- SQLite integral y race general diferidas para pruebas locales del usuario.
- Pendientes: PX1.1–1.3 aceptaciones/snapshots; PX5.1 certificación API; PX5.2 Wallet real; PX5.3 roles/paridad; PX5.4 mutaciones y publicación runtime; PX5.5 Wallet/certificación; PX6.1 RPC/EVM; 46 E2E externos.
- Avance global histórico 82% completado, 18% pendiente; PX5.5 5/5 criterios focales y 0/5 certificados integralmente. No aplicar todavía.
- Próxima iteración 4297: garantías de persistencia y recuperación de mutaciones administrativas adicionales.


## Corte 4299 (iteraciones 4297-4299)

- Base aplicada 3974; incremental acumulativo 3975-4299. No aplicar todavia.
- Iter4297: `enable-verified` y `token-registrations/{id}/review` rechazan Idempotency-Key valido con HTTP 503 hasta disponer de ledger durable; clave invalida/duplicada: HTTP 400. Operaciones sin clave mantienen compatibilidad.
- Iter4298: regresion de precedencia 404/405; pruebas focales PASS x3; suites HTTP/Admin PASS; go vet HTTP/Admin PASS.
- Iter4299: empaquetado, auditoria y continuidad. SQLite integral y race general diferidas para usuario.
- PX5.4 abierto: ledger durable para estas dos mutaciones y revision de otras operaciones, fallos post-commit y runtime. Global historico 82%, pendiente 18%. PX5.5 5/5 focal, 0/5 integral.


## Corte 4301 — Iteraciones 4300–4301
- Iter4300: regresión SQLite de rollback de rechazo de registro cuando falla auditoría; después del fallo, el estado continúa pendiente; reintento exitoso y auditoría única; revisión repetida rechazada. PASS x3.
- Iter4301: go vet SQLite PASS; suites Admin y HTTP PASS.
- Hallazgo: ReviewTokenRegistrationAtomic ya transacciona decisión y auditoría, pero no posee ledger persistente para Idempotency-Key. No declarar PX5.4 cerrado.
- Pendiente prioritario: ledger transaccional de revisión de registros, incluyendo recuperación postcommit y concurrencia; luego activación verificada.
- Se difieren SQLite integral y race general para validación local.
- Avance histórico estimado 82%; restante 18%; PX5.5 evidencia focal 5/5, certificación integral 0/5.
- Base aplicada 3974. Incremental acumulativo 3975–4301. No aplicar todavía.


## Corte 4304 — Iteraciones 4302–4304
- Iter4302: nueva regresión SQLite de aprobación con fallo de auditoría. Verifica rollback de token habilitado, decisión y auditoría; reintento posterior exitoso y ausencia de duplicados. PASS x3.
- Iter4303: el escenario de colisión inicial demostró que CreateTokenRegistration ya bloquea dos solicitudes pendientes del mismo token. Se corrigió el test para comprobar esa precondición. PASS x3.
- Iter4304: go vet SQLite PASS. No se modificó código de producción; el ledger transaccional de decisiones continúa pendiente.
- Pendiente prioritario: idempotencia durable de ReviewTokenRegistrationAtomic (decisión, token opcional, auditoría y receipt en una transacción), integración Admin/HTTP, replay postcommit y multiproceso; después activación verificada.
- SQLite integral y race general diferidas para ejecución local.
- Avance histórico estimado 82%; restante 18%; PX5.5 evidencia focal 5/5, certificación integral 0/5.
- Base aplicada 3974. Incremental acumulativo 3975–4304. No aplicar todavía.


## Corte 4308 — Iteraciones 4305–4308
- Iter4305: migration 057 + ledger SQLite de revisión de registros. Decisión, token opcional, auditoría y receipt en una transacción. Replay igual, conflicto de clave, inmutabilidad. Regresión PASS x3.
- Iter4306: integración keyed AdminService y HTTP, rechazo seguro de adaptador no compatible; suite HTTP inicial detectó regresión de precedencia, corregida. Admin/HTTP PASS.
- Iter4307: aprobación con auditoría fallida revierte token, decisión y receipt; reintento y replay crean una sola auditoría/token/receipt. PASS x3. go vet SQLite/Admin/HTTP PASS.
- Iter4308: empaquetado acumulativo, revisión de documentos y ZIP.
- Pendiente PX5.4: validar concurrencia multiproceso keyed review, recuperación después de pérdida de respuesta HTTP, reconciliación de cache de auditoría, ledger de activación verificada, otras mutaciones.
- SQLite integral y race general diferidas para ejecución local. Avance histórico estimado 82%, restante 18%; PX5.5 evidencia focal 5/5, certificación 0/5.
- Base aplicada 3974, incremental acumulativo 3975–4308. No aplicar todavía.


## Corte 4311 — Iteraciones 4309–4311
- Iter4309: regresión de pérdida de respuesta de revisión keyed: replay idéntico, conflicto de decisión y conteos de receipt/auditoría/token. PASS x2.
- Iter4310: regresión de fallo de inserción de receipt: rollback de decisión y auditoría, recuperación posterior. PASS x2.
- Iter4311: regresiones combinadas 4305/4307/4309/4310 PASS x3; go vet SQLite PASS; empaquetado acumulativo.
- Pendiente PX5.4: concurrencia multiproceso keyed review, recuperación HTTP real, ledger activación verificada, otras mutaciones.
- Suites SQLite integral y race general diferidas para ejecución local. Avance histórico estimado 82%, restante 18%; PX5.5 evidencia focal 5/5, certificación 0/5.
- Base aplicada 3974, incremental acumulativo 3975–4311. No aplicar todavía.


## Corte 4314 — Iteraciones 4312–4314
- Iter4312: prueba real de tres procesos independientes, misma clave y decisión de rechazo; exactamente un receipt, una auditoría, cero tokens. PASS x2.
- Iter4313: tres procesos independientes, decisiones contrapuestas aprobar/rechazar con misma clave; una decisión y un receipt; conteo de tokens consistente con decisión ganadora. PASS x2.
- Iter4314: regresiones SQLite focales 4309/4310/4312/4313 PASS x3; go vet SQLite PASS; empaquetado acumulativo y auditoría actualizada.
- Hito focal cerrado: concurrencia multiproceso keyed review. No se modificó código de producción en este corte.
- PX5.4 pendiente: integración HTTP de recuperación de respuesta perdida, ledger de activación verificada, revisión de otras mutaciones.
- SQLite integral y race general diferidas para ejecución local. Avance histórico estimado 82%, restante 18%; PX5.5 evidencia focal 5/5, certificación 0/5.
- Base aplicada 3974, incremental acumulativo 3975–4314. No aplicar todavía.


## Corte 4317 — iteraciones 4315–4317
- Iter4315: corregida clasificación HTTP para fallo no concluyente en revisión administrativa keyed: 503 registration_review_retry_required en lugar de 400, indicando reintento con la misma Idempotency-Key. Regresión focal PASS x2.
- Iter4316: suites completas de paquetes HTTP y Admin PASS; go vet de ambos paquetes PASS.
- Iter4317: auditoría y empaquetado incremental acumulativo desde la base aplicada 3974, sin reemplazar los resultados históricos.
- Hito focal cerrado: respuesta HTTP segura para resultado incierto de revisión de registros. Ledger de activación verificada continúa pendiente.
- SQLite integral y race general diferidas para ejecución local. Avance histórico estimado 82%, restante 18%; PX5.5 evidencia focal 5/5, certificación 0/5.
- Base aplicada 3974, incremental acumulativo 3975–4317. No aplicar todavía.


## Corte 4320 — iteraciones 4318–4320
- Iter4318: regresión SQLite real para activación verificada de token: trigger de fallo de auditoría, rollback de enabled y reintento con exactamente una auditoría. PASS x3.
- Iter4319: regresión equivalente para activación verificada de campaña, rollback y reintento. PASS x3.
- Iter4320: go vet SQLite PASS; empaquetado acumulativo sobre 3975–4317 y verificación de integridad.
- Hito focal cerrado: atomicidad de token y campaña ante fallo de auditoría. No se implementó aún el ledger keyed de activación verificada ni la recuperación de respuestas perdidas.
- SQLite integral y race general diferidas para ejecución local. Avance histórico estimado 82%, restante 18%; PX5.5 evidencia focal 5/5, certificación 0/5.
- Base aplicada 3974, incremental acumulativo 3975–4320. No aplicar todavía.


## Corte 4323 — iteraciones 4321–4323
- Iter4321: regresión SQLite para activación de token sin clave: segundo intento rechazado, auditoría única; PASS x2.
- Iter4322: regresión equivalente para campaña, auditoría única; PASS x2.
- Iter4323: empaquetado y auditoría del acumulativo; este corte NO implementa todavía ledger keyed ni recuperación de respuesta perdida para activación verificada.
- Pendientes PX5.4: receipt atómico de activación verificada con validación de autoridad RPC en cada transición, integración HTTP/Admin, concurrencia multiproceso y recuperación tras respuesta perdida.
- SQLite integral y race general diferidas. Avance histórico estimado 82%, restante 18%; PX5.5 evidencia focal 5/5, certificación 0/5.
- Base aplicada 3974, incremental acumulativo 3975–4323. No aplicar todavía.


## Corte 4327 — iteraciones 4324–4327
- Iter4324: cambio de producción en AdminService: bloqueo reservedMu antes de GetCampaign, evitando refresh de tokens reservados entre consulta y activación; regresión concurrente PASS x3.
- Iter4325: rechazo explícito de contextos nil en EnableVerifiedToken/EnableVerifiedCampaign, evitando panic; regresión PASS x3.
- Iter4326: cancelación durante lookup libera ambos bloqueos y evita activar; tres regresiones PASS x5.
- Iter4327: suites completas Admin y HTTP PASS, go vet Admin/HTTP PASS; ZIP acumulativo e integridad comprobados.
- Hito focal cerrado: consistencia de políticas de autoridad y tokens reservados durante lookup, verificación y commit de activación.
- PX5.4 general sigue ABIERTO: falta ledger keyed de activación verificada (token y campaña), recuperación postcommit, concurrencia multiproceso y revisión de mutaciones restantes. No confundir rechazo de segundo intento sin clave con replay keyed.
- SQLite integral y race general diferidas para ejecución local. Avance histórico 82%, pendiente 18%; PX5.5 evidencia focal 5/5, certificación integral 0/5.
- Base aplicada 3974, incremental acumulativo 3975–4327. No aplicar todavía.


## Corte 4329 — iteraciones 4328–4329
- Iter4328: correccion de produccion HTTP en activacion verificada de campanas: rechaza Idempotency-Key cuando no hay receipt persistente, sin ejecutar activacion; 503 admin_idempotency_unavailable. Conserva prioridad 405, valida header invalido/duplicado con 400 y permite ruta legacy sin clave. TestAdmin4328CampaignVerifiedActivationFailsClosedForKeys PASS x3.
- Iter4329: suites completas HTTP y Admin PASS, go vet HTTP/Admin PASS; empaquetado acumulativo y validacion ZIP.
- Hito focal cerrado: no se prometen garantias de idempotencia inexistentes para activacion de campanas. El ledger transaccional keyed de activacion de token/campana sigue PENDIENTE y no debe declararse cerrado.
- PX5.4 abierto: ledger durable de activacion verificada, revalidacion de autoridad blockchain en replay, recuperacion postcommit, concurrencia multiproceso y otras mutaciones.
- SQLite integral y race general diferidas para usuario. Estimacion historica 82% global, 18% pendiente; PX5.5 5/5 focal y 0/5 integral.
- Base aplicada 3974, incremental acumulativo 3975–4329. No aplicar todavia.


## Corte 4336 — iteraciones 4330–4336
- Iter4330: migracion 058 admin_verified_activation_results (kind, request_key), recibos inmutables mediante triggers y wrappers SQLite RevalidateAndEnableTokenKey4330 / RevalidateAndEnableCampaignKey4330; receipt y grant/auditoria dentro de una transaccion. Revalidacion RPC incluso en replay.
- Iter4331: AdminService keyed y HTTP para activaciones verificadas token/campana, preservando rutas legacy sin clave y 503 para adapters no persistentes. Se corrigio regresion HTTP 4328 durante el ciclo.
- Iter4332: TestAuthority4332DurableKeyedTokenReplay, prueba SQLite real, replay y conflicto de actor, auditoria unica.
- Iter4333: TestAuthority4333DurableKeyedCampaignReplay, replay y conflicto, auditoria unica.
- Iter4334: TestAuthority4334ReceiptFailureRollsBackGrant, fallo inyectado en receipt revierte grant y audit, reintento seguro. HTTP keyed devuelve 409 para conflicto de clave, 503 retry_required para resultados inciertos.
- Iter4335: replay exige que token/campana permanezca habilitado; TestAuthority4335ReplayCannotResurrectDisabledToken.
- Iter4336: suites Admin/HTTP completas PASS; regresiones SQLite 4332-4335 PASS x3; go vet focal PASS; ZIP acumulativo e integridad comprobados.
- Hito funcional parcial: ledger durable de activacion verificada para tokens/campanas con revalidacion RPC, atomicidad y replay. No se certifica aun PX5.4: falta multiproceso, HTTP e2e real, politica/revocacion de autoridad en replay y otras mutaciones.
- Pruebas SQLite integral y race general diferidas para usuario. Estimacion historica 82% global, 18% pendiente. PX5.5 5/5 focal y 0/5 integral.
- Base aplicada 3974, incremental acumulativo 3975–4336. No aplicar todavia.


## Corte 4339 — iteraciones 4337–4339
- Iter4337: validacion de Idempotency-Key a nivel SQLite endurecida contra controles ASCII (NUL, TAB, CR, LF, DEL), espacios externos y longitud superior a 200; nueva regresion TestAuthority4337RejectControlCharacterKeys.
- Iter4338: TestAuthority4338ReplayRequiresFreshAuthority comprueba que la revocacion RPC impide replay y no duplica receipt/auditoria.
- Iter4339: regresiones SQLite TestAuthority433[2-8] PASS x3; go vet SQLite PASS; paquete acumulativo verificado.
- PX5.4 sigue abierto: faltan concurrencia multiproceso del ledger 058, HTTP E2E real, revocacion durante carreras y otras mutaciones.
- SQLite integral y race general diferidas para usuario. Estimacion historica 82% global, 18% pendiente. PX5.5 5/5 focal y 0/5 integral.
- Base aplicada 3974, incremental acumulativo 3975–4339. No aplicar todavia.


## Corte 4342 — iteraciones 4340–4342
- Iter4340: replay de campaña verificada ahora revalida dentro de la transaccion que el token siga habilitado y que la programacion permanezca valida. Evita reportar exito cuando el token se deshabilito tras la activacion original.
- Iter4341: TestAuthority4340CampaignReplayRejectsDisabledToken, recibo y auditoria sin duplicados. Regresiones focales TestAuthority433[2-8]|4340 PASS x2; Admin y HTTP completos PASS; go vet SQLite/Admin/HTTP PASS.
- Iter4342: empaquetado acumulativo con documentos de continuidad y auditoria.
- PX5.4 abierto: concurrencia multiproceso ledger 058, HTTP E2E, carreras revocacion, otras mutaciones. SQLite integral y race general diferidas para usuario. Estimacion historica 82% global, 18% pendiente. PX5.5 5/5 focal y 0/5 integral. Base aplicada 3974, acumulativo 3975–4342. No aplicar todavia.


## Corte 4345 — iteraciones 4343–4345
- Iter4343: prueba real de tres procesos Go independientes, conexiones SQLite separadas, misma clave de activacion de token, una sola auditoria y receipt. PASS x3.
- Iter4344: conflicto entre procesos por misma clave y actor diferente; receipt y auditoria originales inalterados. PASS x3.
- Iter4345: validacion focal, auditoria estatica y empaquetado acumulativo.
- PX5.4 abierto: multiproceso de campanas, HTTP E2E de ledger 058, carreras de revocacion, otras mutaciones. SQLite integral y race general diferidas para usuario. Estimacion historica 82% global, 18% pendiente. PX5.5 5/5 focal y 0/5 integral. Base aplicada 3974, acumulativo 3975–4345. No aplicar todavia.


## Corte 4348 — iteraciones 4346–4348
- Iter4346: tres procesos Go independientes compiten por activar una misma campana con clave persistente; una auditoria y un receipt. PASS x3.
- Iter4347: proceso separado con actor distinto no puede reutilizar receipt de campana; auditoria y receipt originales conservados. PASS x3. Primera compilacion de la prueba fallo por import sin uso, corregido antes de validacion final.
- Iter4348: go vet SQLite PASS, auditoria estatica y empaquetado acumulativo.
- Hito focal cerrado: concurrencia multiproceso del ledger 058 para token y campana. PX5.4 sigue abierto por HTTP E2E, carreras de revocacion y otras mutaciones. SQLite integral y race general diferidas para usuario. Estimacion historica 82% global, 18% pendiente. PX5.5 5/5 focal y 0/5 integral. Base aplicada 3974, acumulativo 3975–4348. No aplicar todavia.


## Corte 4351 — iteraciones 4349–4351
- Iter4349: pruebas HTTP de routing de ledger 058 para token/campana: clave estable, replay, conflicto 409 y resultado incierto 503. PASS x5.
- Iter4350: preflight HTTP de metodo y clave malformada/duplicada sin ejecutar mutacion, para token y campana. PASS x5. Suite Admin y HTTP PASS; go vet HTTP PASS.
- Iter4351: empaquetado y auditoria acumulativa. No se modifico codigo de produccion en este corte. Pendiente E2E HTTP con SQLite/RPC real, carreras de revocacion y otras mutaciones. SQLite integral y race general diferidas.
- Hito focal cerrado: contrato HTTP del ledger 058 bajo claves validas, invalidas, conflictos y error incierto. PX5.4 abierto. Base aplicada 3974, acumulativo 3975–4351. Avance historico 82%, pendiente 18%; PX5.5 5/5 focal y 0/5 integral. No aplicar todavia.


## Corte 4354 — iteraciones 4352–4354
- Iter4352: migracion 059 agrega verified_token_id a receipts de activacion; replay de campana exige la misma identidad de token cuya autoridad se valido. Los receipts previos sin vinculacion fallan de forma segura.
- Iter4353: regresion SQLite de binding de token, replay y unicidad de auditoria y receipt. Pruebas focales Authority4352/433x/434x PASS x3; go vet SQLite PASS.
- Iter4354: auditoria y empaquetado acumulativo; no se ejecutaron SQLite integral ni race general, diferidas a entorno local.
- Pendientes PX5.4: HTTP E2E SQLite/RPC, carreras de revocacion, otras mutaciones. PX1.1–PX1.3 aceptaciones/snapshots; PX5.1 API integral; PX5.2 Wallet real; PX5.3 SQLite/fallback/roles; PX5.5 Wallet/integral; PX6.1 RPC/EVM real; 46 E2E externos.
- Avance historico estimado 82%, pendiente 18%; PX5.5 5/5 focal y 0/5 integral. Base aplicada 3974, acumulativo 3975–4354. No aplicar todavia.


## Corte 4357 — iteraciones 4355–4357
- Iter4355: prueba SQLite de replay de campaña con RPC caído o propietario revocado: se rechaza la recuperación; receipt y auditoría originales permanecen únicos.
- Iter4356: prueba de reutilización de clave para una segunda campaña: conflicto y segunda campaña deshabilitada. Ambas PASS x5; go vet SQLite PASS.
- Iter4357: normalización de rutas de ZIP: entradas con y sin prefijo `scavium-netgen/` se consolidan en un único árbol con prefijo. Se conserva `store.go` actualizado de la rama sin prefijo y `authority_activation.go` actualizado de la rama con prefijo. Verificar sobre base aplicada 3974 antes de aplicar.
- No se ejecutan SQLite integral ni race general, diferidas a pruebas locales.
- Pendientes PX5.4: HTTP E2E SQLite/RPC, carreras de revocación en commit, otras mutaciones administrativas. Resto: PX1.1–PX1.3 aceptaciones/snapshots; PX5.1 API integral; PX5.2 Wallet real; PX5.3 SQLite/fallback/roles; PX5.5 Wallet/integral; PX6.1 RPC/EVM real; 46 E2E externos.
- Avance histórico estimado 82%, pendiente 18%. Base aplicada 3974. No aplicar todavía.


## Corte 4359 — iteraciones 4358–4359
- Iter4358: migracion 060 `campaign_snapshot_hash` en receipts inmutables de activacion; el replay de campañas comprueba la huella de identidad, token, presupuesto, propietario y programacion original. Los receipts antiguos sin huella fallan cerrados. Regresion `TestAuthority4358CampaignReplayRejectsChangedSchedule`.
- Iter4359: revalidacion focal `TestAuthority(43|42)` x2 PASS; suites Admin y HTTP PASS; go vet SQLite/Admin/HTTP PASS.
- ZIP acumulativo sobre 3974, exclusivamente rutas `scavium-netgen/`, sin duplicados. SQLite integral y race general diferidas para ejecucion local.
- Hito focal cerrado: vinculo de snapshot de campana en replay del ledger 058/059/060. PX5.4 aun pendiente: HTTP E2E SQLite/RPC, revocacion concurrente durante commit, otras mutaciones.
- Otros pendientes: PX1.1–PX1.3 aceptaciones y snapshots originales; PX5.1 API integral; PX5.2 Wallet real; PX5.3 SQLite/fallback/roles; PX5.5 Wallet/integral; PX6.1 RPC/EVM real; 46 E2E externos.
- Avance historico estimado 82%, pendiente 18%; no aplicar todavia.


## Corte 4362 — iteraciones 4360–4362
- Iter4360: replay de token y campana valida el snapshot del catalogo en la misma transaccion SQLite, evitando carreras entre RPC y lectura persistente. Regresiones nuevas TestAuthority4360TokenReplayRejectsChangedPayoutPolicy y TestAuthority4361CampaignReplayRejectsChangedTokenPolicy.
- Iter4361: las primeras regresiones detectaron que un cambio persistente previo al RPC no se podia identificar con el snapshot actual. Migracion 061 agrega token_snapshot_hash inmutable a receipts de token y campana; el replay exige coincidencia con la identidad y politica original. Receipts previos sin hash fallan cerrados.
- Iter4362: tests focales TestAuthority(43|42) -count=2 PASS, Admin/HTTP suites PASS, go vet SQLite/Admin/HTTP PASS. SQLite integral y race general diferidas.
- Hito focal cerrado: recibos de activacion vinculados a politica original de token, con rechazo de replays sobre politicas alteradas. Pendientes PX5.4: HTTP E2E SQLite/RPC, carreras revocacion/commit, otras mutaciones.
- Otros pendientes: PX1.1–PX1.3 aceptaciones y snapshots; PX5.1 API integral; PX5.2 Wallet real; PX5.3 SQLite/fallback/roles; PX5.5 Wallet/integral; PX6.1 RPC/EVM real; 46 E2E externos. Avance historico estimado 82%, pendiente 18%. No aplicar todavia.
- ZIP acumulativo desde base aplicada 3974, exclusivamente prefijo scavium-netgen/, sin duplicados.


## Corte 4365 — auditoria de reconstruccion del incremental
- Iteracion 4363: al reconstruir desde el ZIP 4362 sobre base Go, TestAdmin4349VerifiedActivationKeyHTTPRouting fallaba: token respondia 503 y campana ignoraba la clave.
- Correccion de produccion: AdminService conecta RevalidateAndEnableTokenKey4330 y RevalidateAndEnableCampaignKey4330 manteniendo bloqueos de autoridad y reservados; HTTP conecta las dos rutas, con 409 para conflicto y 503 para resultado incierto.
- Iteracion 4364: pruebas focales HTTP 4349/4350 PASS x2; paquetes completos admin/httpapi PASS; go vet admin/httpapi PASS.
- Iteracion 4365: paquete acumulativo normalizado; sin duplicados de rutas, un unico prefijo scavium-netgen/.
- No se ejecutaron SQLite integral ni race general, diferidas a validacion local.
- Pendientes PX5.4: HTTP E2E SQLite/RPC, carreras de revocacion, mutaciones administrativas restantes; otros hitos siguen pendientes como corte 4362.
- Avance historico conservador: global 82%, pendiente 18%; PX5.5 evidencia focal 5/5, certificacion integral 0/5. No aplicar aun.


## Corte 4368 — iteraciones 4366–4368
- Iteracion 4366: regresion SQLite de cancelacion previa a activacion de token con clave persistente; comprueba ausencia de grant, receipt y auditoria y reintento exitoso.
- Iteracion 4367: regresion equivalente para campana, manteniendo token habilitado; PASS x3 ambas pruebas.
- Iteracion 4368: verificacion del ZIP acumulativo, un unico prefijo scavium-netgen/ y ausencia de rutas duplicadas.
- Pruebas ejecutadas: go test ./cmd/scavium-faucet/internal/store/sqlite -run '^TestAuthority436[67]' -count=3 PASS; go test ./cmd/scavium-faucet/internal/httpapi ./cmd/scavium-faucet/internal/admin -count=1 PASS (arbol reconstruido del corte 4365).
- No se ejecutan SQLite integral ni race general por acuerdo.
- Hito focal: cancelacion antes del commit sin efectos persistentes y recuperacion posterior.
- Pendientes PX5.4: HTTP E2E SQLite/RPC, carreras de revocacion durante commit y otras mutaciones. Pendientes adicionales: PX1.1-PX1.3, PX5.1, PX5.2, PX5.3, PX5.5, PX6.1 y 46 escenarios externos.
- Porcentaje historico estimado 82% global, 18% pendiente; no aplicar aun.


## Corte 4371 — iteraciones 4369–4371 (29 noviembre 2026)

Base aplicada: 3974. Incremental acumulativo: 3975–4371. No aplicar todavía.

- Iteración 4369: nueva prueba `internal/httpapi/verified_activation_e2e_iter4369_test.go`, HTTP real con SQLite y RPC simulado; activación con clave, replay, reinicio de AdminService y no duplicación de auditoría.
- Iteración 4370: amplía E2E para revocación del owner y caída del RPC, ambos con respuesta HTTP 503 y revalidación obligatoria del replay. La respuesta 503 de resultado incierto se distingue de un 409 de conflicto de clave.
- Iteración 4371: pruebas focales y suites Admin/HTTP completas PASS; go vet Admin/HTTP PASS; verificación de empaquetado con un solo prefijo `scavium-netgen/`, sin rutas duplicadas.
- SQLite integral y race general siguen diferidas para ejecución local por el usuario. No se ejecutó RPC blockchain real ni Wallet real.
- Pendiente PX5.4: concurrencia de revocación durante commit y otros flujos administrativos HTTP E2E.
- Pendientes generales: PX1.1–PX1.3 aceptaciones/snapshots; PX5.1 certificación API; PX5.2 Wallet real; PX5.3 SQLite/fallback/roles; PX5.4 E2E y carreras; PX5.5 Wallet/integral; PX6.1 RPC/EVM finality/reorg; 46 E2E externos.
- Porcentaje global histórico estimado: 82% realizado / 18% pendiente; no se incrementa sin evidencia integral.


## Corte 4374 — iteraciones 4372–4374 (29 noviembre 2026)

Base aplicada 3974; incremental acumulativo 3975–4374. No aplicar todavía.

- Iteración 4372: amplía `verified_activation_e2e_iter4369_test.go` con `TestAdmin4372VerifiedActivationReplayAfterAdministrativeDisable`, cubriendo HTTP/AdminService/RPC simulado/SQLite. Activa token y campaña, desactiva campaña y token, reconstruye handler y comprueba que las claves originales no resucitan los recursos.
- Iteración 4373: valida auditorías: exactamente un éxito de activación por recurso y una desactivación por recurso, sin nuevos éxitos en replay. Regresiones focales PASS x2.
- Iteración 4374: empaquetado acumulativo y comprobación de integridad, un único prefijo y ausencia de nombres duplicados.
- Pendiente PX5.4: concurrencia entre revocación RPC y commit, HTTP E2E de otras mutaciones administrativas y validación de fallos transitorios.
- Pendientes generales: PX1.1–PX1.3 aceptaciones/snapshots; PX5.1 certificación API; PX5.2 Wallet real; PX5.3 SQLite/fallback/roles; PX5.4 E2E/carreras; PX5.5 Wallet/integral; PX6.1 RPC/EVM finality/reorg; 46 E2E externos.
- SQLite integral y race general diferidas para ejecución local. Avance global estimado: 82% completado / 18% pendiente.


## Corte 4377 — iteraciones 4375–4377 (29 noviembre 2026)

Base aplicada 3974; incremental acumulativo 3975–4377. No aplicar todavía.

- 4375: nueva regresion `TestAdmin4375AuthorityPolicyReplacementWaitsForKeyedActivation` en HTTP API. RPC bloqueado deterministamente; verifica que ConfigureAuthorityActivation(nil) no adelante el commit de token/campana en curso y que replays tras revocacion de politica no sean autorizados.
- 4376: `TestAdmin4376CancelledRPCDoesNotConsumeActivationKey`: cancelacion durante RPC no deja receipt de exito; mismo request key funciona tras restaurar RPC, con una sola auditoria de activacion.
- 4377: regresiones 4375/4376 PASS x5; suite Admin y HTTP PASS; go vet HTTP PASS. ZIP acumulativo validado sin nombres duplicados y con un unico prefijo scavium-netgen/.
- Limite de alcance: revocacion de politica del servicio, no revocacion on-chain posterior a snapshot RPC. Falta integrar confirmaciones/finality EVM y mutaciones administrativas HTTP restantes.
- Pendientes generales: PX1.1–PX1.3 aceptaciones/snapshots; PX5.1 certificacion API; PX5.2 Wallet real; PX5.3 SQLite/fallback/roles; PX5.4 E2E/carreras; PX5.5 Wallet/integral; PX6.1 RPC/EVM finality/reorg; 46 E2E externos.
- SQLite integral y race general diferidas para ejecucion local. Avance global estimado: 82% completado / 18% pendiente.


## Corte 4380 — iteraciones 4378–4380 (29 noviembre 2026)

Base aplicada 3974; incremental acumulativo 3975–4380. No aplicar todavia.

- 4378: nueva regresion `TestAdmin4378CancelledCampaignRPCDoesNotConsumeKey`: cancelacion determinista de RPC de campana tras activacion valida de token; reintento con la misma clave y replay exitosos, una sola auditoria de exito.
- 4379: regresiones 4375/4376/4378 PASS x3; suite completa Admin y HTTP PASS; go vet Admin/HTTP PASS. Se conserva la distincion entre revocacion de politica local y revocacion on-chain posterior a snapshot RPC.
- 4380: paquete acumulativo normalizado; integridad y unicidad de rutas comprobadas. Auditoria y tres documentos de continuidad actualizados.
- Pendientes generales: PX1.1–PX1.3 aceptaciones/snapshots; PX5.1 certificacion API; PX5.2 Wallet real; PX5.3 SQLite/fallback/roles; PX5.4 mutaciones administrativas HTTP E2E restantes y revocacion on-chain; PX5.5 Wallet/integral; PX6.1 RPC/EVM finality/reorg; 46 E2E externos.
- SQLite integral y race general diferidas para ejecucion local. Avance global estimado: 82% completado / 18% pendiente.


## Corte 4383 — iteraciones 4381–4383
- 4381: nuevo E2E HTTP concurrente con cuatro handlers AdminService independientes sobre SQLite, para token y campana; mismo Idempotency-Key, respuesta 200 o 503 recuperable, una sola auditoria exitosa por recurso.
- 4382: ejecucion focal go test ./cmd/scavium-faucet/internal/httpapi -run '^TestAdmin4381' -count=3 PASS; incluye reintentos tras concurrencia.
- 4383: validacion de empaquetado acumulativo, un unico prefijo scavium-netgen/, sin duplicados y una sola copia de store.go.
- SQLite integral y race general diferidas para ejecucion local.
- PX5.4 pendiente: revocacion on-chain posterior a evidencia RPC y finality, otros flujos administrativos E2E, integracion externa real.
- Hitos generales pendientes: PX1.1-PX1.3 aceptaciones/snapshots; PX5.1 API integral; PX5.2 Wallet real; PX5.3 SQLite/fallback y roles; PX5.5 Wallet/integral; PX6.1 RPC/EVM finality/reorg; 46 E2E externos.
- Avance historico estimado 82% global, 18% pendiente. No aplicar aun; base aplicada 3974.


## Corte 4386 — iteraciones 4384–4386
- 4384: TestAdmin4384VerifiedActivationSurvivesSQLiteReopen: activacion HTTP de token y campana, cierre real de SQLite, reapertura del archivo, reconstruccion de servicio/handler y replay de ambas claves; una auditoria exitosa por recurso. PASS -count=3.
- 4385: suites completas focales Admin y HTTP PASS; go vet de Admin y HTTP PASS. No se ejecutaron SQLite integral ni race general, diferidas a validacion local.
- 4386: consolidacion del ZIP acumulativo desde 3975, control de entradas, raiz unica y copia unica de store.go.
- PX5.4: falta RPC/EVM real con evidencia de finality/reorg y revocacion on-chain posterior a evidencia, y otros flujos administrativos HTTP E2E; no declarar cierre integral.
- Hitos pendientes: PX1.1-PX1.3 aceptaciones y snapshots; PX5.1 API integral; PX5.2 Wallet real; PX5.3 SQLite/fallback y roles; PX5.5 Wallet/integral; PX6.1 RPC/EVM; 46 E2E externos.
- Avance historico estimado 82% global, 18% pendiente. No aplicar aun; base aplicada 3974.


## Corte 4389 — iteraciones 4387–4389
- 4387: TestAdmin4387CampaignActivationKeyCannotChangeTargetAfterRestart: HTTP E2E SQLite/RPC simulado, reapertura de DB, conflicto 409 al reutilizar clave de campaña para otro destino, clave independiente habilita destino nuevo, auditorias unicas. PASS -count=5.
- 4388: TestAdmin4388TokenActivationKeyCannotChangeTargetAfterRestart: mismo contrato de idempotencia para dos tokens y reapertura SQLite. PASS -count=5.
- 4389: suites completas de Admin y HTTP PASS, go vet Admin/HTTP PASS. Empaquetado acumulativo, prefijo unico, rutas no duplicadas, store.go unico, integridad ZIP PASS.
- No hay cambios en codigo productivo: dos nuevas regresiones E2E HTTP en un archivo. No confundir RPC simulado con revocacion on-chain o finality.
- Pendientes: PX1.1-PX1.3 aceptaciones/snapshots; PX5.1 API integral; PX5.2 Wallet real; PX5.3 SQLite/fallback/roles; PX5.4 mutaciones HTTP adicionales y cadena real; PX5.5 Wallet/integral; PX6.1 RPC/EVM finality/reorg; 46 E2E externos. SQLite integral y race general diferidas a pruebas locales.
- Avance estimado historico: 82% global, 18% pendiente. No aplicar aun; base aplicada 3974.


## Corte 4392 — iteraciones 4390–4392
- 4390: TestAdmin4390RejectedHTTPAuthDoesNotConsumeVerifiedActivationKeys: HTTP E2E SQLite/RPC simulado; solicitudes sin credenciales y con token incorrecto no consumen clave, cierre/reapertura SQLite y activaciones validas con mismo key; auditorias de exito unicas. PASS.
- 4391: misma regresion amplia claves malformadas, espacios, control y cabeceras duplicadas. Descubierto defecto productivo: validAdminIdempotencyKey4270 aceptaba claves con espacios al inicio/final y las normalizaba. Corregido: rechazo estricto en vez de normalizacion silenciosa. Regresiones focales 4390/4349/4350 PASS -count=5.
- 4392: la suite HTTP completa encontro una prueba 4270 que esperaba normalizacion antigua. Actualizada para rechazar espacios y aceptar clave limpia; suites Admin/HTTP PASS, go vet Admin/HTTP PASS.
- ZIP acumulativo sobre base aplicada 3974, sin rutas duplicadas, prefijo unico scavium-netgen/, store.go unico, integridad verificada.
- Limites: RPC simulado, no evidencia on-chain/finality/reorg; SQLite integral y race general diferidas a pruebas locales.
- Pendientes: PX1.1-PX1.3 aceptaciones/snapshots; PX5.1 API integral; PX5.2 Wallet real; PX5.3 SQLite/fallback/roles; PX5.4 mutaciones HTTP adicionales y cadena real; PX5.5 Wallet/integral; PX6.1 RPC/EVM finality/reorg; 46 E2E externos.
- Avance estimado historico: 82% global, 18% pendiente. No aplicar aun; base aplicada 3974.


## Corte 4395 — iteraciones 4393–4395
- 4393: hallazgo en HTTP: PUT campaign y POST campaign/disable ignoraban Idempotency-Key sin ledger durable. Handler corregido para fallar cerrado (503 campaign_idempotency_unavailable), claves malformadas 400; solicitudes sin clave conservan compatibilidad. Nueva regresion TestAdmin4393CampaignMutationKeysFailClosed PASS -count=3.
- 4394: suites completas HTTP y Admin PASS (go test focal paquetes); no se ejecutaron SQLite integral ni race general.
- 4395: auditoria y continuidad acumulativas; ZIP con prefijo unico, rutas sin duplicados, store.go unico, integridad verificada.
- Limitacion funcional: ledger persistente para update/disable campaign sigue pendiente, por eso clave en esos endpoints responde 503; no confundir con enable-verified campaign, que si tiene ledger.
- Pendientes generales: PX1.1-PX1.3 aceptaciones y snapshots; PX5.1 API integral; PX5.2 Wallet real; PX5.3 SQLite/fallback/roles; PX5.4 ledger campaign update/disable y E2E administrativos adicionales; PX5.5 Wallet/integral; PX6.1 RPC/EVM real/finality/reorg; 46 E2E externos. SQLite integral y race general diferidas a pruebas locales.
- Avance estimado historico 82% global, 18% pendiente. No aplicar aun; base aplicada 3974.


## Corte 4398 - iteraciones 4396-4398
- 4396: regresion HTTP para update/disable de campanas con Idempotency-Key, JSON malformado y encabezados duplicados. Sin fallback desprotegido.
- 4397: pruebas focales TestAdmin(4393|4396) count=5 PASS; suites Admin y HTTP PASS; go vet Admin/HTTP PASS.
- 4398: consolidacion del ZIP acumulativo, verificacion de rutas y documentacion.
- Pendiente prioritario: ledger transaccional SQLite para update/disable de campanas, integracion AdminService y HTTP E2E; actualmente claves validas responden 503 (fail closed).
- SQLite integral y race general diferidas para ejecucion local.
- Avance global estimado historico 82%; 18% pendiente. PX5.4 aun abierto. No aplicar aun.


## Corte 4401 - iteraciones 4399-4401
- 4399: migracion 062 y ledger SQLite para disable de campanas con Idempotency-Key, receipt, audit y mutacion en una transaccion; replay sin duplicados y conflictos entre actores/recursos. Integracion AdminService y HTTP.
- 4400: pruebas de cancelacion y reintento; regresiones TestCampaign(4399|4400) count=5 PASS. Suites completas Admin/HTTP PASS. go vet SQLite/Admin/HTTP PASS.
- 4401: paquete acumulativo normalizado; auditoria y documentos de continuidad actualizados.
- Hito focal: disable keyed SQLite. Sigue pendiente ledger keyed para update de campanas, E2E HTTP completo de ambos flujos, pruebas de revocacion on-chain, paridad fallback, Wallet y aceptaciones externas.
- SQLite integral y race general diferidas para ejecucion local.
- Avance global estimado historico 82%; 18% pendiente. PX5.4 aun abierto. No aplicar aun.


## Corte 4404 - continuidad
Base aplicada 3974; incremental acumulativo 3975-4404. Iteraciones 4402-4404: migracion 063 y ledger de update keyed con fingerprint, transaccion audit+receipt, pruebas focales 4402/4403, correccion regresion HTTP 4396. Suites Admin/HTTP PASS, go vet SQLite/Admin/HTTP PASS. No se ejecuto SQLite integral ni race general (usuario las ejecutara localmente). Siguiente: HTTP E2E update/disable con reinicio y concurrencia; revisar conflicto multi-proceso, fallback/roles y finality RPC real. Hitos PX5.4 y PX5.5 aun abiertos. Global historico 82% completado/18% pendiente. No aplicar aun.


## Corte 4407
Continuidad: base aplicada 3974, incremental acumulativo 3975-4407. Nuevos tests HTTP E2E 4405/4406 para update y disable con cierre/reapertura SQLite, conflictos, no reactivacion tras disable. Suites Admin y HTTP PASS, vet PASS. SQLite integral y race general diferidos para usuario. Pendiente multiproceso, RPC/EVM real y Wallet. Avance historico estimado 82%; no aplicar todavia.
