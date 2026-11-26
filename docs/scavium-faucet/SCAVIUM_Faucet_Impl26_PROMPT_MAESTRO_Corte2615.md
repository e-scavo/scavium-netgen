# SCAVIUM Faucet Implementacion 26 — prompt maestro autocontenido corte 2506
Proyecto scavium-netgen; base aplicada por usuario: incremental 2404. Este ZIP es acumulativo 2405–2506, no aplicar aun. Respetar contrato: iteraciones internas reales, codigo y pruebas, auditoria estatica append-only, docs prompt/handoff/proxima tarea, informar % y pendientes, no pedir aplicar antes de cierre general.
## Entorno Go 1.23.2 y dependencias offline del proyecto
Go 1.23.2 linux/amd64, GOTOOLCHAIN=local, GOPROXY=off, GOSUMDB=off, GOMODCACHE cache offline. Archivo compartido scavium-go123-dependencies-impl26-v2.zip con 166 modulos. En esta sesion cache /mnt/data/work2405/modcache. No cambiar dependencias sin justificar compatibilidad.
## Estado
Corte 2504: ACK sin hash rechazado. Corte 2506: duplicado de hash dentro de un mismo lote bloqueado antes del segundo ACK; fakes de tests actualizados. Estimacion historica 82% implementado, 18% pendiente, 0/46 contratos formalmente certificados. No confundir tests focalizados con certificacion integral.
## Pendientes
Fencing multiproceso RPC/journal/ACK, crash en SQLite Commit, reorg/finalidad, testigos PX1.1 PX1.2 PX1.3 PX6.1, 46 contratos y suites SQLite/global. Prohibido ejecutar pruebas reales de wallet/blockchain/fondos sin autorizacion.


## Corte 2509 — continuidad incremental

Base aplicada por usuario: 2404; ZIP acumulativo de 2405 a 2509. El último ZIP 2506 se tomó como base de acumulación.

Iter2507-2508: verificación SQLite real de propiedad de hash después de reinicio, tres estados históricos, variantes de casing y ocho conexiones independientes; pruebas normales y race PASS. No hubo cambios de producción: las barreras de Ack 2157/2158 ya existen.

Pendientes: cierre de fencing RPC/journal/ACK en todos los crash points; commit interno SQLite; reorg/finalidad; testigos PX1.1/PX1.2/PX1.3/PX6.1; certificación formal 46 contratos; suites SQLite/global. Porcentaje histórico 82% implementado / 18% pendiente, no incrementado.

Entorno Go 1.23.2 y dependencias offline del proyecto: archivo compartido scavium-go123-dependencies-impl26-v2.zip (166 módulos), usar GOTOOLCHAIN=local, GOPROXY=off, GOSUMDB=off y GOMODCACHE offline. No ejecutar pruebas reales blockchain/wallet/fondos antes del cierre y autorización.

Siguiente tarea 2510: contrastar evidencias existentes con la matriz formal de 46 contratos, priorizar defectos funcionales verificables y escenarios de finality/reorg sin RPC real; evitar regresiones aisladas redundantes. No aplicar aún el ZIP.


## Corte 2512: verificacion finality/reorg offline (iter2510-2512)
- Base aplicada 2404, acumulativo 2405-2512. La suite focalizada de finality/reorg se ejecuta con `scripts/verify-impl26-iter2510-finality-offline.sh` y `GOMODCACHE` offline; 3 repeticiones normales y 1 race PASS; `go vet` chain PASS.
- Se verifican 13 casos nominales existentes de receipt canónico, reorganizacion tras comprobacion final, profundidad, evidencia persistida y reconciliacion. No hubo cambios de producción: son verificaciones existentes, agrupadas y ejecutadas con evidencia nueva.
- El inventario `docs/scavium-faucet/phasex-impl26-iter2511-finality-contract-evidence.md` identifica testigos y limites. No atribuirlos automaticamente a contratos formales; 0/46 certificados formalmente. No hay prueba de blockchain real ni suites integrales SQLite/global.
- Proximo: recuperar definicion normativa exacta de los 46 contratos X.1-X.7 y cruzar cada uno con requisitos, implementacion y testigo; agregar testigos faltantes; certificar solo tras acceptance completo. Evaluar fallos dentro del commit SQLite y fencing integrado.
- Porcentaje historico 82% implementado / 18% pendiente sin recertificar. No aplicar aun ni ejecutar blockchain/wallet/fondos reales sin autorizacion.

## Corte 2515 — continuidad
Base aplicada por usuario: 2404. Incremental acumulativo 2405–2515, sin aplicar intermedios. Iter2513–2515: matriz normativa exacta de 46 criterios cruzada con testigos offline iter1461, 42 mapeados y presentes, cuatro no mapeados PX1.1 PX1.2 PX1.3 PX6.1; script JSON y cuatro corrupciones adversariales rechazadas. PX1.1/PX1.2 tienen evidencia estructural parcial en iter1956, NO certificación formal. 0/46 contratos E2E certificados. No hubo cambios de producción en este corte. Pendiente: aceptación ejecutada de contratos, cierre multiproceso RPC/journal/ACK, crash dentro de SQLite Commit, finality/reorg, suites SQLite/global. Mantener 82%/18% histórico. No aplicar todavía; pruebas reales blockchain/Wallet/fondos diferidas hasta cierre y autorización. Entorno Go 1.23.2 y dependencias offline del proyecto: ZIP compartido scavium-go123-dependencies-impl26-v2.zip (166 módulos); GOTOOLCHAIN=local, GOPROXY=off, GOSUMDB=off, GOMODCACHE offline. Próxima iteración 2516: desarrollar ejecución de acceptance con evidencia por contrato, especialmente PX6.1, sin promover tests parciales a certificación E2E.


## Corte 2518 — Continuidad autocontenida

# Iter2516–2518 — aceptación offline ejecutada de contratos PhaseX

- Fuente normativa: `phasex-impl26-iter1227-1229-crossphase-acceptance-matrix.md` (46 contratos).
- Fuente de mapeos y ejecución: `scripts/verify-impl26-iter1461-contract-evidence.py`.
- Comando realmente ejecutado (Go 1.23.2 offline): `GOMODCACHE=/mnt/data/work2405/modcache GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local python3 scripts/verify-impl26-iter1461-contract-evidence.py --output /mnt/data/phase2516-evidence.json`.
- Resultado: `PASS 42 individually mapped offline PhaseX witnesses; 0 fully certified`.
- Evidencia: `docs/scavium-faucet/evidence/iter2516/phase2516-evidence.json` y siete transcripciones JSONL (admin, chain, config, faucet, frontend, httpapi, sqlite). Cada transcripción está asociada a SHA256 en el JSON.
- Iter2517: prueba adversarial del cruce 2514 PASS; inventario 42/46 PASS; verificador documental 1956 PX1.1 y PX1.2 estructura PASS; PX1.3 revisión histórica pendiente; PX6.1 aceptación integral pendiente.
- Iter2518: consolidación documental y empaquetado acumulativo; no se modificó código de producción.

**Distinción esencial:** 42 testigos offline realmente ejecutados NO equivalen a 42 contratos certificados de extremo a extremo. Certificación formal 0/46. Cuatro criterios no cubiertos completamente: PX1.1, PX1.2, PX1.3, PX6.1. No se ejecutó blockchain real, Wallet ni movimientos de fondos. Suites global y SQLite completa no ejecutadas.

**Pendientes:** PX1.3 baseline histórico verificable; PX6.1 acceptance completa; evidencia semántica PX1.1/PX1.2; crash dentro de SQLite Commit; cierre RPC/journal/ACK multiproceso; finality/reorg; suites integrales y pruebas reales autorizadas. Estimación histórica 82% implementado, 18% pendiente, sin recalibrar.

Entorno Go 1.23.2 y dependencias offline del proyecto: archivo `scavium-go123-dependencies-impl26-v2.zip`, 166 módulos, `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOSUMDB=off`, cache offline. Base aplicada 2404; ZIP acumulativo 2405–2518. No aplicar aún.


## Corte 2521 — continuidad y próxima tarea
# Impl26 iter2519–2521 — PX6.1 aceptación parcial ejecutada

## Alcance real
Iter2519: `scripts/verify-impl26-iter2519-px61-offline.sh` ejecutó con Go 1.23.2, GOMODCACHE offline, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local: 13 paquetes funcionales, regresiones SQLite focalizadas y go vet. PASS.

Iter2520: se intentó -race sobre cuatro paquetes y la ejecución excedió el tiempo de la herramienta; NO es PASS. Se repitió de forma segmentada con `go test -race -count=1 -timeout 45s ./cmd/scavium-faucet/internal/worker ./cmd/scavium-faucet/internal/chain`: ambos PASS.

Iter2521: auditoría y ZIP acumulativo. No se modificó código de producción.

## Límites
PX6.1 exige todas las fases previas probadas. El verificador aporta evidencia parcial, NO certifica PX6.1. Suite SQLite completa, suite global, pruebas E2E, 46 certificaciones formales, PX1.3 (sin baseline verificable) y evidencia semántica PX1.1/PX1.2 permanecen pendientes. No hubo blockchain/Wallet/fondos reales.

Estimación histórica 82% implementado / 18% pendiente, no recalibrada. Base aplicada 2404. No aplicar todavía.

Próximo: obtener baseline verificable PX1.3; cerrar PX1.1/PX1.2 semánticos; PX6.1 suites integrales; commit interno SQLite, fencing RPC/journal/ACK, finality/reorg. Mantener Go 1.23.2 y 166 módulos offline. No aplicar ZIP hasta cierre; no pruebas reales sin autorización.


## Corte 2524 — Continuidad
# Iter2522–2524 — SQLite sharding and verified regression

- Base aplicada por usuario: 2404. ZIP incremental acumulativo anterior: 2521.
- Nuevo verificador `scripts/verify-impl26-iter2522-sqlite-shards.py`: descubre `Test*` en SQLite y asigna por SHA-256 de nombre a 32 shards; ejecución offline con deadline, evidencia JSON y parada ante FAIL. La ejecución parcial nunca se presenta como suite integral PASS.
- Ejecución 2522: shards 0 y 1 PASS, 48+53=101 tests.
- Ejecución 2523: shards 2, 3 y 4 PASS, 50+29+44=123 tests. Total 224 tests PASS en cinco shards.
- Shard 5 FAIL dos veces, siempre `TestRenewingBatch352SurvivesSlowReceipt` (reconciliación de receipt de 4 segundos, TTL 3 segundos): `inspect claim "rpc-inspection-235": reconciliation writer lost its fence`.
- Reproducción aislada `go test -count=1 -timeout 35s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRenewingBatch352SurvivesSlowReceipt$'` FAIL con mismo error.
- Hipótesis técnica NO resuelta: `pinnedRecoveryToken2228` compara la expiración previamente observada al reingresar luego de RPC lento; el heartbeat puede haber renovado en SQLite mientras tanto, pero el callback de token no fue consultado durante la espera. No eliminar esta protección sin demostrar ausencia de resurrección tras pérdida de autoridad y mantener las regresiones 2416/2417/2228/2232/2409. No se hizo un parche inseguro.
- Evidencias: `docs/scavium-faucet/evidence/iter2522/` con logs parciales. El shard 5 bloquea la certificación SQLite y PX6.1.
- No hubo modificaciones de producción en este corte; se identificó y reprodujo un fallo de integración que requiere solución de fencing demostrable.
- Estado: 42 testigos offline de contrato ejecutados anteriormente, 0/46 contratos formalmente E2E certificados; estimación histórica 82% / 18%, no recalibrada.
- Pendientes: resolver falla de lease con continuidad de heartbeat verificable, luego reejecutar shard 5 y restantes 6–31; PX1.3 baseline verificable; PX1.1/PX1.2 semánticos; PX6.1 integral; fencing RPC/journal/ACK, crash dentro de Commit, reorg/finality y E2E autorizado.
- No ejecutar blockchain real, Wallet ni fondos. Go 1.23.2 con cache offline de 166 módulos (`scavium-go123-dependencies-impl26-v2.zip`), `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOSUMDB=off`.


## Corte 2527 — corrección funcional de continuidad del lease

- Base aplicada por el usuario: 2404; overlay acumulativo previo: 2524.
- Iter2525: se reprodujo en Go 1.23.2 offline `TestRenewingBatch352SurvivesSlowReceipt` (FAIL, 4.03 s).
- Iter2525: se modificó producción en `reconciliation_batch_fenced_iter321.go` y `reconciliation_batch_renewing_iter348.go`. La ruta renovable registra continuidad de publicaciones de heartbeat, y la ruta fija conserva `pinnedRecoveryToken2228` estricto. El heartbeat rechaza publicaciones tardías y cambios de generación; las pérdidas quedan latched.
- Iter2526: tres tests adversariales añadidos para continuidad, pérdida irreversible y ABA de generación.
- Evidencia: `go test -run 'TestPinnedContinuity2526|TestRenewingBatch352|TestRenewingBatch353|TestRecovery2416|TestRecovery2417|TestRenewingBatch1010|TestRenewingPreflight423' -count=1` PASS; `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS.
- Intento `go test -race` focalizado: timeout de herramienta durante compilación/ejecución; NO declarar PASS.
- Riesgo restante: completar suites SQLite 5-31, repetir race, revisar garantías de fencing multiproceso y certificación E2E. No se realizaron pruebas reales de blockchain, Wallet o fondos.
- Estado estimado conservador: 82 % implementado / 18 % pendiente; 42 testigos offline ejecutados históricamente; 0/46 certificados E2E.
- Recomendación: no aplicar aún este acumulativo, hasta cierre de suites y validación integral.


## Continuidad Corte2532 (acumulativo sobre 2404)

Iter2529–2532: 32/32 shards SQLite offline PASS, 1405 tests con inventario común; regresión lease -race focalizada PASS. Sin cambios de producción en 2529–2532. Ver `phasex-impl26-iter2529-2532-sqlite-32-shards.md` y evidencia JSON. Base aplicada 2404, no aplicar aún el acumulativo 2532. Estimación histórica 82% / 18%; 42 testigos offline históricos, 0/46 certificaciones formales. Próximo: suite SQLite integral, race ampliado, RPC-journal-ACK multiproceso, Commit crash, PX1.1/PX1.2/PX1.3/PX6.1, finality/reorg; pruebas blockchain/Wallet/fondos reales solo tras completar y autorizar.

## Corte 2533 (2026-11-25)
Base aplicada 2404; ZIP acumulativo 2533 contiene cambios desde 2405. 32/32 particiones SQLite PASS del corte 2532; ejecución integral SQLite iniciada en 2533 pero SIN resultado final verificable (límite de herramienta). Nuevo script `scripts/verify-impl26-iter2533-sqlite-integral-offline.sh` conserva logs, exit-code y SHA256. No hubo cambios de producción en 2533. Pendientes: SQLite integral, race, RPC/journal/ACK multiproceso, interrupciones Commit, PX1.1/1.2/1.3/6.1, reorg/finalidad, 46 certificaciones formales. Estado estimado 82%/18%; 0/46 E2E. Pruebas reales de fondos/wallet/blockchain diferidas.


## Corte 2538 (2026-11-25) — actualización obligatoria
- Base aplicada 2404. Acumulativo 2538 incluye cambios 2405–2538; NO aplicar todavía.
- 13 tests SQLite focalizados normales PASS, 5 con `-race` PASS; logs y script en el ZIP.
- Suite SQLite integral diferida por autorización del usuario hasta cierre funcional y ejecución en su servidor; NO declararla PASS.
- Pendientes: interrupciones internas SQLite `Commit`, RPC→journal→ACK multiproceso, PX1.1/PX1.2/PX1.3/PX6.1, finality/reorg y certificación 46 contratos. 82%/18% estimado, 0/46 E2E.
- **Entorno Go 1.23.2 y dependencias offline del proyecto:** usar Go >=1.23.2 con GOTOOLCHAIN=local, GOPROXY=off y el ZIP compartido `scavium-go123-dependencies-impl26-v2.zip` (166 módulos). No efectuar pruebas reales de blockchain/wallet/fondos sin autorización.


## Corte 2541 (append-only)
Base aplicada por usuario 2404. Incremental acumulativo 2541 incorpora corrección real del token inicial en `reconciliation_batch_fenced_iter321.go` y pruebas `reconciliation_continuity_iter2540_test.go`. Regresiones de continuidad/lease PASS dos repeticiones y `go vet` PASS. No ejecutar SQLite integral aquí: se acordó diferirla al servidor del usuario. Pendientes: RPC/journal/ACK multiproceso, Commit interno, PX1.1/PX1.2/PX1.3/PX6.1, finality/reorg, 46 contratos (0 E2E). 82%/18% estimado. No aplicar aún; no realizar blockchain/wallet/fondos reales sin autorización.


---

# Actualización de corte 2543

# SCAVIUM Faucet — Impl26 — iteraciones 2542–2543

Base aplicada por el usuario: 2404. Acumulativo anterior: 2541.

## Cambio de producción 2542
En `reconciliation_batch_renewing_iter348.go`, si una renovación SQLite aparentemente exitosa no demuestra continuidad temporal/identidad de lease, el heartbeat ahora cancela `runCtx`, entrega error de autoridad perdida y termina inmediatamente, en lugar de esperar la siguiente comprobación del batch. La autoridad inválida sigue enclavada en `continuous=false`; los writes continúan protegidos por fencing independiente.

## Evidencia ejecutada
- Go 1.23.2, GOMODCACHE=/mnt/data/impl26-offline-cache, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local.
- `go test -count=1 -timeout 70s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestRenewingBatch(352|353)|TestPinnedContinuity(2526|2540|2541)'`: PASS (4.309s).
- Misma selección con `-race -timeout 90s`: PASS (5.830s).
- `go vet ./cmd/scavium-faucet/internal/store/sqlite`: PASS.

## Limitaciones y próximos trabajos
- No se ejecutó SQLite integral por acuerdo expreso: se difiere al servidor del usuario al cierre.
- No se ejecutaron pruebas reales blockchain/Wallet/fondos.
- Falta test adversarial determinista que inyecte renovación tardía y compruebe cancelación inmediata; no declarar certificado este comportamiento solo por regresiones.
- Cerrar RPC/journal/ACK multiproceso, interrupciones internas de Commit, finalidad/reorg, PX1.1/1.2/1.3/6.1 y certificación 46 contratos.
- Estado estimado conservador: 82% implementado / 18% pendiente; 0/46 E2E certificados.
- No aplicar aún el ZIP hasta cierre funcional mayor.


## Corte 2546 — continuidad adicional

# SCAVIUM Faucet Impl26 — Iteraciones 2544–2546

Base aplicada por usuario: 2404. Incremental acumulativo anterior: 2543. Este corte agrega una prueba adversarial focalizada; no cambia código de producción.

## Hito 2544: fallo real del heartbeat durante RPC bloqueado
Archivo: `cmd/scavium-faucet/internal/store/sqlite/reconciliation_heartbeat_failfast_iter2544_test.go`.
La prueba inicia un RPC de recibo que espera cancelación, cierra la conexión SQLite tras confirmar el inicio de RPC, y verifica cancelación del RPC, error de renovación y ausencia de broadcast. El cierre impide release durable; el test no lo confunde con cleanup exitoso.

## Hito 2545: regresión y detector de carreras
- `go test -count=1 -timeout 25s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestRenewingBatch2544HeartbeatFailureCancelsBlockedRPC|TestRenewingBatch352SurvivesSlowReceipt|TestPinnedContinuity2540'` => PASS.
- `go test -race -count=2 -timeout 50s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestRenewingBatch2544HeartbeatFailureCancelsBlockedRPC|TestRenewingBatch353CancelsBlockedReceiptAndReleases|TestPinnedContinuity2541'` => PASS.
- `go vet ./cmd/scavium-faucet/internal/store/sqlite` => PASS.
- Entorno: Go 1.23.2; GOPROXY=off; GOSUMDB=off; GOTOOLCHAIN=local; GOMODCACHE=/mnt/data/impl26-offline-cache.

## Hito 2546: consolidación
La nueva prueba acredita cancelación ante error de renovación; NO inyecta una renovación tardía que devuelva éxito después del vencimiento y NO demuestra cierre formal de RPC/journal/ACK ni 46 contratos. No se ejecutó SQLite integral (diferida para el servidor del usuario), blockchain/Wallet/fondos ni suite global.

Estado estimado conservador: 82% implementado / 18% pendiente; 0/46 certificados formalmente E2E. Próximos: prueba determinista de renovación tardía, integración multiproceso RPC/journal/ACK, puntos internos de Commit, finalidad/reorg y PX1.1/1.2/1.3/6.1. No aplicar aún: seguir acumulando hasta cierre funcional mayor.


## Iteraciones 2547-2549 — cierre determinista del limite de renovacion
- Produccion: `reconciliation_batch_renewing_iter348.go` usa `renewalContinuity2547` para rechazar publicaciones tardias, identidad cambiada, expiracion retrocedida o ya vencida, evaluadas al momento de publicar la renovacion.
- Pruebas nuevas: `reconciliation_renewal_continuity_iter2547_test.go` (limite antes/igual/despues del vencimiento, identidad, generacion, rollback, token expirado).
- Evidencia ejecutada Go 1.23.2, offline: pruebas focalizadas de continuidad y renewing PASS; `go vet` SQLite PASS; pruebas de continuidad con `-race` PASS.
- No se ejecuto la suite SQLite integral, por acuerdo. Sin pruebas reales de blockchain/Wallet/fondos. 0/46 certificaciones E2E. Estado estimado historico 82%/18%.
- Proximo: inspeccionar puntos RPC->journal->ACK y cierres multiproceso, interrupciones internas de Commit y finality/reorg; cerrar PX1.1/PX1.2/PX1.3/PX6.1. No aplicar aun.

Entorno Go 1.23.2 y dependencias offline del proyecto: archivo compartido scavium-go123-dependencies-impl26-v2.zip, 166 modulos; GOTOOLCHAIN=local, GOPROXY=off, GOSUMDB=off. Base aplicada 2404; acumulativo pendiente 2549.


## Corte 2550 — continuidad
Base aplicada por el usuario: 2404. Último ZIP acumulativo: 2550 (incluye 2405–2550). No aplicar todavía.
Iter2550: cambio de producción para no publicar un token de renovación rechazado ni utilizarlo al liberar un lease; `nil` se rechaza. Regresiones focalizadas PASS con Go 1.23.2 offline. Suite SQLite integral diferida al entorno del usuario, por acuerdo. Pruebas reales blockchain/wallet/fondos suspendidas. Estimación histórica 82% implementado, 18% pendiente; 0/46 certificados E2E.
Pendientes: prueba adversarial integrada de token malformado al liberar, circuito multiproceso RPC→journal→ACK, interrupciones internas SQLite Commit, finalidad/reorg, PX1.1/PX1.2/PX1.3/PX6.1 y certificación. Próxima iteración 2551: agregar prueba determinista de cleanup y continuar cierre funcional.


## Continuidad corte 2552 — acumulativo sobre base aplicada 2404

Último ZIP generado: `scavium-netgen-phaseX.impl26.iter2552.acumulativo-desde2404.zip`. Integra 2551–2552: extracción de `publishRenewedCleanupToken2551`, prueba adversarial de token de limpieza, regresiones focalizadas normal/-race y go vet PASS. La suite SQLite integral permanece DIFERIDA PARA EL SERVIDOR DEL USUARIO por acuerdo expreso, sin bloquear desarrollo. Pendientes: cierre multiproceso RPC → journal → ACK, interrupciones internas Commit, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1, certificación formal 46 contratos. 82% estimado implementado, 18% pendiente, 0/46 E2E certificado. No aplicar todavía. Las pruebas reales blockchain/Wallet/fondos siguen suspendidas. Próxima iteración 2553: priorizar integración multiproceso y defectos funcionales demostrables, sin repetir suites integrales.


## Corte 2554 — actualización incremental (leer antes de continuar)
# SCAVIUM Faucet Impl26 — iteraciones 2553–2554

## Producción

En `internal/worker/worker.go`, `seenClaimIDs2553` rechaza una segunda reserva del mismo ID durante un poll antes de invocar al sender. El hash único por lote no impedía que un adaptador de cola devolviera el mismo ID con hashes distintos. Ante repetición se detiene el lote sin `Fail`, `Ack` ni nueva emisión, preservando el estado para reconciliación.

## Pruebas reales

- `go test ./cmd/scavium-faucet/internal/worker -count=1 -timeout 120s`: PASS.
- `go test -race ./cmd/scavium-faucet/internal/worker -count=1 -timeout 120s`: PASS.
- `go vet ./cmd/scavium-faucet/internal/worker`: PASS.
- Dos casos: reserva repetida después de ACK y reserva repetida después de Fail pre-broadcast.
- Go 1.23.2, GOPROXY=off, GOSUMDB=off, caché offline.

## Límites

No demuestra cierre RPC → journal → ACK multiproceso, SQLite integral ni certificación E2E. La prevención de doble envío es local al lote; la unicidad durable interprocesos sigue a cargo del almacenamiento.

## Próximo paso

Verificar unicidad de identidad y ACK bajo dos procesos y fallos internos de commit, sin ejecutar la suite integral ni pruebas reales de fondos hasta autorización.

El ZIP 2554 es acumulativo desde la base 2404. Próxima iteración: 2555. No aplicar todavía sin instrucción expresa; no correr SQLite integral ni blockchain real.


## Corte 2556 — continuidad actual
# Implementación 26 — iteraciones 2555–2556: limpieza segura de reservas repetidas

Base aplicada: 2404. Corte previo: 2554. Incremental acumulativo: 2556 (NO aplicar aún).

## Defecto de producción y corrección
Un adaptador de cola puede devolver un claim.ID ya enviado y ACKed en el mismo poll, esta vez en una respuesta parcial con error, una respuesta malformada con más de una reserva o una reserva que cancela el contexto. Las rutas de limpieza anteriores llamaban ReleaseUnsentClaim sobre el ID ya procesado, pudiendo deshacer o competir con el ACK. Se añadió barrera seenClaimIDs2553 en las tres rutas; no se libera el ID previamente procesado y se conserva error explícito de reconciliación. Se siguen liberando los IDs nuevos no enviados cuando es seguro.

## Evidencia real
- go test ./cmd/scavium-faucet/internal/worker -count=1 -timeout 90s: PASS.
- go test -race ./cmd/scavium-faucet/internal/worker -count=2 -timeout 120s: PASS.
- go vet ./cmd/scavium-faucet/internal/worker: PASS.
- TestWorker2555NeverReleasesPriorACKDuringReplayCleanup: tres subcasos error/malformed/cancel PASS.
- Go 1.23.2; GOMODCACHE=/mnt/data/impl26-offline-cache, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local.

## Límites y próximos pasos
Esta barrera es por lote y no sustituye la unicidad durable SQLite/journal multiproceso. Quedan RPC→journal→ACK entre procesos, fallos internos de SQLite Commit, finalidad/reorg, PX1.1/1.2/1.3/6.1 y certificación formal 46 contratos. 0/46 E2E; 82%/18% estimación histórica sin incremento. Suite SQLite integral diferida para servidor del usuario. Prohibidas pruebas reales blockchain/Wallet/fondos sin autorización.


## Corte incremental 2558 — novedad obligatoria
# Implementacion 26 — Iteraciones 2557-2558: evidencia de sender previa al ACK

## Alcance y causa
En el circuito RPC -> ACK, el worker comprobaba el hash de un Send exitoso pero no rechazaba metadatos contradictorios que el adaptador devolviera para otro destinatario, importe o token. Un ACK basado en esos datos podia atribuir evidencia ajena a la reserva actual.

## Cambio de produccion
`worker.go`: `validateSenderPayoutEvidence2557` valida cada campo de evidencia no vacio contra el reclamo reservado. Se ejecuta despues del Send y antes del ACK. Una contradiccion es ambigua post-broadcast: detiene el lote, mantiene la reserva `sending`, no ejecuta Fail ni ACK, y exige reconciliacion. La compatibilidad de adaptadores historicos que solo devuelven hash se conserva; esos campos ausentes no constituyen prueba positiva. El sender real devuelve todos los campos.

## Pruebas reales en este entorno
- `go test ./cmd/scavium-faucet/internal/worker -count=2 -timeout 90s`: PASS.
- `go test -race ./cmd/scavium-faucet/internal/worker -count=2 -timeout 120s`: PASS.
- `go vet ./cmd/scavium-faucet/internal/worker`: PASS.
- Adversariales: destinatario, importe, tipo/direccion/ID/simbolo/decimales del token contradictorios; sin ACK/Fail; resultado consistente y legacy hash-only: PASS.
- Go 1.23.2, `GOMODCACHE=/mnt/data/impl26-offline-cache`, `GOPROXY=off`, `GOSUMDB=off`, `GOTOOLCHAIN=local`.

## Limites
No se realizo suite SQLite integral ni pruebas reales blockchain/wallet/fondos. No demuestra cierre multiproceso RPC -> journal -> ACK. La validacion de campos ausentes en adaptadores legacy sigue dependiendo del contrato del sender y de la validacion durable SQLite.

## Estado y siguiente prioridad
Estimacion historica 82% implementado, 18% pendiente; 0/46 contratos E2E certificados. Siguiente: cierre de invariantes y recuperacion entre procesos RPC -> journal -> ACK, puntos de interrupcion SQLite Commit, finalidad/reorg y PX1.1/PX1.2/PX1.3/PX6.1. No aplicar este incremental hasta cierre funcional mas amplio.

El ZIP 2558 es acumulativo desde 2404 e incluye todos los archivos de 2556. Mantener Go 1.23.2 y dependencias offline del proyecto. Continuar desde 2559; no repetir suites SQLite integrales en este entorno ni pruebas reales blockchain/Wallet/fondos sin autorizacion.


## Continuidad del corte 2562
# SCAVIUM Faucet PhaseX impl26 — iteraciones 2559–2560

Base: incremental acumulativo 2558, derivado de 2404. Este corte 2562 es acumulativo y no se recomienda aplicar todavía.

## Hito 2559: validación temprana de ciclo de vida del sender
Se añadió en `worker.go` una comprobación previa al ACK que rechaza estados de transacción distintos de vacío/`sent`, importes negativos o mayores a uint256, decimales fuera de uint8, contadores mayores a int64, marcas de tiempo invertidas o futuras. En caso de contradicción, el claim queda en `sending` para reconciliación, sin ACK ni Fail. Esta comprobación complementa, pero no sustituye, los controles durables SQLite.

## Hito 2560: compatibilidad y bloqueo de siguiente reserva
Se agregaron regresiones positivas para adaptadores legacy y resultados `sent`, y una regresión que verifica que la primera contradicción detiene el lote sin un segundo Send. El caso positivo inicialmente falló por metadatos contradictorios del propio fixture; se corrigió y se repitieron todas las pruebas.

## Verificaciones efectivamente ejecutadas
- `go test ./cmd/scavium-faucet/internal/worker -count=3 -timeout 120s`: PASS.
- `go test -race ./cmd/scavium-faucet/internal/worker -count=2 -timeout 120s`: PASS.
- `go vet ./cmd/scavium-faucet/internal/worker`: PASS.
- Go 1.23.2, GOMODCACHE offline `/mnt/data/impl26-offline-cache`, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local.
- No se ejecutó suite SQLite integral ni pruebas reales blockchain/Wallet/fondos.

## Estado y pendientes
Estimación histórica: 82% implementado, 18% pendiente, 0/46 contratos E2E formalmente certificados. Pendientes: cierre multiproceso RPC→journal→ACK, interrupciones internas SQLite Commit, finalidad/reorg, PX1.1/PX1.2/PX1.3/PX6.1 y certificación. No confundir defensa adicional del worker con cierre integral de estos hitos.


## Actualizacion 2561-2562
La base acumulativa mas reciente es 2562 desde 2404. Se implemento validacion de timestamps completos en evidencia del sender antes de ACK; worker suite x2, -race x2 y vet PASS. El resto del plan sigue abierto, en particular RPC->journal->ACK multiproceso, Commit crash boundaries, finalidad/reorg, PX1.1/PX1.2/PX1.3/PX6.1 y 46 E2E. SQLite integral diferida para servidor del usuario; pruebas reales chain/Wallet prohibidas hasta autorizacion. Go 1.23.2 offline y archivo compartido scavium-go123-dependencies-impl26-v2.zip con 166 modulos. Mantener auditoria append-only, ZIP acumulativo y no aplicar aun.


## Corte 2564 — continuidad actualizada
- Base aplicada 2404; incremental acumulativo hasta 2564, NO aplicado. Iter2563-2564: worker valida que sender submission no contenga receipt counters (BlockNumber/GasUsed != 0). Pruebas worker x2, race x2, vet PASS.
- Estimacion historica 82% implementado / 18% pendiente; 0/46 contratos formalmente certificados.
- Pendientes: RPC->journal->ACK multiproceso y crash points, SQLite Commit interno, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1, certificacion 46 contratos.
- Entorno Go 1.23.2 y dependencias offline del proyecto: ZIP compartido scavium-go123-dependencies-impl26-v2.zip, 166 modulos; GOMODCACHE=/mnt/data/impl26-offline-cache en este entorno, GOTOOLCHAIN=local, GOPROXY=off, GOSUMDB=off.
- Suite SQLite integral diferida para servidor del usuario. No ejecutar pruebas reales blockchain, Wallet ni fondos sin cierre y autorizacion. No recomendar aplicar hasta cierre funcional mas amplio.
- Proxima tarea: revisar atomicidad durable de journal/ACK y SIGKILL multiproceso, priorizando defectos de produccion reales, no repetir tests sin nueva cobertura.


## Corte 2566 - continuidad
- Base aplicada 2404; ZIP acumulativo desde 2404 hasta 2566 NO aplicado. Incluye todos los archivos del incremental 2564.
- Iter2565-2566: `Store.Ack` rechaza receipt counters prematuros (`BlockNumber`, `GasUsed`) y timestamps incompletos. Test de rollback + retry valido PASS. Regresiones SQLite focalizadas count=2 PASS; -race PASS; vet PASS.
- Implementacion estimada historica 82%, pendiente 18%; 0/46 contratos E2E formalmente certificados.
- Proxima tarea: cerrar RPC->journal->ACK multiproceso con crash points dentro de Commit y verificar recuperacion; luego finality/reorg y PX1.1/PX1.2/PX1.3/PX6.1. Evitar iteraciones solo documentales.
- Entorno Go 1.23.2 y dependencias offline del proyecto: archivo compartido `scavium-go123-dependencies-impl26-v2.zip` con 166 modulos; en este entorno `GOMODCACHE=/mnt/data/impl26-offline-cache`, `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOSUMDB=off`.
- Suite SQLite integral diferida al servidor del usuario. Prohibidas pruebas reales de blockchain, Wallet o fondos sin cierre y autorizacion. No recomendar aplicar antes del cierre funcional mas amplio.


## Actualización iteración 2567 (obligatoria para continuidad)

Último corte acumulativo 2567 desde base 2404. Corrección de producción en `store.go`: Store.Ack compara destinatario/token/importe/decimales explícitos con la reserva original en la misma transacción SQLite; preserva adaptadores hash-only. Regresión `ack_reservation_binding_iter2567_test.go` cubre cuatro contradicciones, rollback y ACK corregido; tests focalizados, -race y go vet PASS. Informe: `phasex-impl26-iter2567-durable-ack-reservation-binding.md`. Próximo trabajo: cierre multiproceso RPC→journal→ACK, fallas internas de Commit y recuperación; no repetir únicamente validaciones periféricas. SQLite integral diferida al servidor del usuario. No pruebas reales de blockchain/Wallet/fondos. 82 % implementado, 18 % pendiente estimado; 0/46 E2E certificados. No aplicar aún. Dependencias offline compartidas `scavium-go123-dependencies-impl26-v2.zip` (166 módulos), Go 1.23.2, GOTOOLCHAIN=local.


## Actualización autocontenida del corte 2569 (2026-11-25)
Base aplicada 2404; ZIP acumulativo 2569. Iteraciones 2568–2569: `Store.Ack` contrasta símbolo, tipo y dirección del contrato del token con la reserva original cuando esos campos están presentes; rollback ante contradicción. Regresiones adversariales y positiva PASS, `-race` dos repeticiones PASS, `go vet` SQLite PASS. SQLite integral diferida al servidor del usuario; sin pruebas reales de blockchain, Wallet ni fondos. Estimación histórica 82 % implementado, 18 % pendiente; E2E 0/46. Siguiente tarea 2570: concentrarse en RPC → journal → ACK multiproceso y fallos internos de Commit, no repetir exclusivamente validaciones aisladas. No aplicar aún el incremental hasta un cierre funcional más amplio. Dependencias offline compartidas: `scavium-go123-dependencies-impl26-v2.zip` (166 módulos); Go 1.23.2, `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOSUMDB=off`, `GOMODCACHE` apuntando al caché extraído.


## Actualizacion corte 2571 (acumulativo desde 2404)

El ultimo incremental es 2571, NO APLICADO. Correccion de fixtures historicos `makeSentClaim624` y `TestAckRecordsTransactionRow` incompatibles con el ACK durable 2567-2569; sin cambios en produccion. `Test(Ack|Watcher)` PASS x2 y multiproceso seleccionado `-race` PASS. Estado 82%/18%, 0/46 E2E certificados. Proxima prioridad: cierre real RPC -> journal -> ACK multiproceso, SQLite Commit interno, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1. Suite SQLite integral diferida para servidor del usuario; no blockchain/wallet/fondos reales. Entorno Go 1.23.2 y dependencias offline del proyecto: archivo compartido scavium-go123-dependencies-impl26-v2.zip (166 modulos), GOTOOLCHAIN=local, GOPROXY=off, GOSUMDB=off. No pedir aplicacion hasta cierre funcional mayor.


## Corte 2573 — continuidad obligatoria
- Base aplicada por el usuario: 2404. Último ZIP acumulativo preparado: 2573; no aplicar todavía.
- 2572: guardia de creación de contrato firmada en `PrepareSignedTransaction`.
- 2573: guardia de gas cero firmado en `PrepareSignedTransaction`.
- Regresiones focalizadas, -race y vet SQLite PASS; suite SQLite integral diferida.
- Pendiente principal inmediato: validar semántica completa de transferencia nativa y ERC-20 contra reserva, adaptar fixtures históricos sin relajar seguridad; luego RPC→journal→ACK multiproceso y puntos internos de Commit.
- Otros pendientes: finalidad/reorg, PX1.1/PX1.2/PX1.3/PX6.1, certificación E2E 0/46.
- Estimación histórica 82% implementado, 18% pendiente. No ejecutar pruebas reales blockchain/Wallet/fondos hasta autorización.
- Entorno Go 1.23.2 y dependencias offline del proyecto: `scavium-go123-dependencies-impl26-v2.zip`, 166 módulos. Usar GOTOOLCHAIN=local, GOPROXY=off, GOSUMDB=off y GOMODCACHE configurado a caché extraído.
- Conservar auditoría `phasex-impl26-static-implementation-audit.md` de modo append-only.


## Continuidad específica corte 2575 (2026-11-25)

Se aplicaron iteraciones 2574–2575 sobre el acumulativo 2573 (base original 2404): `signed_attempts_iter77.go` valida gas intrínseco mínimo de transacciones firmadas, calldata y listas de acceso antes de escribir el journal. Regresiones focalizadas x2 PASS, `-race` x2 PASS y `go vet` PASS. Informe: `docs/scavium-faucet/phasex-impl26-iter2574-2575-intrinsic-gas-journal.md`. No se ha aplicado incremental por el usuario. Estado estimado 82% implementado, 18% pendiente, 0/46 certificados. Próxima prioridad: vincular payload firmado con destinatario/importe/transfer ERC-20 de la reserva sin romper fixtures; después cerrar RPC→journal→ACK multiproceso y puntos de Commit. No correr SQLite integral aquí; reservar pruebas reales de cadena/Wallet/fondos hasta autorización. Entregar ZIP acumulativo desde 2404, audit append-only y handoff. Dependencias offline compartidas `scavium-go123-dependencies-impl26-v2.zip` y Go 1.23.2.


# Actualizacion corte 2576


## Iteracion 2576 - Tipos EVM admitidos en el journal firmado

Cambio de produccion en `cmd/scavium-faucet/internal/store/sqlite/signed_attempts_iter77.go`: `PrepareSignedTransaction` solo acepta tipos legacy (0), access-list EIP-2930 (1) y dynamic-fee EIP-1559 (2). Rechaza EIP-4844 blob y EIP-7702 set-code antes de persistir el journal. Una reserva de faucet no autoriza publicar blobs ni modificar codigo de cuentas. La validacion de firma, hash, nonce, chain ID y gas intrinseco permanece vigente.

Nueva prueba `signed_tx_type_iter2576_test.go`: ambos tipos rechazados sin registros persistidos; posterior EIP-1559 valido aceptado. Regresiones `TestPrepareSigned|TestAck|TestSigned` dos repeticiones PASS; nuevas pruebas con `-race` dos repeticiones PASS; `go vet` SQLite PASS. No se ejecuto suite SQLite integral, blockchain real, Wallet ni fondos. No equivale a validacion semantica completa del payload ni cierre multiproceso.

Estado historico estimado: 82% implementado / 18% pendiente; E2E 0/46. Proxima prioridad: vincular transferencias nativas/ERC20 firmadas con reserva sin romper fixtures historicos, luego cierre RPC-journal-ACK, interrupciones Commit, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1. No aplicar aun; acumulativo desde 2404.


## Corte 2577 — continuidad incremental

Base aplicada por el usuario: 2404. Último acumulativo producido: 2577, no aplicado.
Cambio de producción: `PrepareSignedTransaction` rechaza transacciones EIP-1559 cuyo `GasTipCap` supera `GasFeeCap`, antes de persistir el journal. Prueba nueva: `signed_fee_cap_iter2577_test.go`, rechazo sin escritura y aceptación de una tarifa coherente.
Verificación efectiva: pruebas focalizadas `go test` y `go test -race` (dos repeticiones), y `go vet` SQLite, PASS con Go 1.23.2 y dependencias offline. No se ejecutó la suite integral SQLite ni pruebas reales de blockchain/wallet/fondos.
Estado estimado histórico: 82% implementado, 18% pendiente, 0/46 E2E formalmente certificados. No aumentar sin cierre verificable.
Pendientes: vincular semánticamente payload nativo y ERC-20 con reserva (incluyendo adecuación de fixtures), cierre multiproceso RPC → journal → ACK, interrupciones internas de Commit, finalidad/reorg, PX1.1/PX1.2/PX1.3/PX6.1 y certificación.
Reglas: iterar internamente, entregar acumulativo desde 2404 con solo archivos intervenidos/nuevos, mantener auditoría append-only, no aplicar hasta cierre funcional mayor, no realizar pruebas reales sin autorización.
Entorno Go 1.23.2 y dependencias offline del proyecto: archivo compartido `scavium-go123-dependencies-impl26-v2.zip` (166 módulos); usar `GOMODCACHE=/mnt/data/impl26-offline-cache GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local` en este entorno; en servidor del usuario configurar ruta equivalente.


## Continuidad — corte 2578 (2026-11-25)
Ultimo ZIP acumulativo desde 2404: scavium-netgen-phaseX.impl26.iter2578.acumulativo-desde2404.zip.
Cambio de produccion: sender compara GasTipCap, GasFeeCap y AccessList de transaccion firmada contra la solicitada; test adversarial `TestSameSignedEnvelope2578RejectsPriorityFeeAndAccessListChanges` PASS. Suite chain PASS, race focal PASS, vet PASS.
Prioridad: vinculacion semantica completa payload firmado con reserva (nativa/ERC20), compatibilidad fixtures; cierre RPC -> journal -> ACK multiproceso y crash Commit; finality/reorg; PX1.1/PX1.2/PX1.3/PX6.1; 46 E2E. No correr SQLite integral aqui ni blockchain real; usuario lo realizara al finalizar. No aplicar ZIP aun. Estimacion historica 82% completado/18% pendiente, 0/46 certificados.
Entorno Go 1.23.2 y dependencias offline del proyecto: ZIP compartido scavium-go123-dependencies-impl26-v2.zip (166 modulos); GOTOOLCHAIN=local, GOPROXY=off, GOSUMDB=off, GOMODCACHE=/mnt/data/impl26-offline-cache.


# Continuidad adicional — Corte 2581
# Iteración 2581 — versión persistida de reserva y validación semántica

## Cambios verificados
- Migración 020: `signed_payout_reservation_version` con valor por defecto 0 y restricción 0/1. Las filas históricas permanecen en 0 incluso si tienen `token_id`.
- Los tres caminos de creación de reclamos del store escriben explícitamente versión 1, dentro de su transacción de creación.
- `PrepareSignedTransaction` lee versión y reserva en la misma transacción SQLite del journal. Para versión 1 valida transferencia nativa (destinatario, valor, ausencia de calldata) o ERC-20 (contrato, valor nativo 0, selector y ABI canónica de transfer, destinatario e importe). Rechaza contradicciones antes del INSERT.
- Se conserva la compatibilidad histórica de versión 0, sin inferir la versión a partir de token_id.
- Pruebas `signed_reservation_version_iter2581_test.go`: rechazo y posterior aceptación de nativo/ERC-20; legado 0; versión nueva 1; creación del store 1.

## Evidencia de pruebas
- `go test .../sqlite -run 'TestPrepare|TestAck|TestSigned|TestReservationVersion|TestCreateClaim|TestMigrate' -count=2`: PASS.
- `go test -race .../sqlite -run 'TestReservationVersion2581|TestPrepareSigned2581|TestPrepareSigned870' -count=2`: PASS.
- `go test .../chain -count=1`: PASS.
- `go vet .../sqlite`: PASS.
- No se ejecutó la suite SQLite integral ni E2E blockchain/Wallet/fondos.

## Riesgos y trabajo pendiente
- La columna de versión todavía puede ser alterada por SQL administrativo directo: se requiere protección de inmutabilidad con una migración de trigger compatible con el splitter SQL o un mecanismo equivalente, más pruebas de manipulación y recuperación. No declarar la versión a prueba de corrupción.
- Las reservas históricas versión 0 conservan la ruta antigua; hace falta política de cierre, reconciliación o migración explícita sin reinterpretarlas automáticamente.
- Falta RPC→journal→ACK multiproceso, crash en Commit, finality/reorg y contratos PX1.1/PX1.2/PX1.3/PX6.1; 0/46 E2E formalmente certificados.
- Estimación conservadora: 82% implementado, 18% pendiente; NO aplicar todavía este acumulativo.

## Entorno Go 1.23.2 y dependencias offline del proyecto
Se mantiene Go 1.23.2 y el ZIP compartido scavium-go123-dependencies-impl26-v2.zip (166 módulos). Usar GOMODCACHE offline, GOPROXY=off, GOSUMDB=off y GOTOOLCHAIN=local. No correr pruebas reales de blockchain/Wallet/fondos antes de cerrar pendientes y obtener autorización.


## Actualización autocontenida: corte 2583

Base acumulativa 2404; último corte válido 2583. Iter2582-2583: migración 021 con trigger de inmutabilidad de `signed_payout_reservation_version` y soporte explícito de migración SQL de instrucción única. Pruebas de upgrade/downgrade, no mutación tras rechazo, actualización normal y persistencia tras reapertura PASS; regresiones focalizadas de Prepare/Ack/Signed PASS, `-race` focal PASS, `go vet` PASS. Históricos versión 0 permanecen sin certificación semántica retroactiva. Próximas tareas: auditar inmutabilidad económica; cierre RPC→journal→ACK multiproceso, interrupciones de Commit, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1 y 46 E2E. 82%/18% estimado; 0/46 certificados. No aplicar todavía.

### Entorno Go 1.23.2 y dependencias offline del proyecto
Archivo compartido `scavium-go123-dependencies-impl26-v2.zip`, 166 módulos. Usar Go 1.23.2, `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOSUMDB=off` y `GOMODCACHE` offline. Suite SQLite integral y pruebas reales blockchain/Wallet/fondos reservadas para servidor y autorización del usuario.


## Corte 2585 — protección económica posterior al journal
Base aplicada: 2404; acumulativo anterior: 2583. Migración 022 instala trigger SQLite para impedir cambios de address, amount_wei, token_type, token_address, token_id, token_decimals y token_symbol en reservas versión 1 una vez que exista signed_transaction_attempts para el claim. Comparación NULL-safe con IS NOT. Mantiene cambios de status/updated_at, actualizaciones económicas idempotentes, y compatibilidad de versión 0. Pruebas: dos conexiones independientes, cierre/reapertura, siete campos, no mutación, actualizaciones normales. `go test .../sqlite -run 'TestSignedEconomic2584|TestReservationVersion258|TestPrepareSigned|TestAck' -count=2` PASS; `go test -race .../sqlite -run 'TestSignedEconomic2584|TestReservationVersion258'` PASS; `go vet .../sqlite` PASS; iter2585 y versiones 258x con tres repeticiones PASS. No se ejecutó la suite SQLite integral ni pruebas reales blockchain/Wallet/fondos. Falta decidir política segura de reservas históricas versión 0, cierre RPC→journal→ACK multiproceso, interrupciones internas de Commit, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1 y 46 E2E. Estado conservador 82%/18%; 0/46 certificados. NO aplicar todavía.

### Entorno Go 1.23.2 y dependencias offline del proyecto
Archivo compartido `scavium-go123-dependencies-impl26-v2.zip` (166 módulos). Usar Go 1.23.2, `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOSUMDB=off` y `GOMODCACHE` offline.

## Continuidad desde corte 2588

## Corte 2588 — barreras de identidad y retención del journal firmado
- Iter2586: migración 023 bloquea modificaciones SQL directas de claim_id, tx_hash, signed_tx, nonce, sender_address, chain_id y prepared_at de intentos de reservas versión 1. Permite updates idempotentes y resolved_at para ACK.
- Iter2587: migración 024 impide DELETE de signed_transaction_attempts de reservas versión 1, incluso después de ACK.
- Iter2588: migración 025 impide DELETE del claim versionado si tiene journal; evita el bypass del trigger de retención.
- Pruebas: `TestSignedJournal2586IdentityAnd2587DeleteFence` valida mutación de siete campos, idempotencia, ACK, rechazo de ambos DELETE, cierre/reapertura y persistencia.
- `go test .../sqlite -run 'TestSignedJournal2586|TestSignedEconomic258|TestReservationVersion258|TestPrepareSigned|TestAck|TestSignedAttempt' -count=2 -timeout 120s`: PASS.
- `go test -race .../sqlite -run 'TestSignedJournal2586|TestSignedEconomic258|TestReservationVersion258' -count=1`: PASS; `go vet .../sqlite`: PASS.
- Limitaciones: versión 0 histórica conserva contrato anterior; falta certificación integral RPC→journal→ACK multiproceso, interrupciones internas Commit, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1 y 46 E2E. No suite SQLite integral ni blockchain/Wallet/fondos reales.
- Estimación conservadora 82% implementado / 18% pendiente, 0/46 certificados; NO aplicar todavía.

### Próxima tarea
Cerrar recovery multiproceso RPC→journal→ACK, interrumpir y recuperar Commit en pruebas focalizadas, auditar versión 0 histórica sin reinterpretación, luego finality/reorg. Mantener ZIP acumulativo desde 2404, auditoría append-only, Go 1.23.2 offline y diferir suites integrales y pruebas reales hasta autorización.

## Continuidad desde corte 2590

## Corte 2590 — journal firmado: resolución irreversible y no vacía
- Iter2589: migración 026 impide borrar o cambiar `resolved_at` de un intento ya resuelto para reservas versión 1; permite repetir exactamente el valor previo y conserva versión 0.
- Iter2590: migración 027 impide resolver un intento versión 1 con cadena vacía, espacios o datos no TEXT. `NULL` sigue representando intento pendiente.
- Pruebas: `TestSignedResolution2589MonotonicAcrossRestart` y `TestSignedResolution2590RejectsEmptyMarker`.
- `go test .../sqlite -run 'TestSignedResolution2589|TestSignedResolution2590|TestSignedJournal2586|TestSignedEconomic258|TestReservationVersion258|TestPrepareSigned|TestAck' -count=2 -timeout 120s`: PASS.
- Una ejecución ampliada `-race` no produjo resultado final dentro del tiempo disponible: NO se declara PASS. `go vet` no fue certificado en esta entrega.
- Limitaciones: sin suite SQLite integral ni pruebas blockchain/Wallet/fondos; no certificado RPC→journal→ACK multiproceso ni puntos internos de Commit. Versión 0 histórica pendiente. Estimación 82%/18%, 0/46 E2E; no aplicar todavía.

### Próxima tarea
Priorizar pruebas multiproceso de RPC→journal→ACK y crash/restart de Commit; completar validación de reservas históricas versión 0. Mantener Go 1.23.2 y ZIP offline 166 módulos, incremental acumulativo desde 2404, auditoría append-only. No ejecutar suite integral ni blockchain/Wallet/fondos sin autorización.

## Continuidad desde corte 2593

## Corte 2593 — validaciones de inserción y resolución del journal versionado
- Iter2591: migración 028 impide INSERT directo de intento firmado versión 1 con `resolved_at` preestablecido. El journal debe nacer pendiente, visible para recuperación tras crash.
- Iter2592: migración 029 impide INSERT versión 1 con `prepared_at` no TEXT, vacío, con espacios laterales o no interpretable por SQLite. La validación RFC3339Nano canónica sigue en Go.
- Iter2593: migración 030 impide UPDATE de resolución versión 1 con fecha no interpretable o espacios laterales; preserva precedencia de barreras 2589–2590 para vacíos/no TEXT.
- Test nuevo: `signed_insert_fences_iter2591_test.go`, `TestSignedInsert2591And2592AcrossReopen` y `TestSignedResolution2593RejectsMalformedNonemptyTimestamp`.
- `go test .../sqlite -run 'TestSignedInsert2591|TestSignedResolution2593|TestSignedResolution2589|TestSignedResolution2590|TestSignedJournal2586|TestSignedEconomic258|TestReservationVersion258|TestPrepareSigned|TestAck' -count=2 -timeout 120s`: PASS.
- `go test -race .../sqlite -run 'TestSignedInsert2591|TestSignedResolution2593|TestSignedResolution2589|TestSignedResolution2590' -count=2 -timeout 90s`: PASS. `go vet .../sqlite`: PASS.
- Alcance: estas son barreras de integridad SQL para versión 1; no constituyen certificación RPC→journal→ACK multiproceso ni interrupción interna de SQLite Commit. Históricos versión 0 no se modifican. Sin suite SQLite integral ni blockchain/Wallet/fondos. 82%/18%, 0/46 E2E; NO aplicar todavía.

### Próxima tarea
Priorizar recuperación multiproceso RPC→journal→ACK, crash/restart de Commit, reconciliación y reservas históricas versión 0. Mantener Go 1.23.2 y ZIP offline 166 módulos, incremental acumulativo desde 2404, auditoría append-only. No ejecutar suite integral ni blockchain/Wallet/fondos sin autorización.

## Continuidad desde corte 2595

## Corte 2595 — cronologia de resolucion e identidad durable
- Iter2594: migracion 031 rechaza resoluciones de journal versionado con fecha anterior a prepared_at; usa julianday como barrera SQL de precision limitada. Validacion exacta de nanosegundos sigue en Go. La primera prueba fallo por el indice de un unico journal pendiente; se corrigio la preparacion del fixture y se reejecuto.
- Iter2595: migracion 032 rechaza INSERT versionado con signed_tx no BLOB o vacio, nonce negativo/no entero, chain_id no positivo/no entero, tx_hash o sender_address vacios/no texto. No sustituye la validacion criptografica de Go.
- Pruebas TestSignedResolution2594ChronologyAcrossReopen y TestSignedInsert2595IdentityShape, mas regresiones PrepareSigned, Ack, 2591 y 2593: PASS dos repeticiones. Race focalizado dos repeticiones: PASS. go vet SQLite: PASS.
- Se preserva compatibilidad de reservas historicas version 0. No se corrio suite SQLite integral ni blockchain/Wallet/fondos reales. Pendientes: RPC->journal->ACK multiproceso, crash dentro de SQLite Commit, legado 0, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1, 46 E2E. Estimacion conservadora 82% implementado, 18% pendiente, 0/46 certificados. NO aplicar todavia.
- Entorno Go 1.23.2 y dependencias offline del proyecto: scavium-go123-dependencies-impl26-v2.zip (166 modulos); GOTOOLCHAIN=local, GOPROXY=off, GOSUMDB=off, GOMODCACHE offline.

### Proxima tarea
Cerrar recuperacion multiproceso RPC->journal->ACK y checkpoints de Commit, con pruebas de crash/restart y consistencia. Mantener acumulativo desde 2404 y auditoria append-only.


## Corte 2598 — crash boundaries versionados y recuperación concurrente
Base de trabajo: acumulativo 2595 desde 2404. Iteraciones 2596 y 2597: nueva prueba multiproceso Linux `signed_versioned_commit_crash_iter2596_test.go` que usa SIGKILL real en checkpoints precommit y postcommit de `PrepareSignedTransaction` sobre reserva versión 1; verifica rollback íntegro antes de commit, journal persistente después de commit, identidad exacta del payload y rechazo de preparación duplicada. Iteración 2598: seis conexiones sucesoras independientes compiten tras precommit; exactamente una debe confirmar. Pruebas focalizadas de crash: 10 repeticiones PASS. Regresiones focalizadas de Prepare, ACK, versionado y crash histórico: 2 repeticiones PASS. Race focalizado: 2 repeticiones PASS. `go vet` SQLite: PASS. No se modifica producción en este corte: se certifica parcialmente un escenario real ya implementado, NO todo el circuito. Suite SQLite integral y blockchain/Wallet/fondos reales diferidos. Estado conservador 82% implementado/18% pendiente; 0/46 contratos E2E certificados. No aplicar aún. Próximo: ampliar escenarios de interrupción y multiproceso en ACK/reconciliación, verificar idempotencia tras recuperación, evaluar reservas versión 0, finality/reorg y PX1.1/PX1.2/PX1.3/PX6.1.

### Entorno Go 1.23.2 y dependencias offline del proyecto
Archivo compartido `scavium-go123-dependencies-impl26-v2.zip`, 166 módulos; Go 1.23.2; `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOSUMDB=off`, `GOMODCACHE` offline. Mantener el contrato de ZIP acumulativo desde 2404, pruebas parciales antes de entrega, no suite SQLite integral ni pruebas reales blockchain hasta autorización.


## Corte 2601 — ACK versionado, reinicio y concurrencia entre conexiones
Base: incremental acumulativo 2598 desde 2404. Iteracion 2599: nuevo test de ACK sobre reserva versionada nativa con transaccion firmada valida, reapertura SQLite y replay; verifica exactamente una transaccion persistida, journal resuelto y version 1 conservada. Iteracion 2600: cuatro conexiones independientes compiten por confirmar el mismo journal versionado; exactamente un ACK puede confirmar, y el reinicio conserva un solo pago. Iteracion 2601: un sucesor no puede reatribuir el pago confirmado a otro hash. Diez repeticiones de pruebas nuevas PASS; regresiones seleccionadas de ACK, SIGKILL y prepare versionado, dos repeticiones PASS; race de nuevas pruebas dos repeticiones PASS; go vet SQLite PASS. Solo pruebas, sin modificaciones de produccion; cobertura parcial de ACK, no cierre E2E. Suite SQLite integral y pruebas reales blockchain/Wallet/fondos diferidas. Estimacion historica 82% implementado, 18% pendiente, 0/46 contratos formalmente certificados. No aplicar aun. Proxima prioridad: crash ACK antes y despues de Commit sobre reservas versionadas, reconciliacion RPC y unicidad multiproceso end-to-end, politica version 0, finality/reorg y PX1.1/PX1.2/PX1.3/PX6.1.

### Entorno Go 1.23.2 y dependencias offline del proyecto
ZIP compartido `scavium-go123-dependencies-impl26-v2.zip`, 166 modulos; Go 1.23.2, `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOSUMDB=off`, cache Go offline. ZIP de codigo acumulativo desde 2404. No solicitar pruebas integrales ni blockchain real antes de cierre y autorizacion.


## Corte 2603 — SIGKILL dentro de ACK versionado y rechazo de replay
Base: acumulativo 2601 desde 2404. Iteracion 2602: prueba Linux multiproceso `ack_versioned_sigkill_iter2602_test.go` detiene realmente un proceso dentro de ACK en cinco checkpoints (`request`, `transaction`, `journal`, `precommit`, `postcommit`), lo mata con SIGKILL y abre otro handle SQLite. Para los cuatro checkpoints anteriores a commit, exige rollback atomico, un journal pendiente y estado sending; el sucesor confirma exactamente un ACK. Para postcommit exige pago ya persistido, journal resuelto y estado sent. En todos conserva version de reserva 1. Iteracion 2603: el sucesor rechaza reatribuir el pago a otro hash, y conserva un unico pago. Se corrigio el fixture inicial (destinatario nulo) sin cambiar reglas de produccion. Pruebas de crash + concurrencia/versionado seleccionadas tres repeticiones PASS; race focalizado PASS; go vet SQLite PASS. Solo pruebas, no cambios de produccion ni certificacion E2E. No se corrio suite SQLite integral ni blockchain/Wallet/fondos reales. Pendientes: reconciliacion RPC-journal-ACK completa, carreras entre procesos y checkpoints restantes, politica historica version 0, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1, 46 E2E. Estado conservador 82% implementado, 18% pendiente, 0/46 certificados. No aplicar aun.

### Entorno Go 1.23.2 y dependencias offline del proyecto
Archivo compartido `scavium-go123-dependencies-impl26-v2.zip`, 166 modulos. `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOSUMDB=off`, `GOMODCACHE` offline. ZIP acumulativo desde 2404. Mantener iteraciones internas, audit append-only y no solicitar suites integrales ni pruebas reales hasta cierre/autorizacion.


## Corte 2605 — Reconciliacion canonica versionada y perdida de ACK del operador
Base: incremental acumulativo 2603 desde 2404. Iteracion 2604: nueva prueba de reconciliacion RPC canonica para reserva version 1 con payload nativo firmado validamente; se cierra y reabre SQLite, se adquiere fence, se ejecutan dos inspecciones canonicas y se verifica exactamente una confirmacion, ningun journal pendiente, version 1 conservada, ninguna retransmision y rechazo de replay. Iteracion 2605: nueva prueba con proceso independiente que confirma por RPC, hace Commit y termina deliberadamente sin entregar ACK exitoso al operador; otro proceso reabre SQLite, comprueba la evidencia durable y rechaza segunda confirmacion. Ambas pruebas pasaron tres repeticiones; regresiones combinadas seleccionadas (Recovery815, Recovery913, Ack2602, Ack2599, Recovery2604-2605) pasaron dos repeticiones. La ejecucion ampliada con -race y go vet no produjo resultado final verificable porque el comando conjunto excedio el tiempo disponible; NO contarlas como PASS. Solo nuevas pruebas, sin modificaciones de produccion. No suite SQLite integral ni blockchain/Wallet/fondos reales. Mantener 82% implementado, 18% pendiente y 0/46 E2E certificados. No aplicar todavia. Pendientes: crash antes de Commit durante reconciliacion canonica versionada, carreras entre propietarios/renovaciones, RPC-journal-ACK integral, politica segura de version 0, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1.

### Entorno Go 1.23.2 y dependencias offline del proyecto
ZIP compartido `scavium-go123-dependencies-impl26-v2.zip` con 166 modulos; Go 1.23.2; `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOSUMDB=off`, `GOMODCACHE` offline. ZIP acumulativo desde 2404, auditoria append-only.


## Corte 2607 — Fence handover y segunda lectura RPC incierta en reservas versionadas
Base: incremental 2605 acumulativo desde 2404. Iteracion 2606: prueba de reserva version 1 con transaccion nativa firmada valida; otro handle SQLite releva al propietario del fence durante la segunda lectura canonica RPC. El propietario anterior no confirma; journal pendiente y ninguna retransmision. Tras reapertura, el sucesor confirma una sola vez y rechaza replay con token obsoleto. Iteracion 2607: fallo de la segunda lectura RPC deja el journal pendiente, y una nueva lectura canonica sana permite recuperar una unica confirmacion. Nuevo archivo `cmd/scavium-faucet/internal/store/sqlite/reconciliation_versioned_handover_iter2606_test.go`. Nuevas pruebas 5 repeticiones PASS; regresiones focalizadas 3 repeticiones PASS; race focalizado 2 repeticiones PASS; go vet SQLite PASS. Solo pruebas, sin cambios de produccion. No se ejecuto suite SQLite integral ni blockchain/Wallet/fondos reales. Estimacion conservadora 82% implementado, 18% pendiente; 0/46 E2E formalmente certificados. No aplicar todavia. Pendientes: interrupcion precommit dentro de reconciliacion canonica versionada, renovacion concurrente de leases, cierre completo RPC-journal-ACK, politica version 0, finality/reorg y PX1.1/PX1.2/PX1.3/PX6.1.

### Entorno Go 1.23.2 y dependencias offline del proyecto
Archivo compartido `scavium-go123-dependencies-impl26-v2.zip` con 166 modulos. Go 1.23.2, `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOSUMDB=off`, `GOMODCACHE` offline. ZIP acumulativo desde 2404 y auditoria append-only.


## Corte 2608 — Renovacion de lease durante segunda lectura RPC
Base: acumulativo 2607 desde 2404. Se agrego TestRecovery2608VersionedRenewalDuringRPC en cmd/scavium-faucet/internal/store/sqlite/reconciliation_versioned_renewal_iter2608_test.go. Una renovacion del mismo propietario y generacion entre las dos lecturas RPC conserva la autoridad del fence; la primera expectativa experimental de rechazo fue incorrecta y se corrigio sin tocar produccion. La reconciliacion confirma exactamente una vez, sin broadcast; luego de reiniciar SQLite un replay con el token renovado se rechaza. Regresiones Recovery2604-2608: 3 repeticiones PASS. Race focalizado PASS. go vet SQLite PASS. Solo pruebas, sin cambios de produccion. Suite SQLite integral y blockchain/Wallet/fondos reales no ejecutados. Estado conservador 82% implementado, 18% pendiente, 0/46 E2E certificados. No aplicar aun. Pendientes: interrupcion precommit de reconciliacion, pruebas multiproceso adicionales, RPC-journal-ACK integral, reservas historicas version 0, finality/reorg y PX1.1/PX1.2/PX1.3/PX6.1.

### Entorno Go 1.23.2 y dependencias offline del proyecto
Archivo compartido scavium-go123-dependencies-impl26-v2.zip con 166 modulos. Go 1.23.2, GOTOOLCHAIN=local, GOPROXY=off, GOSUMDB=off y GOMODCACHE offline. ZIP acumulativo desde 2404 y auditoria append-only.


## Actualización verificable al corte 2611
# SCAVIUM Faucet PhaseX impl26 — iteraciones 2609–2611

Base: incremental acumulativo 2608 (overlay desde 2404). No aplicar hasta cierre funcional.

## Hitos verificados
- 2609: checkpoint contextual inerte por defecto, antes y después del commit en ResolveConfirmedSignedAttemptFenced. Sin modificación de autorización ni transiciones de negocio.
- 2610: SIGKILL real de proceso hijo en precommit y postcommit sobre reserva versionada. Precommit no deja prueba ni resolución parcial y el sucesor recupera sin broadcast; postcommit conserva exactamente una prueba.
- 2611: cancelación contextual en precommit revierte toda la transacción; posterior reconciliación confirma una sola vez sin broadcast.

## Ejecuciones locales
- Go 1.23.2, GOMODCACHE offline, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local.
- Pruebas 2610: count=2 PASS.
- Regresiones 2604–2608, 1085–1086, 2610: count=3 PASS.
- -race focalizado 2608 y 2610: PASS.
- Pruebas 2610–2611: count=5 PASS.
- go vet paquete SQLite: PASS.
- No se ejecutó suite SQLite integral ni blockchain/wallet/fondos reales.

## Pendientes
Circuito RPC-journal-ACK integral, carreras adicionales de fence y renovación, versión histórica 0, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1, 46 contratos E2E. Estimación conservadora 82% implementado / 18% pendiente; 0/46 certificados.

## Entorno Go 1.23.2 y dependencias offline del proyecto
Archivo compartido: `scavium-go123-dependencies-impl26-v2.zip` (166 módulos). Ejecutar con Go 1.23.2, `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOSUMDB=off`, cache offline disponible.

## Corte 2612
Se agregó prueba de cancelación postcommit de reconciliación (sin cambio de producción). Prueba nueva y regresiones 2610-2612 x3 PASS; race/vet sin resultado final por timeout. Base aplicada 2404, acumulativo 2612 aún NO aplicar. Próximo: defectos reales RPC-journal-ACK multiproceso, versión 0, finality/reorg, PX y contratos. 82%/18% histórico; 0/46 E2E.

## Corte 2615 — continuidad
Base aplicada 2404; acumulativo 2405–2615 NO aplicar aún. Iter2613–2614: cancelación pre/post Commit, reapertura SQLite, sucesión de fence y rechazo de replay sin broadcast, dos nuevos tests PASS. Iter2615: 2610–2614 count=5 PASS, race 2612–2614 count=2 PASS, go vet SQLite PASS. Sin cambios de producción. Estimación histórica 82%/18%, 0/46 E2E certificados. Pendientes RPC→journal→ACK multiproceso completo, versión 0, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1 y suites integrales autorizadas. Entorno Go 1.23.2 y dependencias offline del proyecto: `scavium-go123-dependencies-impl26-v2.zip`, 166 módulos, `GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off` con GOMODCACHE extraído. No pruebas reales de blockchain/Wallet/fondos hasta autorización.
