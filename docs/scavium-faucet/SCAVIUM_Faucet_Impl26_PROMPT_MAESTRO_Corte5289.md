# SCAVIUM Faucet — Implementación 26 — Corte 5289

**Última base aplicada por el usuario:** iteración 5225.
**Paquete acumulativo no aplicado:** `scavium-netgen-phaseX.impl26.iter5226-5284.zip`.
**Próxima iteración:** 5285; no reiniciar numeración.

## Cambios comprobados 5268–5273

- 5268: comando separado `cmd/scavium-faucet/recover/main.go` de recuperación optativa con `--execute`, usa `sqlite.ReconcileConfirmedSignedTransactionsRenewing348` y validación RPC.
- 5269: rechazo de recuperación sin autorización o con base SQLite ausente.
- 5270: prueba HTTP JSON-RPC local + SQLite existente, journal vacío, cambio de chainID y cancelación.
- 5271: límites y parámetros inválidos rechazados.
- 5272: hash génesis obligatorio y comprobado antes de abrir/migrar SQLite; detección de bifurcación de red con igual chainID.
- 5273: pruebas nuevas tres pasadas PASS; selección focal SQLite PASS; `go vet` PASS; actualización histórica y empaquetado.
- Corrección intermedia: comando movido dentro de `cmd/scavium-faucet/` para respetar la visibilidad de `internal` en Go.

## Limitaciones importantes

- Comando separado sin conexión al worker; **no** emite transacciones, firma, reencola ni libera nonces.
- `sqlite.Open` puede aplicar migraciones: antes de ejecutar en una base real exigir respaldo, ventana autorizada y ensayo.
- Prueba del nuevo comando con journal vacío únicamente; recuperación con transacciones reales y nodo EVM externo pendientes.
- **PX5.4 y PX6.1 no se declaran cerrados**. PX5.3 revocación extraordinaria, PX5.1 permisos/proxies, PX5.2 Wallet Flutter, PX1 aceptación/snapshots, PX5.5 SQLite integral/race local, E2E externo siguen pendientes.
- Pruebas integrales SQLite/race general diferidas por acuerdo: el usuario las corre localmente.
- Auditoría `phasex-impl26-static-implementation-audit.md` preserva prefacio original y añade cortes al final.
- Global histórico estimado 82% realizado / 18% pendiente, sin ponderación nueva acreditada. X.5 no recalculable.
- **Decisión: NO APLICAR; seguir acumulando contra la base 5225.**

## Avances efectivos de las iteraciones 5274–5278

- **5274:** comando operatorio `runRecovery5268` probado con journal **poblado** con transacción EIP-155 firmada. Inmadurez de confirmación preserva `sending`; madurez confirma una sola vez. Reejecución idempotente.
- **5275:** escenarios HTTP con reorg de cabecera, recibo ausente, RPC interrumpido, cambio de `chainID` y génesis diferente sobre journal poblado. Todos preservan seguridad y admiten recuperación posterior.
- **5276:** cambio productivo en CLI: `--db` no acepta symlink final y `--owner` no admite whitespace ni más de 128 bytes; prueba de rechazo sin modificación del destino. No se afirma protección absoluta frente a TOCTOU ni aliases de directorios padre.
- **5277:** `go test ./cmd/scavium-faucet/recover -count=3` PASS; selección focal SQLite `TestRecovery526[2-6]`, `TestFencedRecoveryHandoff5229`, `TestFinalRecoveryJournalNonceCollision5253` dos pasadas PASS; `go vet` `recover`+SQLite PASS. Suites integrales y race general diferidas.
- **5278:** documentación, auditoría y manifiesto acumulativo revisados.
- Última base aplicada **5225**; el incremental es **5226–5278**, **no aplicado**. No declarar PX5.4 completo hasta RPC EVM externo, despliegue y escenarios operacionales. PX6.1 E2E de reorg/finality externa; PX5.3 revocación extraordinaria autorizada/paridad; PX5.1 permisos/proxies; PX5.2 Flutter; PX1 aceptación/snapshots; PX5.5 local SQLite integral/race, 46 E2E históricos.
- Global histórico estimado **82%** realizado, **18%** pendiente, sin ponderación nueva; X.5 no recalculable. **NO APLICAR todavía.** Próxima iteración **5279**.


## Actualización verificada — corte 5284 (5279–5284)

- Base aplicada por el usuario: **5225**. Incremental acumulativo **5226–5284**, todavía sin aplicar. Próxima iteración **5285**.
- 5279: nuevo preflight read-only de SQLite y tablas de recuperación antes de migrar.
- 5280: rechazo de enlaces simbólicos en directorios padre del archivo SQLite.
- 5281: validación de columnas del journal y requests; bases ajenas/homónimas no se migran.
- 5282: rechazo de sustitución del archivo durante validación RPC (identidad de archivo y segundo preflight).
- 5283: pruebas focales recover tres pasadas PASS; pruebas focales SQLite dos pasadas PASS; go vet recover/sqlite PASS. Suites integrales/race diferidas.
- 5284: auditoría y manifiesto acumulativo. Ninguna prueba contra nodo EVM externo; sin garantía absoluta TOCTOU.
- Cierre parcial de seguridad operacional PX5.4, no cierre general. PX5.4/PX6.1: nodo EVM externo, recuperación desplegada, finality/reorg E2E y fallos concurrentes. PX5.3: revocación extraordinaria autorizada y paridad; PX5.1: permisos/proxies; PX5.2: Flutter Wallet; PX1: aceptación; PX5.5: SQLite integral/race local diferidos; 46 E2E externos pendientes.
- Global histórico **82%/18%** sin recálculo demostrable; X.5 sin ponderación verificable. **NO APLICAR** hasta mayor cierre funcional.


## Corte 5289 — continuación verificada

- Base aplicada por usuario **5225**. Incremental **5226–5289**, sin aplicar. Próxima iteración **5290**.
- Iter5285: `NewHandler` acepta rol admin aislado configurado en `AdminRoleTokens`, aun si no existe `AdminToken` legacy y no hay operator/viewer; nueva regresión HTTP de autenticar/rechazar. Cambio productivo PX5.1.
- Iter5286: regresión del override legacy y denegación de mutación de catálogo al operador.
- Iter5287: validador de clave de idempotencia SQLite delegado a `domain.ValidTokenDisableReplayKey5086` (idéntico contrato existente); regresión de paridad exhaustiva de bytes. Cambio productivo PX5.3.
- Iter5288: pruebas focales HTTP y SQLite 3 pasadas PASS y `go vet` HTTP/SQLite PASS. Suites SQLite integral y race general diferidas por acuerdo.
- Iter5289: auditoría y continuidad ampliadas cronológicamente; manifiesto/ZIP acumulativos verificados.
- Sin cambios en revocación extraordinaria (NO habilitar bypass por token administrativo), fallback en memoria ni arranque principal. PX5.1 permisos/proxies completo abierto; PX5.3 revocación extraordinaria con autorización independiente/paridad completa abierto; PX5.4 recuperación contra EVM externo y despliegue; PX6.1 finality/reorg E2E; PX5.2 Flutter Wallet; PX1 aceptación/snapshots; PX5.5 SQLite integral/race locales y 46 E2E históricos pendientes.
- Global histórico 82% realizado / 18% pendiente, sin una nueva ponderación sustentable. X.5 sin porcentaje verificable. **NO APLICAR**; seguir acumulando hasta cierre general.
