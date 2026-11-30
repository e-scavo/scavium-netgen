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

## Corte 4408 - nueva base aplicada 4407
- Incremental nuevo 4408 en adelante, NO incluir 3975-4407 ya aplicado.
- Iter4408: prueba multiproceso de replay durable update/disable de campana; SQLite focal PASS x3; go vet SQLite PASS.
- Siguiente 4409: competencia de primeras escrituras entre procesos, conflictos de claves, paridad fallback/roles y RPC EVM. No ejecutar SQLite integral ni race general.
- Hitos PX5.4/PX5.5 abiertos. Global historico 82% completo / 18% pendiente. No aplicar aun salvo indicacion expresa.

## Corte 4410 - iteraciones 4409-4410, base aplicada 4407
- 4409: ampliada regresion multiproceso de campanas: replay de update obsoleto tras disable no puede reactivar; actor distinto no puede reaprovechar receipts update/disable. PASS -count=3.
- 4410: regresiones SQLite focales TestCampaign(4399|4400|4402|4403|4408) PASS -count=5; go vet SQLite PASS. ZIP acumulativo desde 4407 con prefijo unico y sin rutas repetidas.
- Pendiente explicito: carreras de primera escritura entre procesos, integracion de revocacion on-chain, PX5.1/PX5.2/PX5.3/PX5.4/PX5.5/PX6.1, PX1.1-1.3 y 46 E2E externos. SQLite integral y race general diferidas para usuario.
- Estimacion historica: global 82% completo, 18% pendiente; PX5.5 5/5 focal y 0/5 integral. No aplicar todavia.

## Corte 4413 - continuidad desde base aplicada 4407
- Incremental acumulativo 4408-4413; NO volver a incluir 3975-4407 aplicado.
- Iter4411: concurrencia de primeras escrituras multiproceso update/disable con barrera de salida; una sola auditoria y receipt por operacion.
- Iter4412: conflicto entre dos actores por primera escritura disable con clave compartida, comprobacion durable de ganador y rechazo del perdedor.
- Iter4413: pruebas focales TestCampaign(4408|4411|4412) -count=5 PASS; go vet SQLite PASS. No se ejecutaron SQLite integral ni race general.
- Siguiente: revocacion efectiva on-chain, paridad fallback/roles, otras mutaciones y E2E externos. PX5.4 abierto; global historico 82%, pendiente 18%. No aplicar todavia.

## Continuidad 4414-4416 (base aplicada 4407)
- 4414: prueba multiproceso de primera escritura `update` con dos actores y una clave; verifica propietario del recibo, replay del ganador, conflicto del perdedor y una sola auditoria.
- 4415: prueba de independencia de claves entre `update` y `disable`; prohibe reejecutar update obsoleto tras disable y comprueba estado, recibos y auditorias.
- 4416: validacion focal `TestCampaign(4408|4411|4412|4414|4415)` con `-count=5` OK. Suites SQLite integral y race general diferidas para el usuario.
- ZIP acumulativo desde la base aplicada 4407: `scavium-netgen-phaseX.impl26.iter4408-4416.zip`. No aplicar aun; seguir acumulando cierres.
- Estimacion conservadora global 82% / pendiente 18%; PX5.5 focal 5/5, integral 0/5. PX5.4 abierto: revocacion on-chain, demas mutaciones y aceptacion externa.

## Corte 4419 (acumulativo desde base aplicada 4407)
- Iter4417: test focal SQLite de rollback de update/disable con fallo de INSERT de auditoría; clave reutilizable después de revertir trigger.
- Iter4418: test focal SQLite de rollback de update/disable con fallo de INSERT de recibo; no persiste auditoría huérfana; reintento exitoso.
- Iter4419: test focal de cancelación previa de disable: sin cambio de estado ni consumo de clave; reintento posterior exitoso.
- Validación: pruebas TestCampaign(4408|4411|4412|4414|4415|4417|4418|4419), count=5 OK; go vet paquete SQLite OK. No se ejecutó suite SQLite integral ni race general.
- Estado: 82% global estimado, 18% pendiente. PX5.4 abierto: demás mutaciones administrativas, revocación on-chain y aceptación externa. PX5.5 focal 5/5, integral 0/5. No aplicar todavía.
- El siguiente ZIP debe contener acumulativamente todos los cambios desde 4407, con prefijo único scavium-netgen/ y sin rutas duplicadas.

## Continuidad Implementacion 26.4420-4423
Base aplicada: 4407. Incremental acumulativo: 4408-4423; no aplicar aun.
Nuevas regresiones focales: 4420 rechazo sin reserva de clave, 4421 conflicto entre campanas, 4422 claves invalidas sin efectos, 4423 replay de update obsoleto no revierte un update posterior.
Validacion: go test SQLite focal (4408,4411,4412,4414,4415,4417-4423) -count=5 OK; go vet SQLite OK. Suites SQLite integral y race general diferidas para usuario.
PX5.4 permanece abierto: otras mutaciones, revocacion on-chain, aceptacion externa. Estimacion global historica 82%, pendiente 18%; PX5.5 focal 5/5, integral 0/5. Proximo trabajo: ampliar garantias funcionales fuera de update/disable y validar flujos HTTP/admin.


## Corte 4426 — Iteraciones 4424–4426

- Corrección funcional en HTTP/admin para `POST /api/v1/admin/campaigns/{id}/disable` con Idempotency-Key: `404` para campaña inexistente y `409` para campaña existente deshabilitada sin recibo de la misma clave. Antes ambos casos se respondían como `503` de resultado incierto.
- El almacén SQLite diferencia `ErrNotFound` de `ErrCampaignAlreadyDisabled4424`; conserva recibos atómicos y auditoría única.
- Regresión focal HTTP: reintento con la misma clave, conflicto con clave nueva y reutilización de clave inicialmente fallida tras crear la campaña. Cinco repeticiones OK. Regresiones focales SQLite seleccionadas dos repeticiones OK.
- No se ejecutaron SQLite integral ni race general (diferidos a validación local). Base aplicada 4407, ZIP acumulativo 4408–4426. No aplicar todavía.
- Global estimado 82% (18% pendiente); PX5.5 5/5 focales, 0/5 integrales. PX5.4 abierto: demás mutaciones, revocación on-chain, aceptación externa.


## Corte 4430 — iteraciones 4427–4430 (base aplicada 4407)
- 4427: error tipificado ErrCampaignUpdateReplayStale4427 y mapeo HTTP 409 campaign_update_superseded para replay de update superado por otra mutacion. Se mantiene 503 para fallos de resultado incierto.
- 4428: regresion HTTP de update posterior, replay obsoleto y auditoria sin duplicados. PASS x5.
- 4429: regresion SQLite de error tipificado, persistencia y auditoria. PASS x5.
- 4430: regresiones focales HTTP y SQLite PASS x5; go vet de ambos paquetes PASS. SQLite integral y race general diferidas para usuario.
- ZIP acumulativo 4408–4430, base aplicada 4407; no aplicar aun. Global historico 82% completo, 18% pendiente. PX5.5 5/5 focal, 0/5 integral. PX5.4 abierto: revocacion on-chain, demas mutaciones y aceptacion externa.


## Corte 4434 — continuidad
- Base aplicada: 4407. Incremental acumulativo: 4408–4434. No aplicar todavía.
- 4431: error tipificado ErrCampaignDisableReplayStale4431 y HTTP 409 campaign_disable_superseded tras reactivación posterior.
- 4432: regresión SQLite: la clave antigua no deshabilita de nuevo, sin auditoría ni recibos duplicados.
- 4433: regresión HTTP de respuesta 409; reactivación simulada en persistencia, NO RPC real.
- 4434: focales SQLite/HTTP cinco repeticiones satisfactorias y go vet en ambos paquetes. Sin suites integrales ni race general.
- PX5.4 abierto: resto de mutaciones, revocación on-chain y aceptación externa. PX6.1 RPC/EVM real pendiente.
- Global estimado 82%; pendiente 18%. PX5.5 5/5 focales, 0/5 integrales.

### Continuidad Implementacion 26.4435-4437
- Base aplicada: 4407. Incremental acumulativo: 4408-4437. No aplicar aun.
- 4435: nuevo E2E HTTP/admin/SQLite: token enable-verified -> campaign enable-verified -> disable keyed -> reopen SQLite -> campaign enable-verified con clave nueva -> replay de disable antiguo devuelve 409; auditorias verificadas.
- 4436: intento de reactivacion con autoridad RPC incorrecta falla antes de recuperacion con autoridad correcta; persistencia sigue deshabilitada hasta verificacion satisfactoria. RPC simulado, no chain real.
- 4437: pruebas HTTP focales 4435,4433,4428,4424 PASS x5; go vet HTTP PASS; ZIP sin duplicados. Suites SQLite integral y race general diferidas para usuario.
- Global historico 82% y 18% pendiente. PX5.4 abierto: revocacion efectiva on-chain, otras mutaciones, aceptacion externa. PX5.5 5/5 focal y 0/5 integral. Otros pendientes PX1.1-PX1.3, PX5.1, PX5.2, PX5.3, PX6.1 y 46 E2E externos.


## Corte 4441 - continuidad desde base aplicada 4407
- Iter4438: error tipificado ErrVerifiedActivationReplayStale4438 para activaciones de campana o token revocadas, con HTTP 409 verified_activation_superseded en endpoints keyed. La clave antigua no reautoriza.
- Iter4439: regresion HTTP de reactivacion posterior a disable, conflicto de recibo obsoleto y rutas token/campana; pruebas con RPC simulado, no chain real.
- Iter4440: TestAdmin(4349|4369|4372|4435) -count=5 PASS; go vet HTTP y SQLite PASS. No SQLite integral ni race general.
- Iter4441: auditoria y empaquetado acumulativo; base aplicada 4407; ZIP 4408-4441.
- PX5.4 abierto: revocacion on-chain real, otras mutaciones, aceptacion externa. PX6.1 RPC/EVM real pendiente. Global historico 82% completado, 18% pendiente. PX5.5 5/5 focales, 0/5 integrales. No aplicar aun.

## Corte 4446 - continuidad desde base aplicada 4407
- Iter4442: TestAdmin4442TokenDisableVerifiedReactivationStaleReplay: token enable keyed, disable keyed, replay, stale enable HTTP 409, reapertura SQLite, RPC de autoridad equivocada rechazado, nueva verificacion con RPC simulado, stale disable HTTP 409 y auditoria exacta.
- Iter4443: TestAdmin4443CampaignActivationBlockedByRevokedToken: revocacion del token impide reactivar campana; la nueva verificacion del token permite reactivacion posterior sin duplicar auditorias.
- Iter4444: se incorporo reapertura de SQLite tras revocar token antes del intento de reactivacion de campana.
- Iter4445: TestAdmin(4442|4443|4435) -count=5 PASS; go vet HTTP y SQLite PASS. No SQLite integral, race general, Wallet real ni RPC/EVM real.
- Iter4446: documentacion de continuidad y ZIP acumulativo 4408-4446 desde base 4407. Solo los tres documentos de continuidad mas recientes.
- Estado: 82% global estimado, 18% pendiente. PX5.4 abierto: revocacion real on-chain, otras mutaciones, aceptacion externa. PX5.5 5/5 focales, 0/5 integrales. PX6.1 RPC/EVM real y 46 E2E externos pendientes. No aplicar aun.


## Corte 4449 - continuidad desde base aplicada 4407
- Iter4447: regresion HTTP/SQLite de update keyed -> disable keyed -> reapertura SQLite -> replay disable -> update antiguo 409. PASS x3.
- Iter4448: hallazgo funcional: update administrativo con clave podia reactivar token deshabilitado sin enable-verified. Corregido en store transaccional para actualizaciones keyed y legacy; HTTP 409 token_activation_verification_required. Regresion de clave no consumida y replay de disable PASS x3.
- Iter4449: regresiones focales seleccionadas HTTP x5 y go vet HTTP/SQLite PASS. Suites SQLite integral y race general diferidas.
- Hito focal: bloqueo de reactivacion de token revocado por ruta de edicion ordinaria. Falta certificar RPC/EVM real y Wallet real.
- Base aplicada 4407, ZIP acumulativo 4408-4449, no aplicar todavia. Global historico 82% completado, 18% pendiente. PX5.5 5/5 focal y 0/5 integral.
- Pendientes: PX1.1-PX1.3 aceptacion/snapshots; PX5.1 API integral; PX5.2 Wallet real; PX5.3 SQLite/fallback/roles; PX5.4 mutaciones restantes y revocacion on-chain; PX5.5 certificaciones; PX6.1 RPC/EVM finality/reorg; 46 E2E externos.
- Proximo: verificar rutas legacy de update y la autorizacion de reactivacion verificada, especialmente recuperacion con cambios de autoridad.


## Corte 4453 — continuación acumulativa desde 4407
- Iter4450: corregida clasificación HTTP de actualización de token deshabilitado: ErrAuthorityRevalidationRequired ahora produce 409 token_activation_verification_required tanto en update keyed como legacy.
- Iter4451: nueva regresión HTTP para ambas rutas; comprueba estado inalterado, cero auditorías y cero recibos consumidos. PASS x5.
- Iter4452: regresiones HTTP seleccionadas x5 y go vet HTTP/SQLite PASS. Sin suites integrales ni race general.
- Iter4453: documentación y ZIP acumulativo 4408–4453; base aplicada 4407. No recomendar aplicación aún.
- Avance estimado histórico 82% global, 18% pendiente; PX5.5 5/5 focal, 0/5 integral.
- Pendientes: PX1.1–PX1.3 aceptación/snapshots; PX5.1 API integral; PX5.2 Wallet real; PX5.3 SQLite/fallback/roles; PX5.4 mutaciones, revocación on-chain y aceptación externa; PX5.5 certificaciones; PX6.1 RPC/EVM finality/reorg; 46 E2E externos.
- Próxima tarea: estudiar bypass de reactivación en otras rutas administrativas, cambios de autoridad y revocación efectiva; evitar agregar solo tests redundantes.


## Continuidad Corte4458 — Impl26.4454–4458
Base aplicada: 4407. Incremental acumulativo: 4408–4458.
Hito focal: token disable HTTP distingue 404 para inexistente/ya deshabilitado; claves fallidas no se consumen; replay válido y conflicto por clave usada en otro token.
Validación: pruebas HTTP focales 5 repeticiones OK y go vet HTTP/SQLite OK. Suites integrales SQLite/race general diferidas para usuario.
Estimación global: 82% completo, 18% pendiente. PX5.4 abierto; PX5.5 5/5 focales, 0/5 integrales.
Próximo: mutaciones administrativas restantes, autoridad/revocación on-chain real, Wallet y aceptaciones externas. No recomendar aplicar todavía.

## Corte 4462 - continuacion acumulativa desde 4407
- Incremental entregado: 4408-4462. Base aplicada: 4407. No aplicar aun.
- Iteraciones 4459-4461: pruebas SQLite de atomicidad de disable token con cascada de campanas, auditoria y recibo; rollback ante triggers que fallan, recuperacion con la misma clave, rechazo de replay cuando una campana dependiente esta reactivada, y atomicidad de ruta sin clave.
- Iteracion 4462: cinco repeticiones de pruebas focales TestToken4459/4460/4461 correctas; go vet del paquete SQLite correcto. No se ejecutaron SQLite integral ni race general.
- Estado global estimado: 82% completo, 18% pendiente. PX5.5: 5/5 criterios focales y 0/5 certificaciones integrales.
- Pendientes: PX1.1-1.3 aceptaciones/snapshots; PX5.1 API integral; PX5.2 Wallet real; PX5.3 SQLite/fallback/roles; PX5.4 mutaciones restantes y revocacion on-chain; PX5.5 certificaciones; PX6.1 RPC/EVM real finality/reorg; 46 E2E externos.
- Siguiente objetivo: validacion de autoridad cambiante y rutas administrativas restantes; mantener tres documentos del ultimo corte solamente.


## Corte 4465 - iteraciones 4463-4465
- Base aplicada 4407; incremental acumulativo 4408-4465. No aplicar todavia.
- Iter4463: validacion de claves de idempotencia en SQLite para creacion y deshabilitacion de tokens; rechaza whitespace, comas, controles, no ASCII y >128 bytes.
- Iter4464: se extiende a actualizacion con clave, sin normalizacion silenciosa; regresion de ausencia de efectos secundarios y replay valido.
- Iter4465: pruebas focales seleccionadas SQLite PASS x5; go vet SQLite PASS. No se ejecutaron SQLite integral ni race general.
- Hito focal de paridad de claves HTTP/SQLite cubierto; PX5.4 abierto por otras mutaciones, revocacion on-chain y aceptacion externa.
- Global historico 82% completado, 18% pendiente; PX5.5 5/5 focal y 0/5 integral.
- Siguiente: cambios de autoridad y mutaciones administrativas restantes; pruebas reales Wallet/RPC y suites generales locales diferidas.


## Corte 4473 - iteraciones 4466-4468

- Base aplicada: 4407. Incremental acumulativo: 4408-4468; no aplicar aun.
- 4466: validacion estricta de request key para allowlist directa SQLite, evitando alias por trim y claves con caracteres de control o coma.
- 4467: regresion sin efectos laterales y replay valido.
- 4468: cinco repeticiones focales allowlist 4466/4234/4236/4240/4241 y go vet SQLite correctos.
- Pendientes: PX5.4 mutaciones restantes, autoridad/revocacion on-chain, aceptacion externa; PX1.1-1.3, PX5.1-5.3, PX5.5, PX6.1 y 46 E2E externos. SQLite integral y race general diferidos para usuario. Global estimado 82%, restante 18%; PX5.5 focal 5/5, integral 0/5.


### Impl26.4469-4473 - fronteras de idempotencia de mutaciones administrativas (focal)
Se elimina el trim silencioso de claves y se aplica validAdminTokenKey4463 a invitaciones, blocklist, runtime policy, claim control y owner campaign create/update CAS/disable. Regresiones directas SQLite cubren claves vacias, espacios, coma, controles y longitud excesiva; verifican ausencia de efectos y replays validos. Cinco repeticiones focales PASS. No se realizaron SQLite integral ni race general. PX5.4 abierto; no implica RPC real.

Base aplicada 4407. Incremental acumulativo 4408-4480. Global 82% estimado, 18% pendiente. PX5.5 focal 5/5, integral 0/5. No aplicar aun.


### Impl26.4474-4476 — fronteras de idempotencia modo y revisión de registros (focal)
Se aplica validAdminTokenKey4463 a AppendFaucetModeWithRequestKey y ReviewTokenRegistrationAtomicKey4305, antes de cualquier escritura. TestAdmin4474ModeAndReviewRejectAmbiguousKeys comprueba rechazo de claves vacías, con espacios, coma, controles y longitud excesiva; sin auditorías ni recibos, y conserva commit/replay válido. Regresiones focales modo/revisión x5 PASS y go vet SQLite PASS. No se ejecutaron SQLite integral ni race general. Base aplicada 4407, acumulativo 4408-4480. PX5.4 abierto; no certifica RPC real.


### Impl26.4477-4480 — validación uniforme de claves de autoridad y campañas (focal)
4477-4478: las activaciones verificadas de token/campaña conservan la clave vacía opcional, pero rechazan claves no vacías que no cumplan validAdminTokenKey4463 (espacios, coma, controles, no ASCII, >128). Regresión TestAuthority4477ActivationKeysMatchAdminBoundary comprueba rechazo y ausencia de recibos/auditoría.
4479-4480: DisableCampaignKey4399 y UpdateCampaignKey4402 adoptan la misma frontera; TestCampaign4479MutationKeysMatchAdminBoundary verifica ausencia de mutaciones, recibos y auditoría con claves inválidas. Regresiones focales seleccionadas x5 PASS y go vet SQLite PASS. No se corrieron suites integrales ni race general. Base aplicada 4407, acumulativo 4408-4480. PX5.4 abierto; no certifica RPC real. Global estimado 82%, restante 18%; PX5.5 focal 5/5, integral 0/5. No aplicar todavía.

## Continuidad 4481-4484 (29 noviembre 2026)
Base aplicada: 4407. Incremental acumulativo: 4408-4517. No aplicar aun.
- 4481: prueba de rechazo de contexto nil en activacion verificada keyed de token y campana.
- 4482: prueba de bloqueo de politica de autoridad y tokens reservados durante lookup keyed; sin fallback a activacion sin clave.
- 4483: prueba de cancelacion durante lookup keyed y liberacion de ambos bloqueos.
- 4484: prueba de rechazo de token reservado antes de invocar activacion keyed.
- Validacion focal: go test ./cmd/scavium-faucet/internal/admin -run 'TestVerified(Activation4481|Campaign448[234])' -count=5 OK; go vet ./cmd/scavium-faucet/internal/admin OK.
- Sin cambios funcionales en produccion en 4481-4484: pruebas nuevas que protegen garantias existentes.
- No ejecutar suites SQLite integrales ni race general aqui: reservadas para el usuario local.
- Global historico estimado 82% completado / 18% pendiente; PX5.5 focal 5/5, integral 0/5.
- Pendientes: PX1.1-PX1.3 aceptaciones/snapshots; PX5.1 API integral; PX5.2 Wallet real; PX5.3 SQLite/fallback/roles; PX5.4 mutaciones, revocacion on-chain, autoridad y aceptacion externa; PX5.5 certificaciones integrales; PX6.1 RPC/EVM finality/reorg; 46 E2E externos.
- Proxima prioridad: funcionalidad real de autoridad/revocacion, no mas variaciones de claves. Mantener ZIP acumulativo desde 4407 y solo tres docs de continuidad del ultimo corte.


### Impl26.4485-4488 — recibos de deshabilitacion supersedidos (PX5.4)
4485-4486: la repeticion de DisableCampaignKey4399 ahora exige que el updated_at de la campana coincida con created_at del recibo original, ademas de continuar deshabilitada. Impide certificar un disable anterior despues de otra mutacion. TestCampaign4485DisableReceiptRejectsSubsequentDisabledMutation verifica replay inmediato y rechazo posterior.
4487-4488: DisableTokenWithAuditKey exige que el token deshabilitado conserve la version updated_at del recibo, ademas de no tener campanas activas. TestToken4487DisableReceiptRejectsSubsequentDisabledMutation cubre replay inmediato y rechazo tras cambio de version. Pruebas focales seleccionadas x5 PASS y go vet SQLite PASS. No se ejecutaron SQLite integral ni race general. Base aplicada 4407, acumulativo 4408-4517. PX5.4 abierto: revocacion on-chain real, cambios de autoridad y aceptacion externa pendientes. Global estimado 82%, restante 18%; PX5.5 focal 5/5, integral 0/5. No aplicar aun.


### Impl26.4489-4492 — cierre focal de replay de deshabilitación por propietario
4489: detectado defecto funcional en DisableOwnerCampaignWithAuditKey: el replay verificaba propiedad pero no estado/version de la campaña, permitiendo aceptar recibos anteriores tras reactivación o edición. Se incorpora lectura de created_at del recibo y comprobación enabled=0 AND updated_at=created_at; ante desactualización retorna ErrCampaignDisableReplayStale4431 sin auditoría adicional.
4490: TestOwner4489DisableReceiptRejectsLaterMutation verifica reactivación y edición posterior manteniendo propiedad, además de replay inmediato válido.
4491: TestOwner4491OldDisableReceiptStaysStaleAfterNewDisable verifica ciclo reactivar-deshabilitar con nueva clave; recibo anterior rechazado, nuevo recibo válido, exactamente dos auditorías.
4492: regresiones focales TestOwner(4489|4491|4155|4156), TestCampaign4485, TestToken4487 x5 PASS; go vet SQLite PASS. No se ejecutaron SQLite integral ni race general. Base aplicada 4407, ZIP acumulativo 4408-4517. Hito parcial: comprobación de vigencia de recibos de deshabilitación en tres rutas (token, campaña admin, campaña owner); PX5.4 no certificado, falta RPC real, revocación y aceptación externa. Global estimado 82%, pendiente 18%; PX5.5 focal 5/5, integral 0/5. No aplicar todavía.


### Impl26.4493-4496 — versiones monotónicas de deshabilitación
4493: DisableCampaignKey4399 ahora lee la versión previa y garantiza que updated_at de deshabilitación sea posterior, incluso ante timestamp futuro, sin alterar la clasificación de campaña ausente o deshabilitada.
4494: DisableTokenWithAuditKey incorpora la misma garantía para la versión del token, conservando cascada, auditoría y recibo en la transacción existente.
4495: TestCampaign4493DisableVersionMonotonicFuture y TestToken4494DisableVersionMonotonicFuture verifican avance de versión y replay idempotente; regresiones TestCampaign4432 y TestToken4487 x3 PASS.
4496: pruebas focales Test(Campaign4493|Token4494|Campaign4432|Token4487|Owner4489|Owner4491|Token4459|Token4460) x5 PASS; go vet SQLite PASS. No SQLite integral ni race general. Base aplicada 4407, acumulativo 4408-4517. Hito parcial: versiones monotónicas en deshabilitación administrativa de tokens y campañas. PX5.4 abierto: revocación efectiva on-chain, autoridad externa y aceptación. Global estimado 82%, pendiente 18%; PX5.5 focal 5/5, integral 0/5. No aplicar todavía.


### Impl26.4497-4499 — monotonicidad de revocación en cascada
4497: DisableTokenWithAuditKey ahora calcula una versión superior a la del token y a todas las campañas activas dependientes antes de deshabilitarlas en la misma transacción; evita retrocesos de updated_at en campañas con fechas futuras.
4498: TestToken4497DisableCascadeMonotonicFutureCampaign y TestToken4498CascadeMultipleCampaignsAndRollback verifican una o varias campañas con versiones futuras, rollback ante fallo del recibo y ausencia de recibos parciales.
4499: pruebas focales Test(Token4497|Token4498|Token4494|Token4459|Token4460|Token4487|Campaign4493|Owner4489) x5 PASS, go vet SQLite PASS. No SQLite integral ni race general. Base aplicada 4407, acumulativo 4408-4517. Hito parcial: monotonicidad de versiones de token y campañas en revocación transaccional local. No implica revocación efectiva on-chain. PX5.4 abierto. Global estimado 82%, pendiente 18%; PX5.5 focal 5/5, integral 0/5. No aplicar todavía.


### Impl26.4500-4501 — versiones monotónicas en activaciones verificadas
4500: RevalidateAndEnableTokenKey4330 y RevalidateAndEnableCampaignKey4330 generan updated_at estrictamente posterior a la versión previa incluso ante datos importados con fechas futuras. Helper monotonicActivationVersion4500 y TestActivation4500MonotonicFutureVersion. Sin modificar verificaciones de autoridad RPC ni CAS.
4501: regresiones focales de activación, concurrencia, rollback, cronología y revocación x5 PASS; go vet SQLite PASS. No SQLite integral ni race general. Base aplicada 4407, incremental acumulativo 4408-4517. Hito parcial: monotonicidad de versiones en activación verificada y deshabilitaciones revisadas. Revocación on-chain real y certificaciones integrales pendientes. Global estimado 82%, pendiente 18%; PX5.5 focal 5/5, integral 0/5. No aplicar todavía.


### Impl26.4502-4505 — replay de cascada y versiones dependientes
4502: DisableTokenWithAuditKey ahora comprueba versiones de todas las campañas dependientes deshabilitadas contra el recibo original, para impedir replays obsoletos tras reactivar/deshabilitar de nuevo o editar una campaña. Rechaza de forma conservadora versiones futuras importadas; versiones malformadas fallan cerradas.
4503: cobertura de múltiples campañas dependientes y modificación posterior de la segunda.
4504: cobertura de versión inválida sin escritura de auditoría adicional.
4505: regresiones focales seleccionadas x5 PASS y go vet SQLite PASS. No SQLite integral ni race general. Base aplicada 4407, incremental acumulativo 4408-4517. Hito parcial: vigencia de recibos de revocación en cascada. No implica certificación de revocación on-chain. Global estimado 82%, pendiente 18%; PX5.5 focal 5/5, integral 0/5. No aplicar todavía.


### Impl26.4506-4510 — monotonicidad en deshabilitaciones administrativas sin clave
4506: DisableTokenWithAudit sin clave calcula una version superior a la del token y todas las campanas activas dependientes dentro de la misma transaccion; token, campanas y auditoria comparten version.
4507: DisableCampaignWithAudit sin clave avanza version CAS aun ante timestamps futuros.
4508: prueba de version dependiente malformada, rollback sin deshabilitacion ni auditoria.
4509: prueba de multiples campanas con versiones futuras diferentes.
4510: regresiones focales seleccionadas x5 PASS y go vet SQLite PASS. No SQLite integral ni race general. Base aplicada 4407, incremental acumulativo 4408-4517. Hito parcial: monotonicidad de deshabilitaciones administrativas keyed y unkeyed. No certificacion on-chain. Global estimado 82%, pendiente 18%; PX5.5 focal 5/5, integral 0/5. No aplicar todavia.


### Impl26.4511-4514 — actualizaciones administrativas monotónicas
4511: UpdateCampaignWithAudit/UpdateCampaignKey4402 garantizan version estrictamente posterior al estado persistido, dentro de la transaccion y despues de recuperar recibos previos.
4512: UpdateFaucetTokenWithAudit/UpdateFaucetTokenWithAuditKey calculan updated_at monotónico dentro de la transaccion, preservando replay previo, audit y recibo.
4513: pruebas nuevas con versiones futuras para ambos recursos, con y sin clave, mas replay de claves.
4514: regresiones focales seleccionadas x5 PASS y go vet SQLite PASS. No SQLite integral ni race general. Base aplicada 4407, incremental acumulativo 4408-4517. Hito parcial: versiones monotónicas de mutaciones auditadas de campañas y tokens. No certificacion on-chain. Global estimado 82%, pendiente 18%; PX5.5 focal 5/5, integral 0/5. No aplicar todavia.


### Impl26.4515-4517 — certificacion focal de CAS y deshabilitacion owner con versiones futuras
4515: nueva regresion owner campaign CAS con y sin clave, version futura, replay idempotente y auditoria unica. PASS x3.
4516: nueva regresion owner campaign disable con y sin clave, version futura, version monotona, auditoria unica y replay valido.
4517: pruebas focales seleccionadas x5 PASS y go vet SQLite PASS. No fue necesaria correccion de produccion en este bloque: las garantias existentes se verificaron. No SQLite integral ni race general. Base aplicada 4407, incremental acumulativo 4408-4517. Hito parcial: cobertura de CAS y disable owner con versiones futuras. No certificacion on-chain. Global estimado 82%, pendiente 18%; PX5.5 focal 5/5, integral 0/5. No aplicar todavia.


## Corte 4520 - iteraciones 4518-4520
- Base aplicada 4407; incremental acumulativo 4408-4520. No aplicar todavia.
- 4518: la recuperacion keyed de update CAS por propietario comprueba version actual contra resultado persistido y token habilitado; impide exito obsoleto tras edicion, disable o revocacion.
- 4519: regresiones de replay inmediato, edicion posterior, disable y token revocado; auditoria sin duplicados.
- 4520: pruebas focales seleccionadas x5 PASS y go vet SQLite PASS. No SQLite integral ni race general.
- Hito focal de replay CAS stale cerrado; PX5.4 sigue abierto para otras transiciones, autoridad on-chain y aceptacion externa.
- Estimacion historica global 82% completo, 18% pendiente; PX5.5 5/5 focal y 0/5 integral.
- Pendientes: PX1.1-1.3 aceptacion/snapshots; PX5.1 API integral; PX5.2 Wallet real; PX5.3 SQLite/fallback/roles; PX5.4 revocacion/autoridad real; PX5.5 certificaciones; PX6.1 RPC/finality/reorg; 46 E2E externos.
- Siguiente: revisar recuperacion de creacion por propietario y otros permisos sin confundir recibos historicos con estado actual; pruebas integrales locales diferidas.


## Corte 4524 - iteraciones 4521-4524
- Base aplicada 4407; incremental acumulativo 4408-4524. Aun no aplicar.
- 4521: create keyed de campana por propietario ahora verifica estado/version de campana y habilitacion actual de token antes de recuperar recibo.
- 4522: escenarios focales de edicion posterior, disable, revocacion de token y nuevo estado deshabilitado con version posterior; sin auditorias duplicadas.
- 4523: compatibilidad con replay inmediato, expiracion de agenda, integridad de ledger y update CAS, 5 repeticiones PASS.
- 4524: go vet SQLite PASS; empaquetado y auditoria actualizada. No SQLite integral ni race general.
- Hito focal cerrado: create keyed no revela exito historico cuando autoridad/estado ya no corresponde. PX5.4 abierto.
- Estimacion historica global 82% completo, 18% pendiente; PX5.5 5/5 focal y 0/5 integral.
- Pendientes: PX1.1-1.3 aceptacion/snapshots; PX5.1 API integral; PX5.2 Wallet real; PX5.3 SQLite/fallback/roles; PX5.4 revocacion/autoridad real; PX5.5 certificaciones; PX6.1 RPC/finality/reorg; 46 E2E externos.
- Siguiente: cerrar otras transiciones de autoridad y revocacion local; certificaciones integrales locales diferidas.


## Corte 4527 - iteraciones 4525-4527
- Base aplicada 4407; incremental acumulativo 4408-4527. No aplicar aun.
- 4525: CreateFaucetTokenWithAuditKey rechaza ID no canonico antes de persistir, evitando discrepancia entre solicitud y registro. Test de ausencia de efectos y replay correcto.
- 4526: rutas de update de token con y sin clave rechazan ID no canonico. Primer ensayo detecto ruta sin clave todavia permisiva; corregida y revalidada.
- 4527: pruebas focales seleccionadas x5 PASS y go vet SQLite PASS; auditoria y empaquetado. No SQLite integral ni race general.
- Hito focal: identidad canonica de token en creacion y actualizacion auditada; PX5.4 abierto.
- Estimacion historica global 82% completo, 18% pendiente; PX5.5 5/5 focal y 0/5 integral.
- Pendientes: PX1.1-1.3 aceptacion/snapshots; PX5.1 API integral; PX5.2 Wallet real; PX5.3 SQLite/fallback/roles; PX5.4 autoridad y revocacion efectiva; PX5.5 certificaciones; PX6.1 RPC/finality/reorg; 46 E2E externos.
- Siguiente: cerrar transiciones de autoridad y revocacion local restantes; certificaciones integrales locales diferidas.


## Corte 4530 - iteraciones 4528-4530
- Base aplicada 4407; incremental acumulativo 4408-4530. No aplicar aun.
- 4528: CreateFaucetToken y UpdateFaucetToken directos rechazan ID no canonico antes de mutar. Prueba de rechazo y escritura valida.
- 4529: ambos metodos directos rechazan store/context nil y contexto cancelado sin efectos secundarios.
- 4530: regresiones focales seleccionadas x5 PASS y go vet SQLite PASS; auditoria y empaquetado. No SQLite integral ni race general.
- Hito focal: identidad canonica y contexto valido en las rutas directas de catalogo; PX5.4 sigue abierto.
- Estimacion historica global 82% completo, 18% pendiente; PX5.5 5/5 focal y 0/5 integral.
- Pendientes: PX1.1-1.3 aceptacion/snapshots; PX5.1 API integral; PX5.2 Wallet real; PX5.3 SQLite/fallback/roles; PX5.4 autoridad y revocacion efectiva; PX5.5 certificaciones; PX6.1 RPC/finality/reorg; 46 E2E externos.
- Siguiente: cerrar autoridad/revocacion local restante y otras vias directas, con pruebas focales; certificaciones integrales locales diferidas.


## Corte 4533 - iteraciones 4531-4533
- Base aplicada 4407; incremental acumulativo 4408-4533. No aplicar aun.
- 4531: CreateCampaign y UpdateCampaign directos rechazan IDs no canonicos sin normalizacion silenciosa; regresion de ausencia de efectos y escritura valida.
- 4532: CreateCampaignWithAudit y UpdateCampaignWithAudit (incluida ruta keyed) rechazan IDs no canonicos antes de escribir; regresion de ausencia de auditoria.
- 4533: pruebas focales Test(Campaign4531|Campaign4532|Campaign1038|Token4528|Token4529) x5 PASS, go vet SQLite PASS.
- ATENCION: seleccion ampliada TestOwnerCampaign... fallo en TestOwnerCampaign985RejectsInvalidScheduleBeforeSQL (subcasos equal/reversed/expired_enabled, devuelve not found). No se declara suite amplia PASS. Diagnosticar y corregir antes de aplicar.
- No se ejecutaron SQLite integral ni race general (diferidas).
- Hito parcial: IDs canonicos en operaciones directas/auditadas de campanas; PX5.4 abierto.
- Global historico estimado 82% completo, 18% pendiente; PX5.5 5/5 focal y 0/5 integral.
- Pendientes: PX1.1-1.3 aceptacion/snapshots; PX5.1 API integral; PX5.2 Wallet real; PX5.3 SQLite/fallback/roles; PX5.4 autoridad y revocacion efectiva; PX5.5 certificaciones; PX6.1 RPC/finality/reorg; 46 E2E externos.
- Siguiente: diagnosticar TestOwnerCampaign985 y continuar cierres funcionales, sin ejecutar suites integrales locales.


## Corte 4536 - iteraciones 4534-4536
- Base aplicada 4407; incremental acumulativo 4408-4536. No aplicar aun.
- 4534: se reprodujo y corrigio TestOwnerCampaign985RejectsInvalidScheduleBeforeSQL: update por propietario comprueba agenda antes de consultar la fila CAS, pero despues de replay keyed para preservar recuperacion historica.
- 4535: regresion nueva de agenda invalida con/sin clave, fila inexistente y ausencia de recibos; agenda valida con fila inexistente conserva ErrNotFound.
- 4536: seleccion focal TestOwnerCampaign(985|986|4535|4515|4518|4521|4162) x5 PASS, go vet SQLite PASS.
- Fallo ampliado del corte 4533 resuelto focalmente. SQLite integral y race general diferidas.
- Hito parcial: validacion de agenda antes de SQL CAS en actualizaciones nuevas sin romper replay keyed. PX5.4 abierto.
- Global historico estimado 82% completo, 18% pendiente; PX5.5 5/5 focal y 0/5 integral.
- Pendientes: PX1.1-1.3 aceptacion/snapshots; PX5.1 API integral; PX5.2 Wallet real; PX5.3 SQLite/fallback/roles; PX5.4 autoridad y revocacion efectiva; PX5.5 certificaciones; PX6.1 RPC/finality/reorg; 46 E2E externos.
- Siguiente: autoridad/revocacion, ampliar cierres funcionales sin suites integrales locales.


## Corte 4540 - iteraciones 4537-4540
- Base aplicada 4407; incremental acumulativo 4408-4540. No aplicar aun.
- 4537: DisableOwnerCampaignWithAuditKey ahora comprueba token enabled en replay y en nueva deshabilitacion; impide recuperar un recibo historico tras revocacion de token sin cambio de version de campana ya deshabilitada.
- 4538: DisableOwnerCampaignWithAudit sin clave tambien requiere token enabled para autorizar una nueva deshabilitacion; regresion con y sin clave comprueba ausencia de escrituras, auditoria y recibos.
- 4539: pruebas focales seleccionadas TestOwnerCampaign(4537|4538|4155|4516|4489) x5 PASS y go vet SQLite PASS.
- 4540: auditoria y paquete acumulativo. SQLite integral y race general diferidas.
- Hito parcial: revocacion de autoridad local impide deshabilitaciones nuevas y replay historico de campanas por propietario. PX5.4 abierto; no certifica blockchain real.
- Global historico estimado 82% completo, 18% pendiente; PX5.5 5/5 focal y 0/5 integral.
- Pendientes: PX1.1-1.3 aceptacion/snapshots; PX5.1 API integral; PX5.2 Wallet real; PX5.3 SQLite/fallback/roles; PX5.4 autoridad y revocacion efectiva; PX5.5 certificaciones; PX6.1 RPC/finality/reorg; 46 E2E externos.
- Siguiente: cerrar autorizacion local de otras transiciones y preparar aceptacion externa, sin suites integrales locales.


## Corte 4543 - iteraciones 4541-4543
- Base aplicada 4407; incremental acumulativo 4408-4543. No aplicar aun.
- 4541: autoridad de propietario: creacion, actualizacion CAS y deshabilitacion rechazan IDs de campana o token no canonicos en lugar de recortarlos. Prueba TestOwner4541CanonicalIdentityAllMutations verifica con/sin clave, no mutaciones ni recibos extra.
- 4542: DisableTokenWithAudit, DisableTokenWithAuditKey y DisableCampaignWithAudit rechazan identificadores no canonicos. Prueba TestAdmin4542DisableRejectsAliasedIdentity comprueba ausencia de cambios, auditorias y recibos.
- 4543: regresiones focales x5 PASS y go vet SQLite PASS; auditoria y empaquetado. Suites SQLite integral y race general diferidas al usuario.
- Hitos parciales: identidad canonica de mutaciones por propietario y deshabilitaciones administrativas revisadas. PX5.4 abierto; no certifica blockchain real.
- Global historico estimado 82% completo, 18% pendiente; PX5.5 5/5 focal y 0/5 integral.
- Pendientes: PX1.1-1.3 aceptacion/snapshots; PX5.1 API integral; PX5.2 Wallet real; PX5.3 SQLite/fallback/roles; PX5.4 autoridad y revocacion efectiva; PX5.5 certificaciones; PX6.1 RPC/finality/reorg; 46 E2E externos.
- Siguiente: examinar mas transiciones de autoridad y revocacion, priorizar cierres funcionales amplios antes de aplicar.


## Corte 4546 - iteraciones 4544-4546
- Base aplicada 4407; incremental acumulativo 4408-4546. No aplicar aun.
- 4544: RevalidateAndEnableTokenKey4330 y RevalidateAndEnableCampaignKey4330 rechazan identidades no canonicas antes de consultar SQLite o RPC, con o sin clave. Se elimina trim silencioso de IDs.
- 4545: TestActivation4544RejectsAliasedIdentityBeforeRPC verifica espacios/tabulaciones/saltos de linea y ausencia de RPC; regresiones focales seleccionadas x5 PASS.
- 4546: go vet SQLite PASS, auditoria estatica actualizada, paquete acumulativo verificado. Suites SQLite integral y race general diferidas al usuario.
- Hito parcial: identidad canonica de activaciones verificadas. PX5.4 abierto; no certifica blockchain real.
- Global historico estimado 82% completo, 18% pendiente; PX5.5 5/5 focal y 0/5 integral.
- Pendientes: PX1.1-1.3 aceptacion/snapshots; PX5.1 API integral; PX5.2 Wallet real; PX5.3 SQLite/fallback/roles; PX5.4 autoridad y revocacion efectiva; PX5.5 certificaciones; PX6.1 RPC/finality/reorg; 46 E2E externos.
- Siguiente: autoridad efectiva y transiciones administrativas restantes; agrupar cierres amplios antes de aplicar.


## Corte 4549 - iteraciones 4547-4549
- Base aplicada 4407; incremental acumulativo 4408-4549. No aplicar aun.
- 4547: CreateCampaign, CreateCampaignWithAudit, UpdateCampaign y UpdateCampaignWithAudit/Key rechazan TokenID no canonico antes de cualquier escritura; se elimina trim silencioso de la referencia al token.
- 4548: TestCampaign4547RejectsNoncanonicalTokenReference verifica las cuatro rutas, sin mutaciones ni auditoria en rechazos. Pruebas focales seleccionadas x3 PASS.
- 4549: go vet SQLite PASS, auditoria estatica actualizada, paquete acumulativo verificado. Suites SQLite integral y race general diferidas al usuario.
- Hito parcial: identidad canonica de referencias token en administracion de campanas. PX5.4 abierto; no certifica blockchain real.
- Global historico estimado 82% completo, 18% pendiente; PX5.5 5/5 focal y 0/5 integral.
- Pendientes: PX1.1-1.3 aceptacion/snapshots; PX5.1 API integral; PX5.2 Wallet real; PX5.3 SQLite/fallback/roles; PX5.4 autoridad y revocacion efectiva; PX5.5 certificaciones; PX6.1 RPC/finality/reorg; 46 E2E externos.
- Siguiente: cerrar transiciones de autoridad y revocacion con escenarios de idempotencia/concurrencia; agrupar cierres amplios antes de aplicar.


## Corte 4552 - iteraciones 4550-4552
- Base aplicada 4407, incremental acumulativo 4408-4552. No aplicar aun.
- 4550: DisableCampaign, SetCampaignEnabled, DeleteCampaign, SetFaucetTokenEnabled y DeleteFaucetToken rechazan identificadores no canonicos en lugar de recortarlos silenciosamente.
- 4551: TestRollback4550RejectsNoncanonicalIdentityWithoutSideEffects y TestRollback4551CanonicalCampaignLifecycleStillWorks comprueban rechazo y ciclo valido de campana.
- 4552: pruebas focales seleccionadas x5 PASS y go vet SQLite PASS; auditoria actualizada, ZIP acumulativo revisado. Suites SQLite integral y race general diferidas al usuario.
- Hito parcial: identidad canonica en operaciones internas de rollback/lifecycle; PX5.4 abierto; no certifica blockchain real.
- Global historico estimado 82% completo, 18% pendiente; PX5.5 5/5 focal y 0/5 integral.
- Pendientes: PX1.1-1.3 aceptacion/snapshots; PX5.1 API integral; PX5.2 Wallet real; PX5.3 SQLite/fallback/roles; PX5.4 autoridad y revocacion efectiva; PX5.5 certificaciones; PX6.1 RPC/finality/reorg; 46 E2E externos.
- Siguiente: transiciones de autoridad y revocacion con escenarios de concurrencia/idempotencia; acumular cierres mas amplios antes de aplicar.


## Corte 4555 - iteraciones 4553-4555
- Base aplicada 4407, incremental acumulativo 4408-4555. No aplicar aun.
- 4553: identidad canonica de registration ID y token ID en escrituras directas, auditadas, con challenge y verificadas; rollback de registro pendiente rechaza alias.
- 4554: escritura auditada de registro exige Store, contexto vivo y estado pending antes de BeginTx; impide eludir flujo de revision.
- 4555: pruebas focales x3 PASS; seleccion ampliada de registro x2 PASS; go vet SQLite PASS. No SQLite integral ni race general.
- Hitos parciales: identidad de registro uniforme; precondiciones auditadas; PX5.4 abierto y no certifica blockchain real.
- Global historico estimado 82% completo, 18% pendiente; PX5.5 5/5 focal y 0/5 integral.
- Pendientes: PX1.1-1.3 aceptacion/snapshots; PX5.1 API integral; PX5.2 Wallet real; PX5.3 SQLite/fallback/roles; PX5.4 autoridad y revocacion efectiva; PX5.5 certificaciones; PX6.1 RPC/finality/reorg; 46 E2E externos.
- Siguiente: transiciones de autoridad, concurrencia/idempotencia y revocacion; acumular cierres mas amplios antes de aplicar.


## Corte 4558 - iteraciones 4556-4558
- Base aplicada 4407, incremental acumulativo 4408-4558. No aplicar aun.
- 4556: GetTokenRegistration y ReviewTokenRegistrationAtomic (con/sin key) rechazan IDs no canonicos, tambien durante replay idempotente; protecciones Store/contexto/ctx.Err en lectura.
- 4557: regresion nueva prueba alias en lectura/revision/replay, no efectos colaterales, escritura valida y replay original; fixture corregido luego de primera ejecucion.
- 4558: seleccion focal y ampliada de registro x3 PASS; go vet SQLite PASS. No SQLite integral ni race general.
- Hito parcial: identidad canonica de revisiones administrativas y lecturas; no implica certificacion on-chain.
- Global historico estimado 82% completo, 18% pendiente; PX5.5 5/5 focal y 0/5 integral.
- Pendientes: PX1.1-1.3 aceptacion/snapshots; PX5.1 API integral; PX5.2 Wallet real; PX5.3 SQLite/fallback/roles; PX5.4 autoridad y revocacion efectiva; PX5.5 certificaciones; PX6.1 RPC/finality/reorg; 46 E2E externos.
- Siguiente: autoridad, concurrencia/idempotencia y revocacion; acumular cierres mas amplios antes de aplicar.


## Corte 4562 - iteraciones 4559-4562
- Base aplicada 4407, incremental acumulativo 4408-4562. No aplicar aun.
- 4559: GetCampaign/GetFaucetToken rechazan IDs no canonicos y GetFaucetToken valida Store/contexto/cancelacion. Regresion catalog_reads_canonical_iter4559_test.go.
- 4560: GetWalletChallenge/ConsumeWalletChallenge rechazan alias no canonicos antes de leer o iniciar transaccion. Regresion wallet_challenge_canonical_iter4560_test.go con challenge real, consumo y rechazo de replay.
- 4561: regresion ampliada TestToken4461LegacyDisableCascadeFailureRollsBack detectada: sql.ErrNoRows en consultas monotonicTokenCascadeDisable4506/monotonicCampaignDisable4507. Corregida traduccion a ErrNotFound; seleccion ampliada Wallet/Catalog/Registration/Token x2 PASS.
- 4562: empaquetado, auditoria, continuidad y verificacion. go vet SQLite PASS. No SQLite integral ni race general.
- Global historico estimado 82% completo, 18% pendiente; PX5.5 5/5 focal y 0/5 integral.
- Pendientes: PX1.1-1.3 aceptacion/snapshots; PX5.1 API integral; PX5.2 Wallet real; PX5.3 SQLite/fallback/roles; PX5.4 autoridad y revocacion efectiva; PX5.5 certificaciones; PX6.1 RPC/finality/reorg; 46 E2E externos.
- Siguiente: cerrar bloques amplios de autoridad/revocacion/concurrencia; mantener suites generales para usuario local.


## Corte 4565 - iteraciones 4563-4565
- Base aplicada 4407, incremental acumulativo 4408-4565. No aplicar aun.
- 4563: allowlist (alta/lectura/baja), CampaignUsage y DailyClaimAmountWeiForToken rechazan IDs no canonicos sin normalizacion silenciosa; regresion allowlist_usage_canonical_iter4563_test.go comprueba persistencia y caminos validos.
- 4564: contabilidad diaria exige contexto/Store valido; regresion allowlist_usage_context_iter4564_test.go detecto precondicion ausente, corregida. Cancelacion/nil cubiertos.
- 4565: pruebas focales seleccionadas x3 PASS, go vet SQLite PASS; empaquetado, auditoria, continuidad y verificacion. No SQLite integral ni race general.
- Global historico estimado 82% completo, 18% pendiente; PX5.5 5/5 focal y 0/5 integral.
- Pendientes: PX1.1-1.3 aceptacion/snapshots; PX5.1 API integral; PX5.2 Wallet real; PX5.3 SQLite/fallback/roles; PX5.4 autoridad y revocacion efectiva; PX5.5 certificaciones; PX6.1 RPC/finality/reorg; 46 E2E externos.
- Siguiente: cerrar bloques amplios de autoridad/revocacion/concurrencia; mantener suites generales para usuario local.


## Corte 4568 - iteraciones 4566-4568
- Base aplicada 4407, incremental acumulativo 4408-4568. No aplicar aun.
- 4566: LastClaimByAddressAndToken exige token canonico y contexto/Store valido; LastClaimByAddress protege nil/cancelacion. Nueva regresion claim_last_canonical_iter4566_test.go. Seleccion focal x3 PASS.
- 4567: CreateInvitationCode, GetInvitationCode, ConsumeInvitationCode y DeleteInvitationCode rechazan alias de invitacion/campana. Nueva regresion invitation_canonical_iter4567_test.go valida contador, rutas validas y rechazo. Seleccion focal x3 PASS.
- 4568: go vet SQLite y pruebas focales ampliadas; actualizacion auditoria y ZIP acumulativo. Suites generales SQLite y race diferidas para usuario.
- Global historico estimado 82% completo, 18% pendiente; PX5.5 5/5 focal y 0/5 integral.
- Pendientes: PX1.1-1.3 aceptacion/snapshots; PX5.1 API integral; PX5.2 Wallet real; PX5.3 SQLite/fallback/roles; PX5.4 autoridad y revocacion efectiva; PX5.5 certificaciones; PX6.1 RPC/finality/reorg; 46 E2E externos.
- Siguiente: cerrar bloques amplios de autoridad/revocacion/concurrencia; mantener suites generales para usuario local.


## Corte 4572 - iteraciones 4569-4572
- Base aplicada 4407, incremental acumulativo 4408-4572. No aplicar aun.
- 4569: validacion de politica runtime rechaza IDs de presupuesto token no canonicos, sin modificar politica previa. Nueva regresion runtime_policy_canonical_iter4569_test.go.
- 4570: SetRuntimePolicy y ClearRuntimePolicy validan Store, contexto nil y cancelacion. Nueva regresion runtime_policy_context_iter4570_test.go.
- 4571: lectura de politica runtime ignora entradas token no canonicas persistidas, sin reinterpretar alias. Regresion de fila malformada incorporada.
- 4572: pruebas focales TestRuntimePolicy x5 PASS y go vet SQLite PASS; auditoria y ZIP acumulativo. Suites generales SQLite y race diferidas para usuario.
- Global historico estimado 82% completo, 18% pendiente; PX5.5 5/5 focal y 0/5 integral.
- Pendientes: PX1.1-1.3 aceptacion/snapshots; PX5.1 API integral; PX5.2 Wallet real; PX5.3 SQLite/fallback/roles; PX5.4 autoridad y revocacion efectiva; PX5.5 certificaciones; PX6.1 RPC/finality/reorg; 46 E2E externos.
- Siguiente: cerrar bloques amplios de autoridad/revocacion/concurrencia; mantener suites generales para usuario local.


## Corte 4576 - iteraciones 4573-4576
- Base aplicada 4407, incremental acumulativo 4408-4576. No aplicar aun.
- 4573: CreateClaimWithWalletChallenge rechaza challengeID vacio o no canonico antes de operar, preservando ErrWalletChallengeInvalid.
- 4574: escritor de claims con catalogo rechaza invitation_code no canonico antes de la transaccion y de la recuperacion idempotente.
- 4575: escritor de presupuesto diario rechaza alias token y referencias claim no canonicas, incluyendo modo legacy sin token explicito.
- 4576: pruebas focales TestClaim4573/4574/4575, WalletChallenge4560, RuntimePolicy x3 PASS; go vet SQLite PASS; ZIP verificado.
- Global historico estimado 82% completo, 18% pendiente; PX5.5 5/5 focal y 0/5 integral.
- Pendientes: PX1.1-1.3 aceptacion/snapshots; PX5.1 API integral; PX5.2 Wallet real; PX5.3 SQLite/fallback/roles; PX5.4 autoridad y revocacion efectiva; PX5.5 certificaciones; PX6.1 RPC/finality/reorg; 46 E2E externos.
- Siguiente: concurrencia, idempotencia, autoridad y revocacion; suites generales SQLite y race diferidas para usuario.


## Corte 4579 - iteraciones 4577-4579
- Base aplicada 4407, incremental acumulativo 4408-4579. No aplicar aun.
- 4577: seis rutas administrativas de retry/cancel de claims (directas, auditadas, idempotentes) rechazan id de claim no canonico antes de operar.
- 4578: GetClaim y UpdateClaimStatus rechazan id no canonico; GetClaim exige Store/contexto validos. Regresion TestClaim4577AdminControlCanonicalIdentity comprueba ausencia de efectos y cancelacion valida.
- 4579: pruebas focales seleccionadas x5 PASS y go vet SQLite PASS. No se ejecutaron suites integrales ni race general.
- Global historico estimado 82% completo, 18% pendiente; PX5.5 5/5 focal y 0/5 integral.
- Pendientes: PX1.1-1.3 aceptacion/snapshots; PX5.1 API integral; PX5.2 Wallet real; PX5.3 SQLite/fallback/roles; PX5.4 autoridad y revocacion efectiva; PX5.5 certificaciones; PX6.1 RPC/finality/reorg; 46 E2E externos.
- Siguiente: concurrencia, idempotencia, autoridad y revocacion; suites generales SQLite y race diferidas para usuario.


## Corte 4583 - iteraciones 4580-4583
- Base aplicada 4407, incremental acumulativo 4408-4583. Aun no aplicar: PX5.4 abierto.
- 4580: ReleaseUnsentClaim rechaza claim ID no canonico antes de abrir transaccion; nueva regresion.
- 4581: DeleteTokenRegistration valida cancelacion de contexto antes de operar; nueva regresion.
- 4582: Enqueue, Ack y Fail rechazan claim ID no canonico antes de la transaccion; nueva regresion valida ausencia de mutacion.
- 4583: seleccion focal x5 PASS, seleccion ampliada x3 PASS, go vet SQLite PASS. No se ejecutaron SQLite integral ni race general.
- Global historico estimado 82% completo, 18% pendiente; PX5.5 5/5 focal y 0/5 integral.
- Pendientes: PX1.1-1.3 aceptacion/snapshots; PX5.1 API integral; PX5.2 Wallet real; PX5.3 SQLite/fallback/roles; PX5.4 concurrencia, idempotencia, autoridad y revocacion efectiva; PX5.5 certificaciones; PX6.1 RPC/finality/reorg; 46 E2E externos.
- Siguiente: concurrencia, idempotencia, autoridad y revocacion; suites generales SQLite y race diferidas para usuario.


## Corte 4586 - iteraciones 4584-4586
- Base aplicada 4407, incremental acumulativo 4408-4586. No aplicar aun: PX5.4 abierto.
- 4584: terminalObserved642, ConfirmTransaction y FailTransaction rechazan claim ID no canonico antes de abrir transacciones. Nueva regresion para confirmacion/fallo tradicionales y por hash observado.
- 4585: seleccion ampliada detecto 3 tests historicos contradictorios con la politica canonica y de revocacion: OwnerCampaign989, Claim3617 y OwnerCampaign1296. Actualizadas las expectativas para preservar la politica vigente sin relajar codigo. Seleccion ampliada PASS.
- 4586: pruebas focales x5 PASS, seleccion ampliada de campañas/tokens/Wallet/claims PASS, go vet SQLite PASS. No se ejecutaron SQLite integral ni race general.
- Global historico estimado 82% completo, 18% pendiente; PX5.5 5/5 focal y 0/5 integral.
- Pendientes: PX1.1-1.3 aceptacion/snapshots; PX5.1 API integral; PX5.2 Wallet real; PX5.3 SQLite/fallback/roles; PX5.4 concurrencia, idempotencia, autoridad y revocacion efectiva; PX5.5 certificaciones; PX6.1 RPC/finality/reorg; 46 E2E externos.
- Siguiente: escenarios concurrentes y recuperacion de pagos/autoridad, sin suites generales (usuario local).


## Corte 4592 - iteraciones 4587-4592
- Base aplicada 4407, incremental acumulativo 4408-4592. No aplicar aun: PX5.4 abierto.
- 4587: CreateClaimWithIdempotency y CreateClaim exigen Store/contexto vivo e ID de claim canonico, incluso en replay de clave.
- 4588: el presupuesto diario por token rechaza scopes con espacios sin normalizarlos.
- 4589: escritor compartido presupuesto/Wallet valida contexto e ID canonico antes de abrir transaccion, preservando errores especificos de invitacion.
- 4590: escritor de presupuesto diario heredado valida Store/contexto e ID canonico.
- 4591: presupuesto de catalogo rechaza scope de token no canonico.
- 4592: regresiones nuevas y seleccion focal x3 PASS, go vet SQLite PASS. No SQLite integral ni race general.
- Global historico estimado 82% completo, 18% pendiente; PX5.5 5/5 focal y 0/5 integral.
- Pendientes: PX1.1-1.3 aceptacion/snapshots; PX5.1 API integral; PX5.2 Wallet real; PX5.3 SQLite/fallback/roles; PX5.4 concurrencia, idempotencia, autoridad y revocacion efectiva; PX5.5 certificaciones; PX6.1 RPC/finality/reorg; 46 E2E externos.
- Siguiente: concurrencia real en claims/autoridad y cierre de bloque amplio sin suites generales (usuario local).


## Corte 4596 - iteraciones 4593-4596
- Base aplicada 4407, incremental acumulativo 4408-4596. No aplicar aun: PX5.4 abierto.
- 4593: claimAmountWeiForToken rechaza scopes no canonicos, valida contexto y origen de consultas y deja de normalizar tokenID internamente.
- 4594: campaignUsageRows3541 rechaza scopes de campana no canonicos, valida contexto y origen de consultas y deja de normalizar campaignID internamente.
- 4595: reconciliada prueba historica 3632 para exigir rechazo del alias de token y ausencia de escritura, no normalizacion.
- 4596: pruebas focales nuevas x3 PASS, seleccion ampliada de Budget/Usage x2 PASS, go vet SQLite PASS. No SQLite integral ni race general.
- Global historico estimado 82% completo, 18% pendiente; PX5.5 5/5 focal y 0/5 integral.
- Pendientes: PX1.1-1.3 aceptacion/snapshots; PX5.1 API integral; PX5.2 Wallet real; PX5.3 SQLite/fallback/roles; PX5.4 concurrencia, idempotencia, autoridad y revocacion efectiva; PX5.5 certificaciones; PX6.1 RPC/finality/reorg; 46 E2E externos.
- Siguiente: concurrencia real en claims/autoridad y cierre de bloque amplio sin suites generales (usuario local).


## Corte 4599 - iteraciones 4597-4599
- Base aplicada 4407, incremental acumulativo 4408-4599. No aplicar aun: PX5.4 abierto.
- 4597: GetClaimByIdempotencyKey valida Store, contexto vivo y clave canonica antes de consultar SQLite.
- 4598: ListClaimsByAddressPage valida Store y contexto vivo antes de consultar SQLite, manteniendo paginacion existente.
- 4599: pruebas nuevas x3 PASS, seleccion focal de claims/concurrencia x2 PASS, go vet SQLite PASS. No SQLite integral ni race general.
- Global historico estimado 82% completo, 18% pendiente; PX5.5 5/5 focal y 0/5 integral.
- Pendientes: PX1.1-1.3 aceptacion/snapshots; PX5.1 API integral; PX5.2 Wallet real; PX5.3 SQLite/fallback/roles; PX5.4 concurrencia, idempotencia, autoridad y revocacion efectiva; PX5.5 certificaciones; PX6.1 RPC/finality/reorg; 46 E2E externos.
- Siguiente: cerrar un bloque funcional mas amplio de concurrencia real en claims/autoridad; suites generales a cargo del usuario.


## Corte 4602 - iteraciones 4600-4602
- Base aplicada 4407, incremental acumulativo 4408-4602. No aplicar aun: PX5.4 abierto.
- 4600: validacion de claves de idempotencia canonicas en los escritores de claims directos, con presupuesto diario y presupuesto compartido/Wallet, antes de transacciones.
- 4601: regresion nueva de rechazo sin persistencia y replay valido; pruebas de concurrencia y conflicto idempotente x3 PASS.
- 4602: seleccion ampliada Budget/Idempotency/Claim x1 PASS; go vet SQLite PASS. No SQLite integral ni race general.
- Global historico estimado 82% completo, 18% pendiente; PX5.5 5/5 focal y 0/5 integral.
- Pendientes: PX1.1-1.3 aceptacion/snapshots; PX5.1 API integral; PX5.2 Wallet real; PX5.3 SQLite/fallback/roles; PX5.4 concurrencia, idempotencia, autoridad y revocacion efectiva; PX5.5 certificaciones; PX6.1 RPC/finality/reorg; 46 E2E externos.
- Siguiente: cerrar un bloque funcional mas amplio de concurrencia real en claims/autoridad; suites generales a cargo del usuario.

## Corte 4605 — base aplicada 4602
- Nuevo incremental acumulativo 4603-4605 (cero desde 4602), no incluir 4408-4602.
- 4603: endurecimiento uniforme de claves de claims, lectores y escritores, sin modificar claves legacy vacias de escritura.
- 4604: regresion nueva y focales de Claim/Budget/Idempotency PASS x2.
- 4605: go vet SQLite PASS; auditoria estatica actualizada. SQLite integral y race general diferidas para usuario.
- Avance global historico 82%, pendiente 18%; PX5.5 5/5 focal, 0/5 integral.
- Siguiente: cerrar concurrencia real claims/autoridad y revocacion RPC; revisar paridad fallback/roles y E2E. No declarar PX5.4 cerrado.
- No aplicar aun; continuar acumulando bloques funcionales.


## Corte 4608 — corrección de ubicación y recuperación administrativa
- Base aplicada: 4602. Incremental acumulativo: 4603–4608.
- Iter4606: DeleteInvitationCode rechaza filas con contadores o metadatos de tipo no canónico, sin borrar datos corruptos.
- Iter4607: se confirma que el rollback de invitación nueva sin uso sigue funcionando y que el segundo intento devuelve ErrNotFound.
- Iter4608: pruebas focalizadas de invitaciones dos pasadas y go vet sqlite OK; pruebas SQLite integrales y race general diferidas para ejecución local.
- Documentos de corte ubicados en docs/scavium-faucet/, no en la raíz.
- Pendientes: PX5.4 autoridad/concurrencia/revocación completa; PX5.3 fallback/roles; PX5.1 API; PX5.2 Wallet; PX6.1 RPC real; PX1 aceptación; PX5.5 certificaciones y E2E externos.
- Progreso conservador: global 82%, restante 18%; PX5.5 focalizados 5/5, certificaciones integrales 0/5. No aplicar todavía: acumular cierre funcional mayor.

## Corte 4612 - autoridad de compensacion administrativa
- Base aplicada: 4602. ZIP acumulativo: 4603-4612, no aplicar aun.
- Iter4609: DeleteInvitationCode rechaza eliminar invitaciones con auditoria de creacion persistida; mantiene la comprobacion atomica en SQL.
- Iter4610: protege tambien invitaciones con registro de replay idempotente aunque el audit haya sido eliminado externamente; campo JSON real Code.
- Iter4611: regresion historica 4607 ajustada para validar rollback de invitacion realmente no auditada; cuatro pruebas focales x3 PASS, go vet SQLite PASS.
- Iter4612: seleccion ampliada Invitation/AdminInvitation PASS; auditoria y documentos actualizados; ZIP acumulativo verificado.
- No ejecutar SQLite integral ni race general aqui: diferidos al usuario.
- Global conservador 82% completo, 18% pendiente. PX5.5 focal 5/5, certificaciones integrales 0/5.
- PX5.4 abierto: falta cierre general de concurrencia/autoridad/revocacion/idempotencia; PX5.3 fallback/roles; PX5.1 API; PX5.2 Wallet real; PX6.1 RPC real; PX1 aceptacion; PX5.5 certificaciones; 46 E2E externos.


## Corte 4616 — Iteraciones 4613–4616 (acumulativo desde 4603)
- 4613: compensación RemoveCampaignAllowlistEntry impide eliminar registros respaldados por auditoría administrativa; al ser auditoría por campaña, la protección es conservadora para todas sus entradas.
- 4614: protege recibos de idempotencia por campaña y dirección, aun si desaparece el log de auditoría.
- 4615: regresiones de creación auditada, replay keyed y eliminación legítima sin auditoría; pruebas focalizadas -count=2 PASS.
- 4616: pruebas ampliadas -count=3 PASS, go vet SQLite PASS; SQLite integral y race general diferidos a validación local.
- Estado: 82% global estimado; 18% pendiente. PX5.4 abierto: autoridad, revocación, concurrencia y recuperación transaccional transversal. No aplicar todavía.
- Próximo: validar equivalencia de fallback/roles y autoridad de operaciones administrativas con escenarios concurrentes.

## Corte 4619 (base aplicada 4602, incremental acumulativo 4603-4619)
- Iter4617: DeleteCampaign deja de compensar campañas con cualquier auditoria administrativa por target, no solamente campaign_create.
- Iter4618: regresiones para campaign_update, campaign_allowlist_add, campaign_disable y rollback sin auditoria.
- Iter4619: tests focalizados -count=2 y -count=3 PASS; go vet sqlite PASS. Seleccion ampliada de tests supero timeout local del asistente; NO se certifica integral SQLite ni race general.
- Documentos de corte ubicados en docs/scavium-faucet/, no en raiz.
- PX5.4 aun abierto. Proximos: autoridad/revocacion efectiva, concurrencia/idempotencia transversales, PX5.3 fallback/roles. Avance conservador 82% global, 18% pendiente. PX5.5 focal 5/5, certificacion integral 0/5.
- No solicitar aplicacion todavia: continuar acumulando cambios desde iter4620.


## Corte 4623 — iteraciones 4620–4623
- 4620: DeleteFaucetToken protege cualquier auditoria administrativa por target, no solo token_create.
- 4621: DeleteTokenRegistration protege pendientes con auditoria administrativa o recibo admin_registration_review_results.
- 4622: pruebas focalizadas y regresiones historicas aprobadas (-count=2 y -count=3), go vet SQLite aprobado; no se ejecutaron SQLite integral ni race general.
- 4623: auditoria y documentos de continuidad actualizados; incremental acumulativo desde 4603 (base aplicada 4602).
- Pendiente: cierre transversal PX5.4 autoridad/concurrencia/revocacion/idempotencia; PX5.3 fallback/roles; PX5.1 API; PX5.2 Wallet real; PX6.1 RPC real; PX1; PX5.5 integral; 46 E2E externos.
- Estimacion conservadora global 82%, restante 18%; PX5.5 5/5 focales, 0/5 certificaciones integrales.
- No aplicar aun; seguir acumulando desde 4624.


## Corte 4626 — iteraciones 4624–4626
- 4624: DeleteCampaign preserva campañas con recibos de mutacion administrativa y recibos de allowlist aun sin audit log; pruebas de ambas clases, correccion de fixture request_hash, tres pasadas focales aprobadas.
- 4625: DeleteInvitationCode protege cualquier auditoria administrativa por target (no solo invitation_create); pruebas focalizadas y regresiones anteriores aprobadas dos pasadas.
- 4626: go vet SQLite aprobado; continuidad y auditoria actualizadas, ZIP acumulativo desde 4603 (base aplicada 4602).
- No ejecutar SQLite integral ni race general aqui; diferidos para usuario.
- Pendientes: PX5.4 cierre transversal de autoridad, concurrencia, revocacion, idempotencia y recuperacion; PX5.3 SQLite/fallback y roles; PX5.1 API; PX5.2 Wallet real; PX6.1 RPC real; PX1; PX5.5 integral; 46 E2E externos.
- Estimacion conservadora global 82%, restante 18%; PX5.5 focal 5/5, certificaciones integrales 0/5.
- No aplicar aun; continuar desde 4627.


## Corte 4629 — iteraciones 4627–4629
- 4627: DeleteFaucetToken ahora preserva tokens con recibos admin_token_request_results asociados por result_json.ID aun cuando falte admin_audit_logs; comprobacion atomica en DELETE.
- 4628: prueba de regresion TestRollback4627TokenReceiptWithoutAuditPreserved: recibo conserva token y rollback limpio sigue funcionando.
- 4629: pruebas focalizadas de rollback 4620/4621/4624/4625/4627 con -count=2 y 4620/4621/4627 con -count=3 aprobadas; go vet SQLite aprobado; ZIP verificado.
- No ejecutar SQLite integral ni race general aqui; diferidos para usuario.
- Pendientes: PX5.4 cierre transversal de autoridad, concurrencia, revocacion, idempotencia y recuperacion; PX5.3 SQLite/fallback y roles; PX5.1 API; PX5.2 Wallet real; PX6.1 RPC real; PX1; PX5.5 integral; 46 E2E externos.
- Estimacion conservadora global 82%, restante 18%; PX5.5 focal 5/5, certificaciones integrales 0/5.
- No aplicar aun; continuar desde 4630.


## Corte 4632 — iteraciones 4630–4632
- 4630: DeleteCampaign evita atomicamente compensar campañas con invitaciones, allowlist o requests dependientes; evita borrar estado persistido en cascada y la ventana entre consulta y DELETE.
- 4631: pruebas TestCampaign4630RollbackPreservesDependentInvitations y TestCampaign4631RollbackPreservesDependentAllowlist; rollback limpio sigue permitido.
- 4632: TestCampaign(4630|4631|4624|4617) -count=3 PASS, go vet SQLite PASS; ZIP acumulativo verificado.
- No ejecutar SQLite integral ni race general aqui; diferidos para usuario.
- Pendientes: PX5.4 cierre transversal autoridad/concurrencia/revocacion/idempotencia/recuperacion; PX5.3 SQLite/fallback/roles; PX5.1 API; PX5.2 Wallet real; PX6.1 RPC real; PX1; PX5.5 integral; 46 E2E externos.
- Global conservador 82%, restante 18%; PX5.5 focal 5/5, certificaciones integrales 0/5.
- No aplicar aun; continuar desde 4633.


## Corte 4634 — iteraciones 4633–4634
- 4633: DeleteFaucetToken protege atomicamente solicitudes persistidas (requests.token_id), ademas de auditorias, recibos, campanas y registros.
- 4634: prueba TestToken4633RollbackPreservesRequests valida preservacion de token referenciado y eliminacion de token sin dependencias; regresiones token 4627 y campanas 4630/4631, -count=3 PASS; go vet SQLite PASS.
- No ejecutar SQLite integral ni race general aqui; diferidos para usuario.
- Pendientes: PX5.4 cierre transversal autoridad/concurrencia/revocacion/idempotencia/recuperacion; PX5.3 SQLite/fallback/roles; PX5.1 API; PX5.2 Wallet real; PX6.1 RPC real; PX1; PX5.5 integral; 46 E2E externos.
- Global conservador 82%, restante 18%; PX5.5 focal 5/5, certificaciones integrales 0/5.
- No aplicar aun; continuar desde 4635.


## Corte 4637 — iteraciones internas 4635–4637
- 4635: DeleteCampaign protege recibos persistidos de invitacion con CampaignID aunque la fila de invitacion haya desaparecido; prueba de recibo huerfano y eliminacion limpia PASS.
- 4636: DeleteCampaign protege auditoria invitation_create cuyo detail referencia la campana aunque target sea el codigo y ya no exista invitacion; regresion PASS.
- 4637: pruebas focalizadas TestCampaign(4630|4631|4635|4636) -count=3 PASS, go vet SQLite PASS; empaquetado incremental acumulativo desde 4603.
- SQLite integral y race general diferidos para ejecucion local del usuario. PX5.4 y PX5.3 aun abiertos; global estimado 82%, restante 18%. No aplicar aun; siguiente 4638.


## Corte 4640 — iteraciones internas 4638–4640
- 4638: SetCampaignEnabled bloquea atomicamente la activacion de campanas con token de catalogo ausente, conservando el caso nativo legacy. TestCampaign4638 y regresiones PASS.
- 4639: TestCampaign4639 verifica rechazo de token ausente, activacion despues de registrar catalogo valido, y rechazo despues de eliminarlo. Pruebas focalizadas -count=3 PASS, go vet SQLite PASS.
- 4640: Auditoria estatica y tres documentos de continuidad actualizados, ZIP incremental acumulativo 4603-4640 verificado.
- Sin suite integral SQLite ni race general, diferidos al usuario. PX5.3/PX5.4 abiertos; 82% global estimado, 18% pendiente. No aplicar aun; siguiente 4641.


## Corte 4643 — iteraciones internas 4641–4643
- 4641: SetCampaignEnabled ahora exige tipo de catalogo native explicito; un tipo desconocido ya no habilita una campana. TestCampaign4641 PASS.
- 4642: TestCampaign4642 cubre catalogo deshabilitado, ERC20 y habilitacion native valida; regresiones TestCampaign4638/4639/4641/4642 -count=3 PASS, go vet SQLite PASS.
- 4643: Auditoria estatica y tres documentos de continuidad actualizados, ZIP incremental acumulativo 4603-4643 verificado.
- Suite SQLite integral y race general diferidos al usuario. PX5.3/PX5.4 aun abiertos; global 82% estimado, 18% pendiente. No aplicar aun; siguiente 4644.


## Corte 4646 — iteraciones 4644–4646
- 4644: regresion funcional reproducida: actualizacion directa de catalogo podia mutar token_type con campana activa. Se agrego CAS SQL para preservar token_type y token_address en los dos escritores UpdateFaucetToken y UpdateFaucetTokenWithAudit.
- 4645: regresion TestToken4644ActiveCampaignPreservesCatalogIdentity verifica rechazo directo y auditado, metadatos compatibles permitidos, cambios con campana desactivada. TestToken4644 PASS -count=2.
- 4646: regresiones Test(Token4644|Campaign464|Token4528) PASS -count=3 y go vet SQLite PASS. No se ejecutaron SQLite integral ni race general por acuerdo.
- PX5.3 y PX5.4 abiertos; avance estimado global 82%, pendiente 18%. Base aplicada 4602. ZIP acumulativo 4603-4646. No aplicar aun; siguiente 4647.


## Corte 4649 — iteraciones 4647–4649
- 4647: UpdateCampaign y updateCampaignAuditKey4402 ahora exigen atomicamente un token de catalogo existente, habilitado y de tipo native para habilitar campanas con token_id distinto de native/legacy vacio. Se cerraron dos rutas de activacion que no compartian el guard de SetCampaignEnabled.
- 4648: regresiones TestCampaign4647UpdateCannotActivateOrphanCatalog y TestCampaign4648UpdateRejectsDisabledOrUnknownCatalog verifican escritores directo/auditado, token ausente/deshabilitado/unknown/erc20 y activacion legitima despues del registro.
- 4649: Test(Campaign4647|Campaign4648|Campaign4402|Campaign4511) -count=3 PASS, seleccion ampliada Campaign4638/4639/4641/4642/4402/4511/4647 -count=3 PASS, go vet SQLite PASS. No SQLite integral ni race general (diferidos).
- Base aplicada 4602, incremental acumulativo 4603-4649. PX5.3 y PX5.4 abiertos; 82% global estimado y 18% pendiente. PX5.5 focal 5/5, certificaciones integrales 0/5. No aplicar aun; siguiente 4650.
- Pendientes de cierre: PX5.3 paridad SQLite/fallback y roles; PX5.4 revocacion, autoridad, concurrencia, idempotencia y recuperacion; PX5.1 API integral, PX5.2 Wallet real, PX6.1 RPC/EVM real, PX1 aceptacion, PX5.5 integral, 46 E2E externos.


## Corte 4652 — iteraciones 4650–4652
- 4650: SetFaucetTokenEnabled ahora exige tipo native o erc20 para habilitar un token. El guard se ejecuta atomicamente en UPDATE, evitando activar tipos desconocidos en esta ruta.
- 4651: regresion de revocacion: un token legacy con tipo desconocido puede deshabilitarse y no puede reactivarse hasta corregir el tipo. Se comprobo tambien activacion valida native/erc20.
- 4652: Test(Token4650|Token4651|Token4644|Campaign4647|Campaign4648) -count=3 PASS, go vet SQLite PASS. No SQLite integral ni race general (diferidos).
- Base aplicada 4602, incremental acumulativo 4603-4652. PX5.3 y PX5.4 abiertos; 82% global estimado y 18% pendiente. PX5.5 focal 5/5, certificaciones integrales 0/5. No aplicar aun; siguiente 4653.
- Pendientes de cierre: PX5.3 paridad SQLite/fallback y roles; PX5.4 revocacion, autoridad, concurrencia, idempotencia y recuperacion; PX5.1 API integral, PX5.2 Wallet real, PX6.1 RPC/EVM real, PX1 aceptacion, PX5.5 integral, 46 E2E externos.


## Corte 4655 — iteraciones 4653–4655
- 4653: CreateCampaign y CreateCampaignWithAudit exigen atomicamente un token existente, habilitado y de tipo native para crear campanas habilitadas con token de catalogo; mantienen excepcion historica para token_id vacio/native.
- 4654: regresiones para token ausente, deshabilitado, tipo unknown, erc20; ambos caminos rechazan y no persisten. Creacion deshabilitada sigue permitida; creacion habilitada con token valido pasa.
- 4655: TestCampaign(4653|4654|4647|4648|4638|4641) -count=3 PASS, go vet SQLite PASS. No SQLite integral ni race general (diferidos).
- Base aplicada 4602, incremental acumulativo 4603-4655. PX5.3 y PX5.4 abiertos; 82% global estimado y 18% pendiente. PX5.5 focal 5/5, certificaciones integrales 0/5. No aplicar aun; siguiente 4656.
- Pendientes de cierre: PX5.3 paridad SQLite/fallback y roles; PX5.4 revocacion, autoridad, concurrencia, idempotencia y recuperacion; PX5.1 API integral, PX5.2 Wallet real, PX6.1 RPC/EVM real, PX1 aceptacion, PX5.5 integral, 46 E2E externos.


## Corte 4658 — iteraciones 4656–4658
- 4656: CreateCampaign devuelve ErrAuthorityRevalidationRequired ante rechazo atomico de autoridad/catalogo, igual que CreateCampaignWithAudit; conserva errores reales de RowsAffected sin enmascararlos.
- 4657: nueva regresion TestCampaign4656CreateAuthorityErrorParity confirma error tipado en ambos caminos y ausencia de persistencia ante token inexistente.
- 4658: pruebas focalizadas de activacion/creacion -count=3 PASS, go vet SQLite PASS; auditoria y ZIP acumulativo actualizados.
- Base aplicada 4602, incremental acumulativo 4603-4658. PX5.3 y PX5.4 abiertos; 82% global estimado y 18% pendiente. PX5.5 focal 5/5, certificaciones integrales 0/5. No aplicar aun; siguiente 4659.
- Pendientes de cierre: PX5.3 paridad SQLite/fallback y roles; PX5.4 revocacion, autoridad, concurrencia, idempotencia y recuperacion; PX5.1 API integral, PX5.2 Wallet real, PX6.1 RPC/EVM real, PX1 aceptacion, PX5.5 integral, 46 E2E externos.
- Suite SQLite integral y race general diferidos a validacion local del usuario.


## Corte 4661 — iteraciones 4659–4661
- 4659: SQLiteReadAdminService.UpdateCampaign rechaza ErrAtomicAuditRequired si hay CampaignStore persistido pero falta campaignUpdateStore; elimina el fallback a memoria que producia divergencia de estado.
- 4660: regresion TestAdmin4659CampaignReaderWithoutWriterFailsClosed cubre actualizacion ordinaria y con clave, repeticion, lectura persistida inalterada; regresiones 4021, 4078 y 4481 PASS -count=3.
- 4661: go vet ./cmd/scavium-faucet/internal/admin PASS; auditoria y documentos de continuidad actualizados, ZIP acumulativo 4603-4661 verificado.
- Ultima base aplicada 4602. No aplicar todavia; proximo corte 4662. PX5.3 (paridad SQLite/fallback y roles) sigue abierto, al igual que PX5.4. Avance global estimado 82%, pendiente 18%. PX5.5 pruebas focalizadas 5/5, certificaciones integrales 0/5.
- Pendientes: PX5.3 paridad SQLite/fallback y roles; PX5.4 revocacion transversal, autoridad, concurrencia, idempotencia y recuperacion; PX5.1 API integral, PX5.2 Wallet real, PX6.1 RPC/EVM real, PX1 aceptacion y snapshots, PX5.5 integral, 46 E2E externos. SQLite integral y race general diferidos para ejecucion local.


## Corte 4664 — iteraciones 4662–4664
- 4662: los caminos persistidos CreateCampaign, UpdateCampaign y DisableCampaign sin escritura y auditoria atomicas rechazan ErrAtomicAuditRequired. Se elimina el rollback de mejor esfuerzo como sustituto de atomicidad.
- 4663: CreateInvitationCode y AddAllowlistEntry persistidos tambien exigen auditoria transaccional; los adaptadores incompletos fallan cerrados.
- 4664: pruebas nuevas TestAdmin4662PersistentCampaignMutationsRequireAtomicAudit y TestAdmin4663InvitationAndAllowlistRequireAtomicAudit comprueban ausencia de mutaciones; regresiones TestAdmin(4662|4663|4659|4021|4078) PASS -count=3; go vet del paquete admin PASS.
- Subbloque: mutaciones administrativas persistidas sin audit atomico, corregido y validado focalmente. No implica certificacion integral PX5.3/PX5.4. Base aplicada 4602, incremental acumulativo 4603-4664, NO aplicar aun.
- Estimacion global 82%, restante 18%; PX5.5 focal 5/5, certificacion integral 0/5. Siguen abiertos PX5.3 paridad SQLite/fallback y roles, PX5.4 revocacion, autoridad y concurrencia, PX5.1 API, PX5.2 Wallet, PX6.1 RPC real, PX1 aceptacion, PX5.5 integral, 46 E2E externos. SQLite integral y race general diferidos para ejecucion local.


## Corte 4667 — Implementacion 26.4665-4667
Base aplicada: 4602. Incremental acumulativo: 4603-4667.
- 4665: CreateToken, UpdateToken y DisableToken en adaptadores persistidos requieren escritor de auditoria atomico. Se retiraron mutaciones con compensacion posterior.
- 4666: test token_atomic_iter4665_test.go cubre rechazo seguro sin mutaciones en catalogo persistido.
- 4667: pruebas focalizadas -count=3 y go vet admin correctos.
- Proximo: revisar paridad SQLite/fallback y roles, revocacion transversal, concurrencia y autoridad; no ejecutar suite integral SQLite ni race general aqui.
- PX5.3 y PX5.4 abiertos. Global estimado 82%; pendiente 18%. No aplicar aun.


## Corte 4670 — Implementacion 26.4668-4670
Base aplicada 4602. Incremental acumulativo 4603-4670.
- 4668: ListCampaigns, ListTokens y ListTokenRegistrations rechazan fallback silencioso si existe auditoria persistida pero faltan capacidades de lectura.
- 4669: misma garantia para ListOwnerCampaigns; pruebas de adaptador parcial y fallback en memoria.
- 4670: pruebas focalizadas -count=3 y go vet admin correctos.
- Pendiente PX5.3: paridad de restantes interfaces, roles y aceptacion; PX5.4: revocacion, autoridad y concurrencia. Global estimado 82%; pendiente 18%. No aplicar aun. SQLite integral y race general diferidos para ejecucion local.


## Corte 4673 — Implementacion 26.4671-4673
Base aplicada 4602. Incremental acumulativo 4603-4673.
- 4671: RuntimePolicy rechaza fallback silencioso con adaptador auditado persistido incompleto; prueba de error y memoria genuina.
- 4672: BlocklistList rechaza fallback silencioso con adaptador auditado persistido incompleto; prueba de error y memoria genuina.
- 4673: pruebas focalizadas -count=3 y go vet admin correctos.
- PX5.3: seis consultas administrativas protegidas contra lecturas de fallback en adaptadores persistidos parciales. Quedan interfaces restantes y roles. PX5.4: revocacion, autoridad y concurrencia. Global estimado 82%; pendiente 18%. No aplicar aun. SQLite integral y race general diferidos para ejecucion local.


## Corte 4676 — Implementacion 26.4674-4676
Base aplicada 4602. Incremental acumulativo 4603-4676.
- 4674: RecentAuditLog falla cerrado si existe ReadStore persistido pero no AuditStore; evita devolver auditoria temporal como durable. Regresion de lectura y memoria legitima.
- 4675: appendAudit rechaza escritura de auditoria no durable en adaptador persistido sin AuditStore; regresion de no-publicacion y memoria legitima.
- 4676: pruebas focalizadas de auditoria, campanas y tokens -count=3 correctas; go vet admin correcto; paquete verificado.
- PX5.3: lectura y escritura de auditoria con adaptador persistido parcial protegidas. Restan interfaces y roles; PX5.4: revocacion transversal, concurrencia, idempotencia y recuperacion. Global estimado 82%; pendiente 18%. No aplicar aun. SQLite integral y race general diferidos para ejecucion local.


## Corte 4679 — iteraciones 4677–4679
- 4677: autoridad de propietario contra catalogo transitorio: un adaptador persistido con AuditStore pero sin FaucetTokenCatalogStore ahora rechaza autorizar tokens exclusivamente en memoria.
- 4678: regresion TestAdmin4677PersistentOwnerCannotAuthorizeTransientToken: persistencia parcial rechazada; modo exclusivamente en memoria preservado.
- 4679: pruebas focalizadas TestAdmin(4677|4674|4675|4668|4659) -count=3 y go vet ./cmd/scavium-faucet/internal/admin aprobados. Suite integral SQLite y race general diferidos para ejecucion local.
- Hito focalizado: validacion de autoridad del propietario frente a adaptador persistido incompleto. PX5.3 y PX5.4 generales permanecen abiertos.
- Base aplicada: 4602. ZIP acumulativo: 4603-4679. Proxima iteracion: 4680. No aplicar aun; aguardar cierres mas amplios. Estimacion global 82% completo, 18% pendiente (sin cambio cuantitativo verificable).


## Corte 4683 — iteraciones 4680–4683
- 4680: ListOwnerCampaigns, UpdateOwnerCampaign y DisableOwnerCampaign validan contexto nulo/cancelado antes de consultar fallback o ejecutar operaciones de escritura.
- 4681: regresiones TestAdmin4680OwnerReadWriteRejectNilContext y TestAdmin4681OwnerReadWriteRejectCanceledContext.
- 4682: ReviewTokenRegistration valida contexto nulo/cancelado antes de acceder al adaptador; regresion TestAdmin4682RegistrationReviewRejectsInvalidContext.
- 4683: pruebas focalizadas TestAdmin(4680|4681|4682|4677|4674|4675|4668|4669|4671|4672) -count=3 y go vet ./cmd/scavium-faucet/internal/admin aprobados. Pruebas integrales SQLite y race general diferidas para el usuario.
- Hito focalizado: validacion temprana de cancelacion en consultas/mutaciones de propietario y revision de registros. PX5.3 y PX5.4 generales permanecen abiertos; faltan roles, revocacion transversal, concurrencia, idempotencia y recuperacion.
- Base aplicada: 4602. ZIP acumulativo 4603-4683. Proxima iteracion: 4684. No aplicar aun; esperar cierres generales. Avance global estimado 82%, pendiente 18%, sin nueva medicion objetiva.


## Corte 4686 — iteraciones 4684–4686
- 4684: preflight de contexto nulo/cancelado en RetryClaim, CancelClaim, BlocklistList, BlocklistWithAuditKey, BlocklistAdd, BlocklistRemove, SetRuntimePolicy, ClearRuntimePolicy y CreateOwnerCampaign. Pruebas sobre adaptador persistido parcial y fallback en memoria.
- 4685: preflight en EnableVerifiedToken, EnableVerifiedCampaign, sus variantes keyed, SetMode y SetModeWithAuditKey; cancelaciones se rechazan antes de adquirir bloqueos o iniciar RPC. Regresiones focalizadas.
- 4686: TestAdmin(4684|4685|4680|4681|4682|4677|4674|4675) -count=3 y go vet ./cmd/scavium-faucet/internal/admin: PASS. No se ejecutaron SQLite integral ni race general, diferidas para el usuario.
- Subbloque focalizado: validacion de contextos administrativos de lectura, escritura, activacion y modo. No se certifican roles ni revocacion transversal; PX5.3 y PX5.4 generales siguen abiertos.
- Base aplicada 4602, incremental acumulativo 4603-4686, proxima iteracion 4687. No aplicar aun; esperar cierre general. Estimacion historica 82% completado, 18% pendiente (no recalculada).


## Corte 4690 — iteraciones 4687–4690
- 4687: se implementa RoleAuthMiddleware con credenciales separadas admin/operator/viewer y autorizacion restrictiva por metodo/ruta; se mantiene TokenAuthMiddleware como compatibilidad con rol admin. Credenciales duplicadas entre roles fallan cerradas.
- 4688: pruebas de matriz de permisos, autenticacion y roles en contexto.
- 4689: Dependencies.AdminRoleTokens opcional conecta el middleware al router HTTP; cuando no se configura conserva el AdminToken existente. Prueba de integracion HTTP.
- 4690: se corrigen pruebas iniciales, se ejecutan Test(Admin4687|Admin4688|Admin4689|TokenAuthMiddleware) -count=3 en admin/httpapi y go vet en ambos paquetes: PASS.
- Hito focalizado: enforcement HTTP de roles con opt-in; pendiente cableado de configuracion de despliegue y verificacion transversal, por tanto PX5.3 no cerrado.
- Se difieren SQLite integral y race general a la ejecucion local del usuario. Base aplicada 4602, ZIP acumulativo 4603-4690; siguiente 4691. No aplicar aun. Avance historico 82%, pendiente 18%, sin recalculo objetivo.


## Corte 4694 — iteraciones 4691–4694
- 4691: configuración SCAVIUM_FAUCET_ADMIN_OPERATOR_TOKEN y SCAVIUM_FAUCET_ADMIN_VIEWER_TOKEN; cableado desde app al middleware HTTP. Mantiene el token admin previo y el comportamiento legacy sin roles adicionales.
- 4692: regresión de permisos en aplicación arrancada: viewer solo lectura, operator no modifica modo, admin conserva acceso y credenciales erróneas se rechazan.
- 4693: prueba de credenciales duplicadas entre admin/viewer: rechazo HTTP 401.
- 4694: prueba de lectura y normalización de variables de entorno; tres pasadas de pruebas focalizadas en app/config/httpapi/admin y go vet de esos paquetes: PASS.
- Hito focalizado: roles HTTP configurables y conectados al arranque; faltan auditoría transversal de rutas, persistencia/revocación y validación integral antes de cerrar PX5.3.
- SQLite integral y race general diferidos para ejecución local. Base aplicada 4602, ZIP acumulativo 4603-4694; siguiente 4695. No aplicar todavía. Estimación histórica 82% completo, 18% pendiente sin recalcular.


## Corte 4697 — iteraciones 4695–4697
- 4695: matriz transversal de permisos administrativos, lectura de recursos, rechazo de mutaciones para viewer/operator y excepciones operator exclusivamente retry/cancel.
- 4696: rechazo de identificadores ambiguos (segmentos punto, punto-punto y espacios extremos) en permisos operativos; tres pasadas focalizadas admin/httpapi y go vet: PASS.
- 4697: auditoría y empaquetado acumulativo. SQLite integral y race general diferidos para ejecución local.
- PX5.3 y PX5.4 abiertos; falta verificación integral de rutas, revocación, concurrencia, idempotencia, recuperación, SQLite/fallback y E2E.
- Base aplicada 4602, ZIP acumulativo 4603-4697; siguiente 4698. No aplicar todavía. Estimación histórica 82% completo, 18% pendiente sin recalcular.


## Corte 4700 — iteraciones 4698–4700
- 4698: validación estricta de identificadores de claims en permisos operator: alfanuméricos ASCII, guion y guion bajo, máximo 256; rechazo de segmentos ambiguos y codificaciones.
- 4699: regresiones de integración HTTP para identificadores inseguros y conservación de permisos para identificadores válidos.
- 4700: pruebas focalizadas admin/httpapi, go vet, auditoría y empaquetado acumulativo.
- PX5.3/PX5.4 abiertos. No aplicar todavía. SQLite integral y race general diferidos para ejecución local.
- Base aplicada 4602, ZIP acumulativo 4603-4700; siguiente 4701. Estimación histórica 82% completo, 18% pendiente sin recalcular.


## Corte 4703 — iteraciones 4701–4703
- 4701: preflight de contexto nulo/cancelado en cuatro operaciones administrativas con clave: update/disable campaign, add allowlist y disable owner campaign.
- 4702: claves de idempotencia no vacías, trim y límite 128 en update/disable campaign y add allowlist; regresiones de contexto y claves.
- 4703: tres pasadas focalizadas y go vet admin correctos; auditoría y empaquetado. No se ejecutó SQLite integral ni race general.
- PX5.3/PX5.4 abiertos; priorizar pruebas de concurrencia y revocación transversal. No aplicar todavía.
- Base aplicada 4602, ZIP acumulativo 4603-4703; siguiente 4704. Estimación histórica 82% completo, 18% pendiente, sin recalcular.


## Corte 4706 — iteraciones 4704–4706
- 4704: regresión de concurrencia SQLite entre activación de campaña y revocación de token; veinte intercalaciones por ejecución sin campaña habilitada con token revocado.
- 4705: regresión de ciclo de revocación, rechazo de reactivación y recuperación posterior.
- 4706: tres pasadas focalizadas de TestRevocation4704, TestRevocation4705 y TestToken4650/4651; go vet SQLite correcto. Sin modificaciones de lógica productiva en este corte; se agrega cobertura funcional.
- SQLite integral y race general diferidos para ejecución local. PX5.3 y PX5.4 siguen abiertos. No aplicar todavía.
- Base aplicada 4602, ZIP acumulativo 4603-4706; siguiente 4707. Estimación histórica 82% completo, 18% pendiente, sin recalcular.


## Corte 4709 — iteraciones 4707–4709
- 4707: prueba de concurrencia de activación de campaña y revocación de token desde dos Store independientes contra un archivo SQLite compartido (30 intercalaciones).
- 4708: prueba de revocación persistente y reapertura de conexión; se rechaza activación tras revocación y se permite después de recuperación autorizada.
- 4709: tres pasadas focalizadas de TestRevocation4704/4705/4707/4708 y TestToken4650/4651; go vet SQLite correcto. Sin cambios productivos: cobertura adicional de PX5.4.
- SQLite integral y race general diferidos para ejecución local. Aún faltan procesos OS independientes, recuperación ante SIGKILL, revocación transversal, autoridad y E2E. PX5.3 y PX5.4 abiertos. No aplicar todavía.
- Base aplicada 4602, ZIP acumulativo 4603-4709; siguiente 4710. Estimación histórica 82% completo, 18% pendiente, no recalculada.


## Corte 4712 — iteraciones 4710–4712
- 4710: regresión real multiproceso con dos procesos OS independientes y pools SQLite distintos, 12 intercalaciones por ejecución entre activación de campaña y revocación de token; se comprueba invariante persistida. Dos pasadas iniciales aprobadas.
- 4711: regresión de salida abrupta del proceso revocador después del commit (os.Exit sin Close), seguida de reapertura y rechazo de activación. No equivale a SIGKILL durante transacción.
- 4712: tres pasadas de TestRevocation4704/4705/4707/4708/4710/4711 aprobadas; go vet SQLite aprobado; documentación y ZIP acumulativo. Cambios limitados a pruebas y documentación, sin cambios de lógica productiva.
- PX5.4: concurrencia entre procesos OS y durabilidad post-commit validadas focalmente; siguen pendientes SIGKILL durante transacción, recuperación ante fallos, autoridad/revocación transversal, idempotencia, integrales y E2E. PX5.3 sigue abierto.
- SQLite integral y race general diferidos para ejecución local. Base aplicada 4602, ZIP acumulativo 4603-4712; siguiente 4713. No aplicar todavía. Estimación histórica 82% completo, 18% pendiente, no recalculada.


## Corte 4715 — iteraciones 4713–4715
- 4713: regresión multiproceso con SIGKILL durante transacción SQLite no confirmada: hijo actualiza token y campaña, anuncia preparación, padre envía SIGKILL y reabre conexión. Tres interrupciones por pasada. Verifica rollback de ambos cambios y posibilidad de operar después.
- 4714: regresión conjunta con escenarios de concurrencia multiproceso y durabilidad post-commit (4704/4705/4707/4708/4710/4711/4713); tres pasadas aprobadas, go vet SQLite aprobado.
- 4715: auditoría y empaquetado acumulativo. Cambios en pruebas y documentación, no en lógica productiva.
- PX5.4: SIGKILL antes de commit, rollback y reanudación focalmente validados; faltan revocación transversal, autoridad bajo concurrencia y fallos en otros puntos, idempotencia integral y E2E. PX5.3 sigue abierto.
- Suite SQLite integral y race general diferidos para ejecución local. Base aplicada 4602, ZIP acumulativo 4603-4715; siguiente 4716. No aplicar todavía. Estimación histórica 82% completo, 18% pendiente, no recalculada.


## Corte 4718 — iteraciones 4716–4718
- 4716: prueba de revocación transversal por UpdateFaucetToken y UpdateFaucetTokenWithAudit con campaña activa. Ambas rutas rechazan deshabilitar token activo; tras desactivar campaña, la revocación se confirma y bloquea reactivación.
- 4717: prueba de carrera entre actualización de catálogo y activación de campaña desde dos conexiones SQLite independientes, 20 intercalaciones por pasada; invariante persistida validada.
- 4718: regresiones 4704/4705/4707/4708/4710/4711/4713/4716/4717 y 4650/4651 en dos pasadas; go vet SQLite aprobado; auditoría y empaquetado. Pruebas nuevas, sin modificación productiva.
- Hito focalizado: revocación transversal por rutas de catálogo, validada. PX5.4 GENERAL ABIERTO: autoridad por rutas administrativas restantes, idempotencia transversal, recuperación y aceptación externa. PX5.3 GENERAL ABIERTO: paridad SQLite/fallback, roles y rutas.
- Suite SQLite integral y race general diferidos para ejecución local. Base aplicada 4602, ZIP acumulativo 4603-4718; siguiente 4719. No aplicar todavía. Estimación histórica 82% completo, 18% pendiente, no recalculada.


## Corte 4722 — iteraciones 4719–4722
- 4719: regresión de eliminación de token referenciado por campaña activa o inactiva; se permite eliminación después de retirar campaña sin dependencias.
- 4720: regresión de compensación: una campaña con auditoría persistida no puede eliminarse.
- 4721: corrección productiva de SetCampaignEnabled y SetFaucetTokenEnabled: propagar errores de RowsAffected en lugar de ignorarlos.
- 4722: dos pasadas de regresiones focalizadas 4704/4705/4707/4708/4710/4711/4713/4716/4717/4719/4720; go vet SQLite aprobado; documentación y empaquetado.
- Subhito: eliminación referencial y protección de auditoría validados focalmente. PX5.4 y PX5.3 generales siguen abiertos. Falta paridad SQLite/fallback, autoridad de otras rutas, idempotencia transversal, recuperación y aceptación externa.
- Suite SQLite integral y race general diferidos para ejecución local. Base aplicada 4602, ZIP acumulativo 4603-4722; siguiente 4723. No aplicar todavía. Estimación histórica 82% completo, 18% pendiente, no recalculada.


## Corte 4725 — iteraciones 4723–4725
- 4723: protección productiva contra contextos nil/cancelados en CreateCampaign, DisableCampaign, CreateToken, UpdateToken y DisableToken del adaptador SQLiteReadAdminService, antes de tocar almacenamiento persistido o fallback. Regresión nueva con ambas implementaciones.
- 4724: mismo preflight para UpdateCampaign sin clave (vía updateCampaignKey4402), y eliminación de validación redundante de clave en UpdateCampaignKey4402. Se amplió regresión a seis mutaciones.
- 4725: tres pasadas de TestAdmin(4723|4665|4662), suite completa del paquete admin PASS, go vet admin PASS, documentación y ZIP acumulativo.
- Subhito cerrado focalmente: preflight consistente para seis mutaciones SQLite/fallback; PX5.3 general sigue abierto, faltan equivalencia funcional, roles y rutas restantes. PX5.4 abierto: revocación transversal, idempotencia integral, autoridad y recuperación restante.
- Pruebas SQLite integral y race general diferidas para usuario. Base aplicada 4602, ZIP acumulativo 4603-4725; siguiente 4726. No aplicar todavía. Estimación histórica 82% completo, 18% pendiente, no recalculada.


## Corte 4728 — iteraciones 4726–4728
- 4726: corregida autoridad del fallback en campañas habilitadas: rechaza tokens de catálogo conocidos deshabilitados o ERC20, en creación y actualización.
- 4727: regresión nueva con deshabilitación, reactivación, ERC20 y token nativo; tres pasadas PASS. Suite admin completa y go vet admin PASS después de corrección de compatibilidad.
- 4728: auditoría y empaquetado acumulativo. Hallazgo abierto: el fallback conserva compatibilidad histórica con token IDs personalizados no registrados, mientras SQLite exige token nativo registrado para IDs personalizados. Requiere decisión/migración explícita, no se declara paridad completa.
- Base aplicada 4602, ZIP acumulativo 4603-4728; siguiente 4729. No aplicar todavía. Estimación histórica 82% completo, 18% pendiente, no recalculada. SQLite integral y race general diferidas para el usuario.


## Corte 4731 — iteraciones 4729–4731
- 4729: corregida autoridad del fallback UpdateToken: campañas activas bloquean cambio de tipo/dirección y deshabilitación del token; detectado mediante regresión inicialmente FAIL y luego PASS.
- 4730: pruebas de cambio de tipo, dirección, deshabilitación, actualización segura de metadatos y recuperación posterior a desactivar campaña.
- 4731: suite completa admin y go vet admin PASS; regresiones focalizadas en múltiples pasadas; empaquetado acumulativo.
- Política de IDs personalizados sin registrar y paridad completa SQLite/fallback continúan pendientes. Rutas owner ERC20 requieren análisis de compatibilidad antes de endurecerse.
- Base aplicada 4602, ZIP acumulativo 4603-4731; siguiente 4732. No aplicar todavía. Estimación histórica 82% completo, 18% pendiente, no recalculada. SQLite integral y race general diferidas para el usuario.


## Corte 4734 — iteraciones 4732–4734
- 4732: fallback UpdateOwnerCampaign rechaza ExpectedUpdatedAt no vacío con ErrAtomicAuditRequired: no puede aplicar CAS, evitando escritura silenciosa sin comparación. Regresión verifica estado intacto y actualización sin CAS posterior.
- 4733: creación owner SQLite/fallback rechaza ExpectedUpdatedAt no vacío (ErrInvalidCampaign); creación no tiene versión anterior. Regresión nueva.
- 4734: suite admin completa PASS, regresiones focalizadas tres pasadas PASS, go vet admin PASS, auditoría y ZIP acumulativo verificado.
- Base aplicada 4602, ZIP acumulativo 4603-4734; siguiente 4735. No aplicar todavía. Estimación histórica 82% completo, 18% pendiente (no recalculada). SQLite integral y race general diferidas para el usuario.
- PX5.3 sigue abierto: paridad SQLite/fallback, tokens personalizados no registrados, roles y rutas restantes. PX5.4 sigue abierto: revocación y autoridad transversal, idempotencia integral, recuperación y aceptación externa. PX5.1 API, PX5.2 Wallet, PX6.1 RPC/EVM, PX1 snapshots, PX5.5 certificaciones y 46 E2E externos pendientes.


## Corte 4737 — iteraciones 4735–4737
- 4735: siete puntos de entrada de mutación de catálogo (CreateToken, UpdateToken, DisableToken en memoria y SQLite, además de CreateTokenWithKey SQLite) rechazan actor vacío o solo espacios antes de mutar o auditar; normalizan actor con TrimSpace.
- 4736: dos regresiones de actor obligatorio en memoria y fachada SQLite, comprobando que rechazos no alteran estado y no alcanzan adaptadores. Una primera compilación de la prueba falló por firma ListTokens y fue corregida. Cinco pasadas focalizadas PASS; suite admin completa PASS; go vet admin PASS.
- 4737: auditoría y empaquetado acumulativo verificado. Base aplicada 4602, ZIP 4603-4737; próximo 4738. No aplicar todavía. Estimación histórica 82% completo y 18% pendiente (no recalculada). SQLite integral y race general diferidas para el usuario.
- PX5.3 sigue abierto: paridad SQLite/fallback, tokens personalizados no registrados, roles y rutas restantes. PX5.4 abierto: revocación y autoridad transversal, idempotencia integral, recuperación y aceptación externa. PX5.1 API, PX5.2 Wallet, PX6.1 RPC/EVM, PX1 snapshots, PX5.5 certificaciones y 46 E2E externos pendientes.


## Corte 4740 — iteraciones 4738–4740
- 4738: creación y actualización de campañas en fallback y fachada SQLite exigen actor atribuible (TrimSpace, rechazo vacío) antes de mutar o auditar.
- 4739: deshabilitación de campañas en memoria, SQLite y clave idempotente; activación verificada SQLite normal y con clave rechazan actor vacío antes de acceder al estado o autoridad RPC. Nueve puntos de entrada endurecidos en total.
- 4740: cinco pasadas focalizadas PASS; suite completa del paquete admin PASS; go vet admin PASS. Se agregan regresiones de actor obligatorio en rutas de campañas. ZIP acumulativo desde la base aplicada 4602. No aplicar todavía.
- Estimación histórica: 82% global, 18% pendiente (sin recalcular). PX5.3 abierto: paridad SQLite/fallback, tokens personalizados no registrados, roles y rutas restantes. PX5.4 abierto: revocación y autoridad transversal, idempotencia integral, recuperación y aceptación externa. PX5.1 API, PX5.2 Wallet, PX6.1 RPC/EVM, PX1 snapshots, PX5.5 certificaciones y 46 E2E externos pendientes. Suite SQLite integral y race general diferidas para el usuario. Próximo 4741.


## Corte 4744 — iteraciones 4741–4744
- 4741: CreateTokenWithKey normaliza y valida clave de replay no vacía, máximo 128 bytes, antes del adaptador; regresión específica.
- 4742: ReviewTokenRegistrationWithAuditKey4306 exige actor atribuible y clave de replay acotada; regresión específica.
- 4743: DisableOwnerCampaignKey normaliza actor, ID y clave, rechaza ID vacío y clave inválida antes del adaptador; regresión específica.
- 4744: pruebas nuevas 3 pasadas PASS; suite completa del paquete admin PASS; regresiones focalizadas 5 pasadas PASS; go vet admin PASS. ZIP acumulativo desde la base aplicada 4602. No aplicar todavía.
- Estado: subhito de preflight de idempotencia/trazabilidad de estas rutas cubierto; PX5.3 y PX5.4 generales abiertos. Estimación histórica 82% global, 18% pendiente (sin recalcular). PX5.3: paridad SQLite/fallback, política de tokens personalizados, roles/rutas. PX5.4: autoridad transversal, idempotencia integral, recuperación restante. PX5.1 API, PX5.2 Wallet, PX6.1 RPC/EVM, PX1 snapshots, PX5.5 certificaciones y 46 E2E externos pendientes. Suite SQLite integral y race general diferidas para el usuario. Próximo 4745.


## Corte 4747 — iteraciones 4745–4747
- 4745: las rutas generales CreateCampaign y UpdateCampaign de SQLite/fallback rechazan RequestKey y ExpectedUpdatedAt en el cuerpo cuando no pueden ofrecer replay o CAS. La ruta keyed explícita conserva su contrato separado. Evita aceptación silenciosa de precondiciones.
- 4746: regresiones para ambas implementaciones y verificación de que el rechazo conserva el estado existente. Cinco pasadas focalizadas PASS; suite completa admin PASS; go vet admin PASS.
- 4747: auditoría y empaquetado acumulativo desde la base aplicada 4602. No aplicar todavía.
- Estado: subhito de rechazo de precondiciones no soportadas cubierto; PX5.3 y PX5.4 generales abiertos. Estimación histórica 82% global, 18% pendiente (sin recalcular). PX5.3: paridad SQLite/fallback, política de tokens personalizados, roles/rutas. PX5.4: autoridad transversal, idempotencia integral, recuperación restante. PX5.1 API, PX5.2 Wallet, PX6.1 RPC/EVM, PX1 snapshots, PX5.5 certificaciones y 46 E2E externos pendientes. Suite SQLite integral y race general diferidas para el usuario. Próximo 4748.


## Corte 4750 — iteraciones 4748–4750
- 4748: defecto reproducido en fallback: UpdateToken rechazaba actualizar metadatos de token ERC-20 con campaña de propietario activa, aunque tipo/direccion/habilitacion no cambiaran. Se elimina el guard redundante Type != Native, manteniendo rechazo de revocacion y cambio de tipo/direccion. Prueba inicial FAIL, luego PASS cinco pasadas.
- 4749: regresion concurrente entre actualizacion segura y revocacion, 30 intercalaciones por pasada, cinco pasadas PASS; suite completa del paquete admin PASS y go vet admin PASS.
- 4750: auditoria y empaquetado acumulativo desde la base aplicada 4602. No aplicar todavia.
- Subhito cerrado focalmente: metadatos ERC-20 de propietario actualizables sin relajar revocacion ni autoridad. PX5.3 y PX5.4 generales abiertos. Estimacion historica 82% global, 18% pendiente (sin recalcular). PX5.3: paridad SQLite/fallback, politica de tokens personalizados no registrados, roles/rutas. PX5.4: autoridad transversal, idempotencia integral, recuperacion restante. PX5.1 API, PX5.2 Wallet, PX6.1 RPC/EVM, PX1 snapshots, PX5.5 certificaciones y 46 E2E externos pendientes. Suite SQLite integral y race general diferidas para el usuario. Proximo 4751.


## Corte 4753 — iteraciones 4751–4753
- 4751: correccion productiva en InMemoryAdminService.UpdateToken: una campaña activa impide modificar OwnerAddress del token, ademas de Enabled/Type/Address. Regresion comprueba rechazo sin mutacion, actualizacion de metadatos permitida y transferencia posterior a desactivacion.
- 4752: prueba concurrente de transferencia de propietario y activacion de campaña, 50 intercalaciones por pasada, cinco pasadas PASS; suite completa del paquete admin PASS y go vet admin PASS.
- 4753: auditoria y empaquetado acumulativo desde la base aplicada 4602. No aplicar todavia.
- Subhito cerrado focalmente: vinculacion de propietario de token con campaña activa en fallback y su concurrencia. PX5.3 y PX5.4 generales abiertos. Estimacion historica 82% global, 18% pendiente (sin recalcular). PX5.3: paridad SQLite/fallback, politica de tokens personalizados no registrados, roles/rutas. PX5.4: autoridad transversal, idempotencia integral, recuperacion restante. PX5.1 API, PX5.2 Wallet, PX6.1 RPC/EVM, PX1 snapshots, PX5.5 certificaciones y 46 E2E externos pendientes. Suite SQLite integral y race general diferidas para el usuario. Proximo 4754.


## Corte 4757 — iteraciones 4754–4757
- 4754: regresion de transferencia de token tras desactivar campana; antiguo propietario no puede reactivar y nuevo propietario no puede apropiarse de campana ajena.
- 4755: regresion concurrente entre transferencia de catalogo y reactivacion de campana, 40 intercalaciones por pasada; no se permite campana activa con propietario incompatible.
- 4756: regresion de cancelacion de mutaciones de propietario; sin cambios persistidos en fallback. Pruebas focalizadas -count=3 PASS, suite completa admin PASS, go vet admin PASS.
- 4757: documentacion, auditoria y empaquetado acumulativo desde la base aplicada 4602. No hay cambios productivos en este corte; subhito de autoridad en fallback validado focalmente, no cierre general.
- Estimacion historica: 82% global, 18% pendiente, sin recalcular. PX5.3: paridad SQLite/fallback, politica de tokens personalizados no registrados, roles/rutas. PX5.4: autoridad transversal, idempotencia integral, recuperacion restante. PX5.1 API, PX5.2 Wallet, PX6.1 RPC/EVM, PX1 snapshots, PX5.5 certificaciones y 46 E2E externos pendientes. Suite SQLite integral y race general diferidas para el usuario. Proximo 4758.


## Corte 4760 — iteraciones 4758–4760
- 4758: correccion productiva en InMemoryAdminService.UpdateToken: conservar Source del token anterior, sin sobrescribir la procedencia wallet_registration por admin durante actualizaciones de metadatos. Regresion TestCatalog4758FallbackPreservesRegistrationProvenance.
- 4759: regresion TestCatalog4759SQLiteFallbackPreservesProvenance a traves de la fachada SQLiteReadAdminService sin catalogo persistido; verifica misma procedencia.
- 4760: cinco pasadas de TestCatalog475[89] y regresiones de propietario TestOwner475[12456] PASS; suite completa del paquete admin PASS; go vet admin PASS. No se ejecutaron SQLite integral ni race general, diferidas a pruebas locales. ZIP incremental acumulativo desde la base aplicada 4602.
- Subhito cerrado focalmente: procedencia del catalogo inmutable en actualizaciones fallback y fachada. No cierre general PX5.3/PX5.4. Pendientes: paridad SQLite/fallback restante y politica de tokens personalizados no registrados, roles/rutas; idempotencia integral, autoridad transversal y recuperacion; PX5.1 API, PX5.2 Wallet, PX6.1 RPC/EVM, PX1 aceptacion/snapshots, PX5.5 certificaciones y 46 E2E externos. Estimacion historica 82% global, 18% pendiente (no recalculada). Proximo 4761; no aplicar aun.


## Corte 4763 — iteraciones 4761–4763
- 4761: corrección productiva de SQL en UpdateFaucetToken y updateFaucetTokenWithAuditKey: se preserva owner_address cuando existen campañas activas, en paridad con fallback.
- 4762: regresión de concurrencia entre conexiones SQLite: transferencia de propietario frente a actualización auditada de metadatos con campaña activa. Se descartó la expectativa incorrecta de prohibir la activación de una campaña pública después de una transferencia válida con campaña deshabilitada.
- 4763: tres pasadas de TestOwner4761/4762 y go vet SQLite aprobados; paquete acumulativo verificado.
- Subhito cerrado focalmente: bloqueo de transferencia del propietario de token con campaña activa en actualizaciones SQLite directas y auditadas.
- Pendiente PX5.3: paridad restante SQLite/fallback, tokens personalizados no registrados, roles y rutas administrativas. PX5.4: autoridad e idempotencia transversal, recuperación y aceptación externa. PX5.1/PX5.2/PX6.1/PX1/PX5.5/E2E siguen abiertos.
- Pruebas integrales SQLite y race general diferidas para ejecución local. Avance global estimado histórico 82%, pendiente 18%, sin recálculo. No aplicar todavía; siguiente iteración 4764.


## Corte 4768 — iteraciones 4764–4768
- 4764: corregido fallback campaignTokenAllowedLocked: las campañas activas requieren token personalizado registrado, habilitado y de tipo native, en paridad con los predicados SQL. Borradores deshabilitados siguen permitidos.
- 4765: regresiones de token nativo integrado, token nativo personalizado habilitado y token deshabilitado. Ajuste del fixture histórico iter3998 a token native para preservar su objetivo de cancelación.
- 4766: regresión por la fachada SQLiteReadAdminService con fallback, sin adaptación persistente.
- 4767: 40 intercalaciones concurrentes de creación de token y activación de campaña; sin campaña activa huérfana.
- 4768: tres pasadas focalizadas, suite admin completa y go vet admin aprobados; paquete acumulativo verificado.
- Subhito cerrado focalmente: paridad de activación de token personalizado no registrado en fallback y fachada.
- Pendiente PX5.3: restantes diferencias SQLite/fallback, roles y rutas administrativas. PX5.4: autoridad e idempotencia transversal, recuperación y aceptación externa. PX5.1/PX5.2/PX6.1/PX1/PX5.5/E2E siguen abiertos.
- Pruebas integrales SQLite y race general diferidas para ejecución local. Avance global estimado histórico 82%, pendiente 18%, sin recálculo. No aplicar todavía; siguiente iteración 4769.


## Corte 4772 — iteraciones 4769–4772
- 4769: corregidas siete operaciones SQLite que ignoraban errores de sql.Result.RowsAffected: desactivación/eliminación de campañas, consumo/eliminación de invitaciones, eliminación de allowlist y actualización de tokens directa/transaccional. Ahora se propaga el error real.
- 4770: compilación SQLite, dos pasadas de pruebas focalizadas de autoridad y rollback y go vet SQLite aprobados.
- 4771: regresión estática AST para impedir que se descarte el error de RowsAffected en store.go; tres pasadas focalizadas aprobadas; suite admin completa y go vet admin aprobados.
- 4772: auditoría y empaquetado acumulativo desde la base aplicada 4602.
- Subhito cerrado focalmente: propagación y prevención de errores ignorados de RowsAffected en SQLite.
- Pendiente PX5.3: paridad restante SQLite/fallback, rutas administrativas, persistencia y roles. PX5.4: autoridad transversal, idempotencia integral, recuperación y aceptación externa. PX5.1/PX5.2/PX6.1/PX1/PX5.5/E2E siguen abiertos.
- Pruebas integrales SQLite y race general diferidas para ejecución local. Avance global estimado histórico 82%, pendiente 18%, sin recálculo. No aplicar todavía; siguiente iteración 4773.


## Corte 4777 — iteraciones 4773–4777
- 4773: DisableToken en memoria bloquea tokens con registro aprobado verified_owner_onchain, igual que la restricción SQLite.
- 4774: regresión confirma que aprobaciones manuales no son bloqueadas indebidamente.
- 4775: la fachada SQLiteReadAdminService con fallback protege también verified_role_onchain.
- 4776: cancelación de deshabilitación conserva estado. Cinco pasadas de cuatro regresiones, suite admin completa y go vet admin aprobados.
- 4777: auditoría y empaquetado acumulativo desde la base aplicada 4602.
- Subhito cerrado focalmente: revocación protegida de tokens verificados on-chain en fallback y fachada.
- Pendientes PX5.3: paridad restante SQLite/fallback, rutas administrativas, persistencia y roles. PX5.4: autoridad transversal, idempotencia integral, recuperación. PX5.1/PX5.2/PX6.1/PX1/PX5.5/E2E siguen abiertos.
- Pruebas integrales SQLite y race general diferidas para ejecución local. Avance global estimado histórico 82%, pendiente 18%, sin recálculo. No aplicar todavía; siguiente iteración 4778.


## Corte 4782 — iteraciones 4778–4782
- 4778: decisiones de revisión de registros de token exigen actor identificable tanto en memoria como en la fachada SQLite. Regresión comprueba ausencia de mutaciones con actor vacío.
- 4779: cambios de modo y altas/bajas de blocklist requieren actor en ambos servicios. Regresiones verifican que las solicitudes sin actor no publiquen estado.
- 4780: reintento y cancelación administrativos de claims exigen actor en ambos servicios. Regresión focalizada.
- 4781: modificación y eliminación de política de ejecución exigen actor en ambos servicios. Regresión focalizada.
- 4782: cinco pasadas de cuatro regresiones, suite completa admin y go vet admin aprobados; auditoría y empaquetado acumulativo.
- Subhito cerrado focalmente: atribución obligatoria de nueve operaciones administrativas en memoria y fachada SQLite, sin afirmar cierre de roles integral.
- Pendientes PX5.3: paridad SQLite/fallback restante, roles, rutas administrativas y persistencia. PX5.4: autoridad transversal, idempotencia integral, recuperación. PX5.1/PX5.2/PX6.1/PX1/PX5.5/E2E siguen abiertos.
- SQLite integral y race general diferidos para ejecución local. Avance global histórico 82%, pendiente 18%, sin recálculo. No aplicar todavía; siguiente iteración 4783.


## Corte 4785 — iteraciones 4783–4785
- 4783: activación verificada de tokens, tanto normal como keyed, rechaza actor vacío antes de RPC/autoridad.
- 4784: operaciones keyed de reclamos y política de ejecución rechazan actor vacío antes de delegar al almacén; cinco pasadas de regresión, suite admin y go vet admin aprobados.
- 4785: auditoría y empaquetado acumulativo.
- Subhito focalizado: cuatro rutas adicionales de trazabilidad administrativa; auditoría integral y paridad general siguen abiertos.
- Pendientes: PX5.3 SQLite/fallback y roles/rutas; PX5.4 autoridad/idempotencia/recuperación; PX5.1 API; PX5.2 Wallet; PX6.1 RPC/EVM; PX1 aceptación; PX5.5 pruebas integrales diferidas; 46 E2E externos.
- SQLite integral y race general diferidos para ejecución local. Avance histórico 82%, pendiente 18%, no recalculados. No aplicar todavía; siguiente 4786.


## Corte 4789 — iteraciones 4786–4789
- 4786: seis entradas de invitaciones y allowlist en memoria y SQLite/fallback exigen actor identificable; regresiones de actor vacío.
- 4787: creación keyed de invitaciones valida clave de idempotencia no vacía y hasta 128 caracteres antes de delegar; regresión de límites.
- 4788: rutas SQLite sin clave de invitaciones y allowlist validan contextos nil/cancelados antes de acceder al adaptador; regresión focalizada.
- 4789: cinco pasadas focalizadas, suite admin y go vet admin aprobados; auditoría y empaquetado acumulativo.
- Subhito focalizado: validación de actor, clave y contexto en invitaciones/allowlist; PX5.3/PX5.4 generales continúan abiertos.
- Pendientes: PX5.3 paridad SQLite/fallback, rutas, roles y persistencia; PX5.4 autoridad, idempotencia y recuperación; PX5.1 API; PX5.2 Wallet real; PX6.1 RPC/EVM; PX1 aceptación; PX5.5 certificación diferida; 46 E2E externos.
- SQLite integral y race general diferidos para ejecución local. Avance histórico 82%, pendiente 18%, no recalculados. No aplicar todavía; siguiente 4790.


## Corte 4793 — iteraciones 4790–4793
- 4790: paridad SQLite/fallback: los tokens habilitados con registro on-chain verificado permiten actualizar presupuesto y metadatos; identidad verificada y habilitación permanecen protegidas. Regresión de cuatro cambios de identidad rechazados.
- 4791: prueba de verificación de rol, cancelación previa a la escritura y rechazo de deshabilitación.
- 4792: 40 intercalaciones concurrentes por pasada entre actualización de presupuesto y transferencia de propietario rechazada.
- 4793: cinco pasadas focalizadas, suite completa admin y go vet admin aprobados; auditoría y empaquetado acumulativo.
- Subhito focalizado cerrado: actualización operativa segura de token verificado en fallback; PX5.3/PX5.4 generales continúan abiertos.
- Pendientes: PX5.3 paridad SQLite/fallback, rutas, roles y persistencia; PX5.4 autoridad, idempotencia y recuperación; PX5.1 API; PX5.2 Wallet real; PX6.1 RPC/EVM; PX1 aceptación; PX5.5 certificación diferida; 46 E2E externos.
- SQLite integral y race general diferidos para ejecución local. Avance histórico 82%, pendiente 18%, no recalculados. No aplicar todavía; siguiente 4794.


## Corte 4797 — iteraciones 4794–4797
- 4794: corregida paridad SQLite/fallback: UPDATE directo y auditado del catálogo permiten cambios seguros de presupuesto y metadata ERC20 con campaña de propietario activa, sin cambiar tipo, contrato o propietario. Se verificó que la activación genérica no es equivalente a creación de campaña de propietario; la regresión utiliza la ruta owner real.
- 4795: regresión concurrente con 20 intercalaciones por pasada entre metadatos y transferencia rechazada; se distingue SQLITE_BUSY transitorio de violaciones de autoridad y se reintenta actualización segura.
- 4796: cinco pasadas focalizadas, suite admin completa y go vet admin/sqlite aprobados. No se ejecutó suite SQLite integral ni race general.
- 4797: auditoría y empaquetado incremental acumulativo desde base aplicada 4602.
- Subhito focalizado cerrado: actualización segura ERC20 con campaña de propietario activa en las dos rutas SQLite; PX5.3/PX5.4 generales continúan abiertos.
- Pendientes: PX5.3 paridad SQLite/fallback, rutas, roles y persistencia; PX5.4 autoridad, idempotencia y recuperación; PX5.1 API; PX5.2 Wallet real; PX6.1 RPC/EVM; PX1 aceptación; PX5.5 certificación diferida; 46 E2E externos.
- SQLite integral y race general diferidos para ejecución local. Avance histórico 82%, pendiente 18%, no recalculados. No aplicar todavía; siguiente 4798.


## Corte 4801 — iteraciones 4798–4801
- 4798: ambas rutas de actualización SQLite (directa y auditada) conservan `source` de la fila persistida. Prueba de cambios de metadatos sin suplantación de procedencia, tres pasadas aprobadas.
- 4799: regresión inicialmente roja demostró que UpdateFaucetToken directo podía reactivar un token deshabilitado. Se añadió condición SQL atómica `AND (? = 0 OR enabled = 1)`; cinco pasadas posteriores aprobadas.
- 4800: prueba de edición segura de metadatos de un token deshabilitado, preservando revocación y procedencia. Cinco pasadas focalizadas, suite admin completa y go vet admin/sqlite aprobados.
- 4801: auditoría y empaquetado incremental acumulativo desde la base aplicada 4602.
- Subhito focalizado cerrado: procedencia persistente inmutable y prevención de reactivación por actualización directa. PX5.3/PX5.4 generales continúan abiertos.
- Pendientes: PX5.3 paridad SQLite/fallback, rutas, roles y persistencia; PX5.4 autoridad, idempotencia y recuperación; PX5.1 API; PX5.2 Wallet real; PX6.1 RPC/EVM; PX1 aceptación; PX5.5 certificación diferida; 46 E2E externos.
- SQLite integral y race general diferidos para ejecución local. Avance histórico 82%, pendiente 18%, no recalculados. No aplicar todavía; siguiente 4802.
