# SCAVIUM Faucet Impl26 — HANDOFF Corte2433

Use the complete master prompt and handoff from Corte2431 in this repository as the governing context. This document is a cumulative continuation addendum, not a replacement for those instructions.

Applied base 2404; ZIP cumulative 2405–2433, only changed/new files, directly overlay on 2404. Prior user requested multiple internal passes and explicitly no live blockchain/wallet/funds tests until implementation is complete.

2432: existing multiprocess ACK recovery test now uses production `TestAck2304CheckpointChild` instead of synthetic `TestAck2298WriteBoundaryChild`, and covers four checkpoints including `precommit`.
2433: independent WAL reader confirms no partial committed state before writer SIGKILL. Writer SIGKILL, independent contender rejection, successor recovery and replay rejection remain enforced by existing test.

Evidence: targeted 2432 PASS; five repeated 2433 runs PASS; related 2301 and 2304 PASS; SQLite go vet PASS. `-race` attempted, timed out; not certified. No global suite. No production code modified in these two iterations.

Outstanding: real commit syscall boundary, broader multiprocess journal/ACK and RPC fencing, reorg/finality, PX1.1 PX1.2 PX1.3 PX6.1 witnesses, 46 formal contract certifications. Historical estimate 82%/18%. No new functional production block certified.

Offline Go 1.23.2 dependencies: shared `scavium-go123-dependencies-impl26-v2.zip` (166 modules); use GOMODCACHE offline, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local. See Corte2404 master prompt for full environment contract.


## Continuidad adicional: corte 2434 (2026-11-25)

- Base aplicable: 2404; acumulativo 2405–2434.
- Iter2434 instrumenta un checkpoint de prueba posterior a `Store.Ack` commit y extiende la regresión multiproceso para verificar atomicidad de estado y rechazo de replay tras SIGKILL antes de devolver éxito.
- PASS: cinco repeticiones normales del escenario multiproceso y regresión SIGKILL 2304. Intento `-race` no finalizó (timeout de compilación); suites SQLite/global pendientes. No afirmar certificación integral.
- Próximo objetivo 2435+: validar race y suites por particiones, evaluar interrupciones internas reales de commit sin alterar atomicidad, completar recuperación RPC/journal/ACK/finality, testigos PX1.1/PX1.2/PX1.3/PX6.1 y certificación 46 contratos.
- Mantener pruebas blockchain/Wallet/fondos suspendidas hasta cierre y autorización.


## Corte 2436 — continuidad acumulativa (2026-11-25)

Base aplicable: incremental 2404. El ZIP acumulativo 2436 incluye 2405–2436; no aplicar intermedios. Último hito: cuatro replays concurrentes en procesos independientes tras ACK duradero, más comprobación de identidad hash firmada después de recuperación. Regresión focalizada PASS, diez repeticiones normales PASS, go vet SQLite PASS; `-race` intentado pero timeout (NO PASS), suite global pendiente. No se modifica código de producción en 2435–2436. Porcentaje histórico 82% implementado / 18% pendiente, sin incremento certificado.

Próxima tarea 2437: continuar recuperación real durante commit y fencing RPC/journal/ACK, reorg/finalidad, testigos PX1.1/PX1.2/PX1.3/PX6.1 y certificación de 46 contratos. No ejecutar pruebas reales de blockchain, Wallet ni fondos hasta completar pendientes y autorización del usuario. Preservar auditoría append-only, Go 1.23.2 y 166 módulos offline, pruebas focalizadas, ZIP diferencial acumulativo sobre 2404.


## Corte acumulativo 2439 (continuidad obligatoria)

Base 2404; acumulado 2405–2439. Iter2437 modifica `cmd/scavium-faucet/internal/store/sqlite/store.go`: comprobación de cancelación inmediatamente antes de Commit del ACK. Iter2438 prueba cancelación en request/transaction/journal. Iter2439 prueba cancelación posterior a commit, sin deshacer pago durable. Regresiones 2437–2439 cinco repeticiones normales PASS, tres con `-race` PASS; `go vet` SQLite PASS. No se ejecutó suite SQLite completa ni suite global ni pruebas reales de blockchain/Wallet/fondos.

Próxima tarea 2440+: revisar integración RPC–journal–ACK y fencing a través de commit, ampliar fallos entre procesos, reorg/finality, cubrir PX1.1/PX1.2/PX1.3/PX6.1 y certificar los 46 contratos. No afirmar cierre X.7 ni cambiar estimación histórica 82%/18% sin evidencia. Preservar auditoría append-only y producir ZIP diferencial acumulado desde 2404. Dependencias offline Go 1.23.2: `scavium-go123-dependencies-impl26-v2.zip` (166 módulos), `GOTOOLCHAIN=local`, `GOPROXY=off` con cache previamente poblada.


## Continuidad verificada - corte 2441

Base acumulativa 2404; incluye 2405-2441. Iter2440: regresion ACK cancelado precommit y recuperado por conexion SQLite independiente. Iter2441: ACK postcommit cancelado, reapertura y replay rechazado. Cinco repeticiones normales y dos con -race PASS; go vet sqlite/chain PASS; regresiones relacionadas PASS. Sin cambios de produccion nuevos en 2440-2441. No se ha ejecutado suite global ni certificacion de 46 contratos. Proximo trabajo: escenarios RPC/journal/ACK integrados, ventanas internas del commit, reorg/finalidad, testigos PX1.1 PX1.2 PX1.3 PX6.1. Pruebas reales blockchain/Wallet/fondos diferidas. Avance historico 82/18.


## Corte acumulativo 2443 - continuidad

Base de aplicacion 2404; incluye 2405-2443. Iter2442-2443: proteccion de cancelacion precommit en Store.Fail para retry y dead-letter; regresion determinista normal y race PASS, go vet SQLite PASS. No ejecutar pruebas reales de blockchain/Wallet/fondos hasta cierre y autorizacion. Proxima iteracion 2444: integrar fencing RPC/journal/ACK, crash/restart, reorg/finalidad, cuatro testigos y 46 contratos. Mantener auditoria append-only. Suites completas pendientes; 82%/18% historico sin recertificar.


## Corte 2446 — transiciones terminales y cancelación (2026-11-25)

- Base de aplicación: 2404. El ZIP acumulativo incluye 2405–2446.
- Iter2444: `terminalObserved642` comprueba cancelación después de verificar postcondiciones y antes de `Commit`; ante cancelación revierte ambas filas.
- Iter2445: `ConfirmTransaction` y `FailTransaction` incorporan el mismo cierre fail-closed, sin alterar el contrato de confirmación/fallo.
- Iter2446: regresión determinista `TestTerminal2444CanceledPrecommitRollbackAndRecovery` cubre observado/directo y confirmado/fallido; verifica rollback de solicitud y transacción y recuperación posterior.
- Evidencia: prueba focalizada PASS; tres repeticiones con `-race` PASS; regresiones `TestTerminal2204` y `TestFail2443` PASS; `go vet` SQLite PASS. No se ejecutó suite SQLite completa ni global.
- Subhito funcional cerrado: cancelación precommit en transiciones terminales (no es certificación completa de X.7).
- Pendientes: recuperación RPC/journal/ACK integral, interrupciones internas de SQLite Commit, reorg/finalidad, PX1.1 PX1.2 PX1.3 PX6.1 y certificación de 46 contratos. No ejecutar blockchain/Wallet/fondos reales sin autorización.
- Estimación histórica conservada: 82% / 18%. No aplicar hasta que se cierre un bloque funcional mayor y se validen suites relevantes, conforme a preferencia del usuario.


## Corte 2449 - continuidad obligatoria
Base aplicada 2404; incremental acumulativo 2449 contiene 2405-2449. Iter2447 corrige cancelacion precommit de ReleaseUnsentClaim; iter2448 corrige Enqueue tanto transicion como replay; iter2449 agrega regresion idempotente. Tests focalizados 10 repeticiones PASS, -race 3 PASS, vet PASS. No declarar suites integrales ni X.7 certificados. Proxima prioridad: integrar fencing RPC/journal/ACK, finality/reorg y testigos offline, revisar commits de recuperacion, suites integrales cuando corresponda. Conservar 82%/18% estimado historico hasta certificar hito mayor. Pruebas reales blockchain/wallet/fondos solo al finalizar pendientes y con autorizacion. Entorno Go 1.23.2 y dependencias offline del proyecto: archivo compartido scavium-go123-dependencies-impl26-v2.zip, 166 modulos; GOTOOLCHAIN=local y GOPROXY=off para verificaciones locales.


## Continuidad iter2450-2451 (2026-11-25)

Base aplicada: 2404. ZIP acumulativo 2451 incluye 2405-2451. Regresión nueva `ack_cancel_independent_iter2450_test.go`: cuatro cancelaciones precommit, recuperación SQLite independiente y preservación de `transactions.tx_hash`. Cinco repeticiones normales y dos `-race` PASS. `go vet` SQLite PASS. Suite SQLite completa excedió tiempo y no se considera PASS. No hubo cambios de producción 2450-2451. Pendientes: integración RPC/journal/ACK y fencing, commit interno, reorg/finality, cuatro testigos offline PX1.1/PX1.2/PX1.3/PX6.1, certificación 46 contratos X.1-X.7, suites integrales. Estimación histórica 82%/18%, no recalibrada. No realizar pruebas reales blockchain/wallet/fondos sin autorización. Recomendación: no aplicar aún, continuar iterando desde 2452.


## Corte acumulativo 2453 (iteraciones 2452–2453)

Base aplicable: 2404; ZIP acumulativo desde 2405. Go 1.23.2 y dependencias offline del proyecto.

- Iter2452: corrección de producción en `internal/chain/sender.go`: revalidar `ctx.Err()` después de adquirir `sendMu`, antes de efectos externos. Prueba de espera cancelada y sucesor sano.
- Iter2453: prueba de 32 contendientes cancelados detrás de `sendMu`, sin nonce, journal ni broadcast, seguida de un envío válido.
- Validación: `go test -race -count=3` paquetes chain y worker PASS; `go test -race -count=10` pruebas 2452–2453 PASS; `go vet` chain y worker PASS.
- Pendientes: integración RPC/journal/ACK/fencing extremo a extremo, crash dentro de commit, finality/reorg, testigos PX1.1 PX1.2 PX1.3 PX6.1, 46 contratos PhaseX, suites SQLite y global.
- Estimación histórica: 82% implementado / 18% pendiente; no se recalcula sin certificación integrada. No ejecutar blockchain/Wallet/fondos reales sin autorización.
- Próxima tarea: prueba integrada del emisor con journal SQLite real y recuperación tras RPC ambiguo, sin depender de red real.


## Corte 2455 — Continuidad obligatoria

Base aplicada por usuario: 2404. El acumulativo 2455 contiene todos los cambios desde 2405. Iteraciones 2454-2455 integran EthSender de producción, journal SQLite durable, RPC offline ambiguo, cierre/reapertura, nuevo emisor y recuperación sin rebroadcast; regresión 5x normal PASS, 2x race PASS, vet SQLite PASS. Ninguna prueba de blockchain real. Próximo trabajo: escenarios multiproceso SIGKILL durante broadcast y resolución, fencing y certificación X.1-X.7; no declarar suites globales aprobadas. Porcentaje estimado histórico 82% implementado, 18% pendiente. No aplicar hasta cierre integrado más amplio. Entorno Go 1.23.2 y dependencias offline del proyecto: scavium-go123-dependencies-impl26-v2.zip, 166 módulos; usar GOTOOLCHAIN=local y GOPROXY=off. Conservar auditoría append-only.


## Corte 2457 — continuidad

Base efectivamente aplicada por usuario: 2404. Incremental acumulativo 2457 incluye 2405-2457. Se añadieron tests de procesos OS independientes y ocho sucesores concurrentes que no pueden rebroadcast después de un RPC ambiguo con journal SQLite sin resolver; resolución canónica offline exactamente una vez. Cinco repeticiones normales, dos race y vet SQLite PASS. Sin cambios de producción en 2456-2457. No se ejecutaron suites SQLite integral/global ni pruebas blockchain/Wallet/fondos reales. Próxima tarea: SIGKILL en ventana de envío y recuperación con fencing multiproceso, luego reorg/finality y testigos offline PX1.1/PX1.2/PX1.3/PX6.1 y certificación 46 contratos. Mantener auditoría append-only y Go 1.23.2 con dependencias offline de 166 módulos; no aplicar hasta cierre integrado mayor. Estimación histórica 82%/18%.


## Corte 2459: iteraciones 2458-2459 (2026-11-25)
- Iter2458: nueva regresion de SIGKILL real del proceso emisor en el limite de `SendTransaction` RPC simulado, luego de persistir journal firmado SQLite. Reapertura verifica hash, bloqueo de retransmision y recuperacion canonica sin segundo envio.
- Iter2459: ocho sucesores independientes y concurrentes intentan reenviar tras el SIGKILL; todos deben rechazar el reenvio y preservar journal.
- Validacion ejecutada: 5 repeticiones normales y 2 con -race de TestSender2458SIGKILLDuringBroadcastRecovery: PASS. go vet SQLite: PASS. Ninguna blockchain real, Wallet ni fondos.
- Alcance: evidencia de proceso muerto DURANTE el broadcast simulado, no demuestra aceptacion remota efectiva ni todas las ventanas de commit interno SQLite.
- Pendientes: ampliar a muerte durante journal persist, fencing integrado RPC/journal/ACK, reorg/finality, testigos PX1.1 PX1.2 PX1.3 PX6.1, certificacion 46 contratos, suites SQLite/global completas.
- Estimacion historica conservadora: 82% implementado, 18% pendiente. No aplicar aun; acumular hasta cierre funcional general.


## Corte 2462: iteraciones internas 2460-2462 (2026-11-25)
- Iter2460: correccion de produccion en PrepareSignedTransaction: checkpoint privado de prueba y ctx.Err() despues de INSERT y antes de Commit; cancelacion observable revierte el journal y evita autorizar broadcast.
- Iter2461: regresion de cancelacion determinista con reapertura independiente: rollback completo, preparacion sucesora una sola vez y rechazo de duplicado.
- Iter2462: proceso real SIGKILL detenido en checkpoint post-INSERT/pre-COMMIT, reapertura SQLite y preparacion recuperada sin journal parcial.
- Verificacion ejecutada: 5 repeticiones normales y 2 -race de las dos regresiones: PASS; go vet SQLite: PASS; CRC del ZIP: PASS.
- Limite: no se instrumenta ni demuestra SIGKILL dentro del motor interno de SQLite Commit. No se hicieron pruebas de blockchain/Wallet/fondos reales ni suites globales.
- Pendientes: fencing integrado RPC/journal/ACK, interrupcion interna Commit, reorg/finality, cuatro testigos PX1.1 PX1.2 PX1.3 PX6.1, 46 contratos sin certificacion formal, suites integrales.
- Estimacion conservadora: 82% implementado y 18% pendiente. Se recomienda no aplicar hasta un cierre integrado mayor.


## Corte 2464: iteraciones internas 2463-2464 (2026-11-25)
- Iter2463: cambio de produccion en PrepareSignedTransaction: checkpoint privado de prueba inmediatamente despues de Commit exitoso y antes de retornar al emisor; no modifica la semantica de produccion fuera de pruebas.
- Iter2463: SIGKILL real en frontera postcommit; lector SQLite independiente observa journal durable; hash verificado decodificando los bytes firmados; sucesor rechaza preparacion duplicada.
- Iter2464: ocho conexiones SQLite sucesoras concurrentes no pueden reemplazar el intento firmado persistido ni duplicarlo.
- Verificacion efectiva: cinco repeticiones normales y tres con -race de TestSignedPrepare246(0|2|3): PASS; go vet SQLite: PASS.
- Limites: no cubre interrupcion dentro del motor SQLite Commit, reorg/finality, suite SQLite/global integral ni testigos offline pendientes. No se hicieron pruebas reales de blockchain, Wallet o fondos.
- Pendientes: fencing integral RPC/journal/ACK, fallos internos de Commit, reorg/finality, PX1.1 PX1.2 PX1.3 PX6.1, 46 contratos por certificar. Estimacion historica 82% implementado, 18% pendiente. Esperar para aplicar hasta cierre general.


## Continuidad incremental 2465-2467 (25/11/2026)

Base aplicada: 2404. ZIP acumulativo 2405-2467. Se amplió `signed_prepare_postcommit_iter2463_test.go` para verificar recuperación del journal tras SIGKILL posterior al commit: outage conserva journal, evidencia canónica lo resuelve sin rebroadcast, repetición es idempotente. No hubo cambios de producción en 2465-2467. Diez repeticiones normales y dos con `-race` PASS. No se ejecutaron suites integrales. Estado estimado conservador 82% / 18%, sin certificar los 46 contratos. Pendiente: integración fencing RPC/journal/ACK multiproceso, crash interno SQLite Commit, reorg/finality, testigos PX1.1/PX1.2/PX1.3/PX6.1, suites y certificación. Pruebas reales de blockchain/wallet/fondos suspendidas. Próximo 2468: buscar y corregir defecto funcional en frontera de autorización RPC y ACK, no limitarse a tests.


## Continuidad al corte 2470 (HANDOFF)

- Base aplicada por el usuario: 2404. Incremental acumulativo **2405-2470** incluye todo lo entregado desde 2405 y debe aplicarse solo sobre 2404, no sobre incrementales intermedios.
- Iter2468-2470: pruebas de cancelacion durante firma externa, reutilizacion segura de nonce no transmitido y 32 cancelaciones consecutivas con un sucesor sano. Codigo de produccion no modificado en este corte.
- Validaciones focalizadas: 10 repeticiones normales, 3 con -race PASS. Suite normal chain/worker PASS. SQLite completa y global NO ejecutadas.
- Proximo objetivo: cerrar integracion RPC/journal/ACK multiproceso con fencing y fallos internos de Commit; luego reorg/finality y testigos offline PX1.1 PX1.2 PX1.3 PX6.1, certificacion de 46 contratos.
- Estimacion historica: 82% implementado, 18% pendiente. Pruebas blockchain/wallet/fondos reales diferidas. Recomendar esperar para aplicar hasta cierre funcional mas amplio.
- Entorno Go 1.23.2 y dependencias offline del proyecto: Go 1.23.2, GOTOOLCHAIN=local, GOPROXY=off, GOSUMDB=off, modulo cache offline proveniente de scavium-go123-dependencies-impl26-v2.zip (166 modulos).


## Continuidad al corte 2474


## Iter2471-2474 — RPC accepted/cancelled worker, durable journal and independent recovery (2026-11-25)

- Iter2471: production sender receives successful RPC submission but the request context is cancelled inside SendTransaction. Worker Ack on that context fails without partial state. Durable signed journal survives SQLite reopen; canonical offline recovery confirms once without retransmission.
- Iter2472: same path with ambiguous transport error after remote acceptance; journal is durable and recovered without rebroadcast.
- Iter2473: eight independent restarted senders using separate SQLite connections concurrently reject a second payout while unresolved signed evidence exists. Both accepted and ambiguous RPC cases covered.
- Iter2474: canonical recovery after all concurrent successor attempts resolves exactly once; repeated reconciliation remains idempotent and original signed hash remains unchanged.
- Added cmd/scavium-faucet/internal/store/sqlite/sender_ack_cancellation_iter2471_test.go. No production code changed in 2471-2474.
- Actual checks: five normal repetitions, two -race repetitions of TestSender2471CancelledWorkerACKRecoveredFromDurableJournal: PASS; go vet SQLite PASS; ZIP CRC verified.
- Limits: offline simulated RPC only; no SQLite-internal Commit crash instrumentation; no full SQLite/global suite or 46-contract certification. No real blockchain, Wallet or funds testing.
- Remaining: full fencing RPC/journal/ACK formal closure, SQLite Commit crash, reorg/finality, PX1.1 PX1.2 PX1.3 PX6.1 witnesses, 46 contracts, comprehensive suites. Conservative estimate 82% complete / 18% pending. Wait before applying until broader functional closure.

Siguiente tarea: investigar defectos reales en fencing RPC/journal/ACK, cierre multiproceso y testigos offline; ejecutar suites segmentadas para evitar timeouts. Aplicar sobre base 2404 solamente cuando se indique. Entorno Go 1.23.2 y dependencias offline del proyecto: 166 modulos del ZIP compartido, GOTOOLCHAIN=local, GOPROXY=off.


## Continuidad al corte 2477


## Iter2475-2477 — verificacion segmentada offline y limite SQLite (2026-11-25)

- Iter2475: se agrega scripts/verify-impl26-iter2475-segmented-offline.sh. Exige GOMODCACHE explicito; fuerza GOPROXY=off, GOSUMDB=off y GOTOOLCHAIN=local; ejecuta suites por grupos y regresiones SQLite focalizadas, go vet; IMPL26_RACE=1 habilita race en chain/worker/app/faucet. No toca fondos ni blockchain real.
- Iter2476: se ejecuto realmente el verificador con IMPL26_RACE=1; primer intento detecto un error de comillas en el propio script, corregido antes de repetir. Ejecucion final completa PASS en todos los segmentos declarados.
- Iter2477: cierre de auditoria y empaquetado incremental acumulativo sobre base 2404. No se modifico codigo de produccion en 2475-2477.
- Se intento por separado go test -count=1 -timeout 100s ./cmd/scavium-faucet/internal/store/sqlite; el proceso excedio el timeout de la herramienta, sin resultado conclusivo. NO es PASS. Suite global no ejecutada.
- Evidencia offline adicional: chain, worker, app, faucet, config, httpapi, admin, abuse, captcha, ready, iputil, observability y domain PASS; -race chain/worker/app/faucet PASS; go vet chain/worker/sqlite PASS.
- Estado estimado conservador 82% implementado / 18% pendiente. Ningun contrato PhaseX adicional certificado formalmente por estas iteraciones.
- Pendientes: fencing RPC/journal/ACK formal multiproceso, commit SQLite interno, reorg/finality, testigos PX1.1/PX1.2/PX1.3/PX6.1, certificacion de 46 contratos, suite SQLite completa y global. Recomendar no aplicar aun por faltar cierre funcional general.

Siguiente tarea: defectos de produccion y cierre integral RPC/journal/ACK, reorg/finality, testigos offline y certificacion contractual. Entorno Go 1.23.2 y dependencias offline del proyecto: ZIP compartido con 166 modulos; GOMODCACHE explicito, GOPROXY=off, GOTOOLCHAIN=local. No ejecutar pruebas blockchain/Wallet/fondos reales sin autorizacion.

## Continuidad corte 2480


## Iter2478-2480 — cancelacion postfirma, RPC y evidencia offline (2026-11-25)

- Iter2478: produccion chain/sender.go comprueba ctx.Err() despues de validar firma y antes del segundo RPC ValidateChainID; libera nonce no difundido y retorna error contextual. Evita llamadas RPC con un contexto cancelado antes del journal.
- Iter2479: regresion TestSender2478CancelledSignerAvoidsPostSignRPC: exige solo una consulta ChainID en solicitud cancelada, cero journal, cero broadcast, nonce reutilizable, sucesor sano. PASS 3 repeticiones normales y 3 con -race.
- Iter2480: suite completa chain y worker PASS normal; go vet chain PASS; empaquetado acumulativo y auditoria. No se ejecutaron suites SQLite completa ni global.
- Hito limitado: cierre de la ventana postfirma/prejournal con cancelacion observable; NO implica cierre de fencing integral RPC/journal/ACK, ni certificacion de contratos.
- Porcentaje conservador: 82% implementado / 18% pendiente. Pendientes: fencing integral multiproceso, interrupciones dentro de SQLite Commit, reorg/finality, testigos PX1.1/PX1.2/PX1.3/PX6.1, 46 contratos y suites integrales.
- Recomendacion: conservar corte 2480, no aplicar aun; pruebas reales de blockchain, wallet y fondos suspendidas.

Entorno Go 1.23.2 y dependencias offline del proyecto: ZIP scavium-go123-dependencies-impl26-v2.zip (166 modulos); GOMODCACHE explicito, GOPROXY=off, GOTOOLCHAIN=local. Proxima tarea: defecto funcional RPC/journal/ACK, reorg/finality, testigos y certificacion.


## Continuidad corte 2482 (iteraciones 2481-2482)

- Base aplicada por usuario: 2404. ZIP 2482 es diferencial acumulativo 2405-2482; no requiere aplicar intermedios.
- Produccion: chain/sender.go falla cerrado cuando SendTransaction devuelve nil tras cancelar el contexto: BroadcastUncertainError, conserva hash, nonce y journal; impide reenvio.
- Tests: chain/sender_ack_lost_iter2481_test.go nuevo; sqlite/sender_ack_cancellation_iter2471_test.go actualizado para la nueva semantica segura.
- Regresiones focalizadas chain 5 normales y 3 race PASS; chain/worker normal PASS; SQLite integrada focalizada PASS. Verificador segmentado con race no termino su ultimo segmento; no declarar PASS completo.
- Auditoria append-only actualizada. Mantener 82% / 18% conservador; 46 contratos sin certificacion formal nueva.
- Pendientes prioritarios: fencing integral RPC/journal/ACK, interrupcion dentro de SQLite Commit, reorg/finality, testigos offline PX1.1 PX1.2 PX1.3 PX6.1, suites integrales y certificacion 46 contratos.
- No aplicar aun por preferencia de cierre general. Proxima iteracion 2483; no realizar pruebas reales blockchain/wallet/fondos hasta autorizacion.
- Entorno Go 1.23.2 y dependencias offline del proyecto: archivo scavium-go123-dependencies-impl26-v2.zip, 166 modulos; usar GOMODCACHE local, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local.


## Corte 2485 — cancelaciones de preflight RPC y nonce (2026-11-25)

- Base aplicable: 2404. Este acumulativo incluye 2405–2485; no aplicar los intermedios.
- Iter2483: comprobación de contexto tras SuggestGasPrice antes de consultar balance.
- Iter2484: comprobación de contexto tras BalanceAt antes de reservar nonce.
- Iter2485: comprobación de contexto tras NonceManager.Next, liberando exclusivamente una reserva todavía no firmada, journalizada ni transmitida.
- Regresión determinista: TestSender2483CancelledPreflightRPCStopsBeforeNextBoundary cubre cancelación dentro de gas y balance, ausencia de nonce/journal/broadcast y sucesor válido. La ventana de carrera exacta después de Next no tiene inyección determinista en este corte: no declarar certificada esa ventana.
- Verificación real: 5 repeticiones focalizadas normales PASS; 3 repeticiones focalizadas -race PASS; suites chain y worker normales PASS; go vet chain PASS. SQLite completa y suite global pendientes.
- Sin pruebas reales blockchain/Wallet/fondos. Mantener Go 1.23.2, 166 módulos offline y auditoría append-only.
- Estimación histórica sin recalibrar: 82% implementado, 18% pendiente. No declarar 46 contratos certificados.
- Próxima tarea: integrar fencing RPC/journal/ACK multiproceso, evaluar inyección determinista después de Next, fallos internos de Commit, reorg/finalidad y testigos PX1.1/PX1.2/PX1.3/PX6.1.
- Recomendación: conservar este ZIP y esperar antes de aplicar, por falta de cierre funcional general.


## Corte 2486 — verificación determinista de nonce cancelado (2026-11-25)

Base aplicada: 2404. Iter2486 agrega `cmd/scavium-faucet/internal/chain/sender_nonce_cancel_iter2486_test.go`. La regresión simula `PendingNonceAt` que devuelve éxito luego de cancelar el contexto, comprueba ausencia de reserva, journal y broadcast, y recuperación posterior del mismo emisor. Evidencia: `go test -count=5` focalizado PASS, `go test -race -count=2` focalizado 2486/2483 PASS, suites normales chain/worker PASS, `go vet` chain PASS. No hay cambios de producción en 2486; no certifica la carrera exacta entre el retorno de `Next` y el chequeo del sender. Suites SQLite/global completas pendientes. Mantener estimación histórica 82% implementado / 18% pendiente. No ejecutar blockchain/Wallet/fondos reales sin autorización. Próxima prioridad: cierre funcional multiproceso RPC/journal/ACK, commit, reorg/finalidad, testigos PX1.1/PX1.2/PX1.3/PX6.1 y 46 contratos.


## Continuidad del corte 2489 — Implementacion 26

Base aplicada 2404; ZIP acumulativo 2405–2489. Iter2487 introduce fence de cancelacion despues de `signer.Address()` en sender.go; iter2488 agrega prueba de cancelacion remota determinista, sin RPC/nonce/journal/broadcast, seguida de envio sano. Iter2489 verifica cinco repeticiones normales focalizadas PASS, tres -race focalizadas PASS, suites chain/worker normales PASS y go vet chain PASS. Sin certificacion de contratos adicionales; SQLite/global completas pendientes. Mantener 82% implementado/18% pendiente como estimacion historica.

### Entorno Go 1.23.2 y dependencias offline del proyecto

Archivo compartido `scavium-go123-dependencies-impl26-v2.zip`, 166 modulos. Utilizar Go 1.23.2, `GOTOOLCHAIN=local`, `GOPROXY=off` y cache offline poblada; no descargar dependencias en verificaciones.

Proxima tarea 2490+: priorizar integracion real de fencing RPC/journal/ACK multiproceso, errores durante Commit SQLite, finality/reorg, testigos offline PX1.1 PX1.2 PX1.3 PX6.1 y certificacion de los 46 contratos PhaseX. Evitar pruebas meramente incrementales sin cerrar hitos funcionales. No ejecutar blockchain/wallet/fondos reales hasta completar implementaciones y recibir autorizacion. Conservar auditoria append-only y entregar ZIP diferencial acumulativo respecto de 2404. Recomendacion actual: no aplicar todavia.


## Corte 2492 - iteraciones 2490-2492
- Iter2490: Send prioriza context.Canceled sobre errores RPC de SuggestGasPrice; no avanza a saldo/nonce/journal.
- Iter2491: Send prioriza context.Canceled sobre errores RPC de BalanceAt; no reserva nonce.
- Iter2492: Send conserva context.Canceled si Next devuelve error después de cancelación; no llega a firma/journal/broadcast.
- Regresión nueva: sender_rpc_error_cancel_iter2490_test.go (gas, balance, nonce, recuperación del sender).
- Evidencia local: go test -count=3 focalizado PASS; go test -count=2 chain/worker PASS; go test -race -count=2 focalizado PASS; go vet chain PASS.
- No se ejecutaron suites SQLite completa/global ni pruebas reales blockchain/wallet/fondos.
- Estado estimado conservador: 82% implementado / 18% pendiente; 0/46 contratos formalmente certificados.
- Pendientes: fencing integral multiproceso RPC/journal/ACK, SQLite Commit SIGKILL, reorg/finality, testigos PX1.1/PX1.2/PX1.3/PX6.1, certificación de 46 contratos, suites completas.
- Aplicación: NO aplicar aún, mantener acumulativo sobre base 2404.


## Corte 2495 — continuidad acumulativa
Base aplicada por el usuario: incremental 2404. Entrega acumulativa de archivos nuevos/modificados: iteraciones 2405–2495, NO aplicar aún salvo indicación posterior.
Iter2493: corrección de producción de prioridad de cancelación después de `signer.Sign` con error remoto o firma nula; reserva nonce liberada antes de journal/broadcast. Iter2494: validación repetida y con race PASS. Iter2495: documentación, auditoría append-only y empaquetado.
Pruebas: focalizadas 3x PASS; focalizadas race 2x PASS; chain/worker PASS; go vet chain PASS. SQLite completa y suite global NO certificadas. Ninguna prueba real de blockchain, wallet ni fondos.
Estimación histórica conservadora: 82% implementado, 18% pendiente; 0/46 contratos PhaseX formalmente certificados.
Pendientes: fencing multiproceso RPC/journal/ACK, crash interno de SQLite Commit, reorganización/finalidad blockchain, testigos offline PX1.1/PX1.2/PX1.3/PX6.1, certificación de 46 contratos y suites integrales.
Siguiente paso 2496: priorizar cierre transversal verificable y certificación de contratos; evitar seguir únicamente con regresiones de cancelación. Entorno offline Go 1.23.2, 166 módulos en `scavium-go123-dependencies-impl26-v2.zip`, GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local.


## Corte acumulativo 2498 — cancelación RPC en NonceManager (2026-11-25)

- Base aplicable: 2404. Incremental acumulativo 2405–2498; no aplicar cortes intermedios.
- Iter2496: cambio de producción en `cmd/scavium-faucet/internal/chain/nonce.go`. `NonceManager.Next` prioriza `ctx.Err()` sobre errores de transporte de la consulta RPC antes de reservar nonce, tanto en PendingNonceAt como en NonceAt.
- Iter2497: regresiones deterministas `TestNonce2496CancellationOverridesTransportErrorWithoutReservation` y `TestNonce2497LegacyNonceCancellationOverridesTransportError` comprueban cancelación, ausencia de reserva y recuperación posterior.
- Iter2498: consolidación de auditoría, documentos de continuidad y ZIP. PASS: 10 repeticiones normales de ambos tests, 3 con -race; suite chain y worker normal PASS; go vet chain PASS. Suites SQLite/global completas NO ejecutadas en este corte.
- No se modifica ni se certifica el mecanismo interno de SQLite Commit, finality/reorg ni el cierre completo multiproceso RPC/journal/ACK. Certificación formal de 46 contratos sigue pendiente. Estimación histórica 82%/18% sin cambio.
- Próximo hito: integración y certificación multiproceso RPC/journal/ACK; fallos reales durante Commit; finality/reorg; PX1.1 PX1.2 PX1.3 PX6.1; 46 contratos; suites SQLite/global segmentadas.
- Entorno offline Go 1.23.2, archivo `scavium-go123-dependencies-impl26-v2.zip` con 166 módulos, `GOPROXY=off`, `GOSUMDB=off`, `GOTOOLCHAIN=local`. No ejecutar pruebas reales blockchain/Wallet/fondos sin cierre y autorización.


## Corte 2501 — iteraciones internas 2499–2501 (2026-11-25)

- Base: incremental acumulativo 2498 sobre 2404; se conservan los cambios acumulados.
- Iter2499: correccion de produccion en `NonceManager.Next`: despues de incrementar la reserva, se verifica nuevamente `ctx.Err()` dentro del mutex. Si hubo cancelacion, se restaura `next` y el valor anterior de `highWater`; nunca se entrega la reserva cancelada.
- Iter2500: prueba determinista para reserva inicial cancelada y para una segunda reserva cancelada con marca de agua previa, en modos pending estricto y compatibilidad. Se verifica ausencia de duplicados y de saltos de nonce.
- Iter2501: validacion y empaquetado acumulativo. `go test -race -count=5` focalizado 2499/2500 PASS; `go test` chain+worker PASS; `go vet` chain PASS. Suite SQLite integral y suite global no ejecutadas.
- No se han realizado pruebas de blockchain real, wallet ni fondos.
- Estado estimado historico: 82% implementado, 18% pendiente; NO se certifican contratos PhaseX adicionales.
- Pendientes: fencing RPC/journal/ACK multiproceso integral, interrupciones internas de SQLite COMMIT, finality/reorg, testigos PX1.1/PX1.2/PX1.3/PX6.1, 46 contratos formales, suites integrales.
- Recomendacion: conservar el incremental 2501 sin aplicar todavia hasta cerrar un bloque funcional general. Proxima tarea: cerrar el fencing multiproceso y comenzar matriz de evidencias de contratos sin sobredeclarar cobertura.
- Entorno Go 1.23.2 y dependencias offline del proyecto: `scavium-go123-dependencies-impl26-v2.zip`, 166 modulos; `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOSUMDB=off`; el cache offline debe ser restaurado antes de correr Go.


## Continuidad corte 2504 (2502-2504)

Base aplicada 2404; ZIP acumulativo 2405-2504. Cambio funcional: worker bloquea ACK de resultado exitoso sin hash incluso en modo sin confirmedRecovery. Fixtures historicos corregidos y prueba de no-ACK/no-Fail agregada. Suites worker/chain normales count=2 y race count=3 PASS; go vet PASS. No se corrieron suites SQLite/global completas ni pruebas reales blockchain/wallet/fondos. Estimacion historica 82% global, 18% pendiente; certificacion formal de 46 contratos NO completada. Proxima prioridad: cerrar fencing multiproceso RPC/journal/ACK, matriz de contratos y testigos offline, sin fabricar certificaciones. No aplicar hasta cierre general.

### Entorno Go 1.23.2 y dependencias offline del proyecto
Archivo compartido scavium-go123-dependencies-impl26-v2.zip: 166 modulos. Go 1.23.2 linux/amd64, GOTOOLCHAIN=local, GOPROXY=off, GOSUMDB=off y GOMODCACHE configurado con cache offline; no descargar dependencias por red.
