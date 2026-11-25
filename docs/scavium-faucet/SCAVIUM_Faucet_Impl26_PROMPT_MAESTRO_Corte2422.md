# SCAVIUM Faucet — Prompt maestro autocontenido — corte 2405

Continuar SCAVIUM Faucet PhaseX, repositorio `scavium-netgen`, implementación **26 inmutable**. La base completa 2404 fue aplicada y validada por el usuario; el diferencial 2405 corrige cancelación tardía en selección RPC, agrega regresión determinista y auditoría. La siguiente iteración es **2406** una vez aplicado 2405.

## Contrato operativo

- Implementar realmente, con varias iteraciones internas acumulativas y pruebas; no responder solo con planes o diagnósticos.
- Usar ZIP completo 2404 más diferencial 2405 como base. Futuras entregas: **un ZIP diferencial único** contra última base aplicada, solo archivos intervenidos, rutas relativas al repositorio, sin carpeta extra ni dependencias. CRC/SHA256 y decisión APLICAR/NO APLICAR.
- Leer auditoría `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md` y **solo agregar** información: nunca truncar historia. Consultar roadmap, matriz de aceptación y handoffs históricos del repositorio.
- Preservar fail-closed, no doble payout, idempotencia, signed journal, atomicidad, lease/fencing, owner/generation monotónicos, nonce, hash, chain ID, sender/recipient/amount, UTC nanosegundos; no usar SQL `julianday('now')` para autorización temporal crítica.
- Prioridad: X.7 recuperación multiproceso y pérdida de autoridad durante RPC/commit, SIGKILL/restart, journal/Ack, reorg/finality, canonicalidad, SQLite. Después X.1–X.6, API/config/OpenAPI/frontend y testigos PX1.1/PX1.2/PX1.3/PX6.1.
- Inventario histórico: 46 contratos, 42 testigos offline, 0/46 formalmente E2E certificados; estimación 82%/18%. No confundir suite PASS con certificación productiva.
- No realizar pruebas reales blockchain, Wallet, fondos o despliegue hasta culminar implementaciones y contar con autorización expresa.

## Entorno Go 1.23.2 y dependencias offline del proyecto

Archivo compartido `scavium-go123-dependencies-impl26-v2.zip`, 166 módulos Go; SHA-256 `2925384283ad823285e852fc77208f7d8fd38e3274f04cce38700b7cf0d4d4c7`. Restaurar caché desde `cache/download` usando `GOPROXY=file:///ruta/cache/download GOSUMDB=off GOTOOLCHAIN=local go mod download`; luego `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local` con `GOMODCACHE` restaurado. No regenerar módulos ni incluir ZIP de dependencias en incrementales. No cambiar go.mod/go.sum/toolchain.

## Estado de evidencia y continuidad

2404: usuario reportó suite global race PASS. En entorno asistente, base 2404 `go vet ./...` PASS. 2405: test focalizado normal PASS, focalizado race PASS, paquete chain normal PASS. Suites globales 2405 NO EJECUTADAS; pruebas E2E reales NO EJECUTADAS. Ver handoff y próxima tarea 2405 para continuar desde 2406.


## Continuidad del corte 2406 (25/11/2026)

- Base acumulada: 2404 + diferencial 2405 + hardening 2406. Entregar y aplicar solo ZIP diferencial acumulativo contra 2404; no reaplicar incrementales previos.
- 2405: cierre del cliente RPC ante cancelación posterior a la validación de chain ID.
- 2406: lectura `ERC20BalanceOf` fail-closed para contexto nulo/cancelado, caller typed-nil y ABI estricta de 32 bytes. Regresión normal/race PASS y vet focalizado PASS.
- Estimación histórica 82 % implementado / 18 % pendiente: no recalculada por estos cambios puntuales.
- Pendiente principal: recovery multiproceso, journal firmado/Ack, lease/fencing RPC/commit, SIGKILL/restart, idempotencia, finality/reorg, paridad y matriz 46 contratos/42 testigos/0 E2E certificados. PX1.1 PX1.2 PX1.3 PX6.1 pendientes.
- Próximo bloque 2407+: priorizar una brecha real en recovery/journal con regresión y tests focalizados. No ejecutar blockchain real ni fondos hasta culminar implementaciones y obtener autorización.
- Auditoría `phasex-impl26-static-implementation-audit.md` preservada append-only. Suites globales posteriores al 2406 NO EJECUTADAS.

## Continuidad acumulativa 2407–2408 (25/11/2026)

## Iteraciones 2407–2408 — endurecimiento de dial RPC y reserva de nonce (25/11/2026)

- **2407, producción:** `NewClient` delega a `dialClient2407`, que valida contexto y dialer antes de conectar, cierra conexiones recibidas junto con error o tras cancelación tardía, y rechaza resultado `(nil, nil)`. Conserva la propiedad de no entregar un handle RPC activo al arranque cancelado.
- **2407, regresión:** `rpc_dial_iter2407_test.go` cubre contexto nil/cancelado, dialer nil, cancelación dentro del dial, retorno `(cliente,error)` y `(nil,nil)`, con RPC in-process sin red ni blockchain real.
- **2408, producción:** `NonceManager.Next` rechaza un `PendingNonceClient` tipado-nulo sin recurrir al nonce confirmado; se preserva la política fail-closed para reservas live. La cancelación de RPC sigue prevaleciendo antes de mutar el contador.
- **2408, regresión:** `nonce_cancel_iter2408_test.go` prueba cancelación durante `PendingNonceAt`, sin mutación de high-water, semilla ni contador; sin fallback al nonce confirmado.
- **Pruebas ejecutadas:** `go test -count=1 ./cmd/scavium-faucet/internal/chain` **PASS**; `go test -race -count=1 ./cmd/scavium-faucet/internal/chain` **PASS**; `go vet ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/app` **PASS**. Go 1.23.2 con dependencias offline. Suite global **NO EJECUTADA**. Blockchain/Wallet/fondos reales **NO EJECUTADOS**.
- **Alcance y pendientes:** 2407–2408 corrigen fronteras RPC/nonce, pero NO cierran recuperación multiproceso, journal firmado/Ack, lease/fencing durante RPC y commit, SIGKILL/restart, idempotencia/no doble pago, reorg/finality, paridad SQLite ni aceptación formal E2E. Estimación histórica **82 % / 18 %**, sin incremento por cambios parciales.

**Base de aplicación:** ZIP acumulativo 2408 diferencial contra 2404; contiene también 2405–2406, no aplicar 2405/2406 por separado. **Próxima iteración:** 2409, priorizar defecto verificable en recuperación multiproceso/journal y completar matriz de aceptación. No ejecutar pruebas reales hasta cierre y autorización.


## Actualización acumulativa corte 2410 (2026-11-25)

Base: 2404, incluye 2405-2408 y 2409-2410. En 2409 se enclava la pérdida de autoridad cuando el proveedor publica un lease expirado; en 2410 se revalida cancelación al terminar lectura de fence SQLite. Regresión focalizada y `-race` PASS, `go vet` SQLite PASS. Suite global y suite completa SQLite posteriores a 2410 **pendientes** (esta última superó timeout). Sin E2E ni pruebas reales de blockchain/wallet/fondos. Mantener 82% completado/18% pendiente como estimación histórica. Próxima tarea: profundizar recuperación multiproceso SIGKILL, journal firmado, ACK y fencing transaccional, con pruebas focalizadas y sin adelantar certificación. ZIP acumulativo desde 2404, no requiere aplicar 2405-2408 aparte.


## Corte acumulativo 2411 (2026-11-25)

- Base aplicada por usuario: 2404; ZIP diferencial acumulativo 2411 contiene 2405–2411. No aplicar incrementales intermedios aparte.
- Iteración 2411: cierre fail-closed de certificación de pruebas tras commit de transacción SQLite de lectura: rechaza cancelación o expiración entre preflight y retorno. Test focalizado normal/race PASS; vet SQLite PASS.
- Suite global y SQLite completa no ejecutadas en 2411. No hay certificación E2E ni pruebas reales blockchain/Wallet/fondos.
- Pendientes principales: recuperación multiproceso integrada, journal firmado/ACK, SIGKILL, no doble pago, finality/reorg, contratos PX1.1 PX1.2 PX1.3 PX6.1 y aceptación E2E. Estado estimado histórico 82% implementado, 18% pendiente, sin incremento.
- Próxima tarea 2412: auditar cierre transaccional multiproceso de ACK/journal con regresión reproducible, ampliar cobertura de fallos y ejecutar suites focalizadas.


## Corte 2413 - continuacion acumulativa
Base aplicada 2404. Incremental acumulativo 2405-2413. Iteraciones 2412 y 2413: cancelacion post-commit de lector historico y cancelacion post-fence final en batch. TestProof2411/TestRecovery911 PASS normal/race; go vet sqlite PASS. TestFencedBatch365 fallo en esta corrida al perder fence durante inspeccion previa; diagnosticar, no declarar suite integral aprobada. No realizar pruebas reales blockchain/wallet hasta finalizar implementaciones. Pendientes: multiproceso, ACK/journal, SIGKILL, idempotencia, reorg/finality, certificacion de 46 contratos. Estimacion historica 82% / 18%, sin incremento acreditado. Auditoria append-only obligatoria.


## Continuidad del corte 2415 (2026-11-25)

Base del usuario: 2404. ZIP diferencial acumulativo incluye 2405–2415; NO aplicar 2413 por separado.
2414: regresión TestFencedBatch365 corregida para aceptar pérdida de lease detectada durante reserva SQLite anterior a completion; PASS normal/race.
2415: validación posterior a lectura SQLite de expiración y cancelación del fence, con regresión determinista TestFence2415; PASS normal/race. Vet SQLite PASS. Suite SQLite completa y global NO EJECUTADAS. Pruebas reales blockchain/Wallet/fondos NO EJECUTADAS.
Siguiente tarea: recuperación multiproceso integral, ACK/journal, SIGKILL, no doble payout, finality/reorg y certificación PX1.1/PX1.2/PX1.3/PX6.1 y matriz de 46 contratos. No presentar testigos offline como E2E.
Estimación histórica 82%/18%, sin aumento acreditado. Auditoría append-only obligatoria.


## Continuidad acumulativa 2416–2417 (2026-11-25)

Base de aplicación 2404; acumulativo 2405–2417, incluye correcciones 2416 y 2417 en `pinnedRecoveryToken2228`: rechazo irreversible de renovaciones del mismo owner/generation cuando el lease previamente observado venció antes o durante la consulta del proveedor. Regresiones `reconciliation_lease_gap_iter2416_test.go` (3 casos) PASS normal/race, suite focalizada de recuperación/ACK/journal PASS normal/race y vet SQLite/chain PASS. Suite SQLite completa y global NO ejecutadas. Sin pruebas blockchain/Wallet/fondos reales.

Próxima prioridad: pruebas integradas multiproceso y persistencia de journal/ACK/SIGKILL; no duplicación de pagos; reorg/finality; completar testigos PX1.1, PX1.2, PX1.3 y PX6.1; matriz 46 contratos y certificación E2E. 82 % implementado / 18 % pendiente son estimaciones históricas, no una certificación. Preservar auditoría append-only y entregar únicamente ZIP acumulativo diferencial contra 2404.


## Continuidad 2418–2419 (2026-11-25)

Base de aplicación: 2404. El ZIP 2419 es diferencial acumulativo de 2405–2419.
2418: revalidación de expiración/cancelación en el retorno exitoso del batch de recuperación, tras el último fence SQLite.
2419: barrera de completion rechaza tokens malformados (owner/generation), incluso con expiry futuro.
Regresiones focalizadas PASS normal; pendientes suite SQLite/global y certificación E2E.
Próximo trabajo prioritario: recuperación multiproceso, journal/ACK y SIGKILL integrados, no doble payout, reorg/finality, testigos PX1.1 PX1.2 PX1.3 PX6.1 y 46 contratos.
No realizar pruebas blockchain/Wallet/fondos reales antes de cerrar implementaciones. Estado histórico 82%/18%.


## Iteraciones 2420–2422 — cierre focalizado de ACK concurrente y reinicio (2026-11-25)

- 2420: prueba de dos handles SQLite independientes que compiten por ACK del mismo intento firmado tras SIGKILL; se exige exactamente un pago persistido y journal resuelto.
- 2421: prueba de bloqueo concurrente de ACK mientras el sucesor mantiene el lease; tras release legítimo se permite exactamente una confirmación.
- 2422: prueba de reapertura de la base tras ACK y replay sin duplicar pagos ni reabrir el intento firmado.
- Pruebas: `go test -race -count=10 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestAck242[012]'` PASS. No se ejecutaron blockchain/wallet/fondos reales ni suite global.
- Alcance: subhito de testigos de integración SQLite cerrado, NO certificación de multiproceso integral ni E2E formal. Porcentaje histórico 82 % / 18 % sin recalcular.
- Próxima tarea: pruebas integradas de dos procesos OS distintos, recuperación ante SIGKILL en distintas ventanas de journal/ACK, finality/reorg y cierre de matriz contractual.
