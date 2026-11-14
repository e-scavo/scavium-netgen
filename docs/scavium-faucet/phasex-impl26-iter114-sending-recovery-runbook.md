# PhaseX / impl26 / iter114 — Sending reservation triage (read-only)

## Scope

`Store.InspectSendingRecoveryEvidence(ctx)` inventories every `requests.status='sending'` record using a single SQLite read transaction. It returns the claim ID, update timestamp, count of signed journal entries, unresolved count, and a conservative classification. No signed transaction bytes, private keys or authorization tokens are returned. It performs no state transitions, network calls, requeues or broadcasts.

## Classifications (all require operator review)

| Classification | Local evidence | Permitted action |
| --- | --- | --- |
| `unknown_broadcast_no_journal` | No signed journal entry | Investigate historical senders, RPC, external processes and logs; **never** infer no broadcast |
| `signed_attempt_unresolved` | At least one journal entry with `resolved_at IS NULL` | Read-only RPC reconciliation of transaction hash, canonical receipt and confirmation policy; no retry |
| `signed_history_resolved_but_sending` | Journal history exists, but all entries marked resolved while request remains sending | Investigate inconsistent state, transaction outcome and reconciliation provenance; no retry |

Malformed timestamps, absent journal schema and SQL failures abort inspection. A successful inspection does not establish chain finality, prove that no transaction was broadcast, or authorize changing request state.

## Operator procedure

1. Take a protected backup of the SQLite database and identify the exact network/chain ID, RPC endpoint, worker configuration and deployment instance. Do not copy signed payloads into tickets or logs.
2. Stop payout execution through the approved operational procedure before investigating. Do not disable safety gates or edit database rows manually.
3. Obtain the read-only inventory through an approved internal diagnostic caller; this iteration adds a Store API, **not** a public HTTP endpoint or CLI. Correlate IDs and timestamps with signed journal metadata and independent transaction/RPC evidence.
4. For any signed attempt, verify hash, sender, nonce, destination, amount, chain, canonical block and confirmation depth against the intended claim. For no-journal cases, inspect legacy send paths and external processes: absence of local records is not absence of a transfer.
5. Record evidence and require explicit security/operations review before any future recovery transition. This iteration does not implement such a transition.
6. Keep startup and dequeue fail-closed while any sending reservation or unresolved signed attempt remains. Never retry automatically on timeout, missing receipt or missing journal.

## Remaining blockers

Cross-process fencing and nonce ownership, post-confirmation reorg policy, testchain/RPC acceptance, proof of non-broadcast, and safe manual recovery transitions remain open. Existing startup checks and dequeue barriers are not replaced by this diagnostic. Integration and build validation require Go >= 1.24; this delivery environment has Go 1.23.2 and cannot download the required toolchain.

## Regression tests

`TestSendingRecoveryEvidenceReadOnly114` covers all three categories and verifies that inspection does not change claim status. `TestSendingRecoveryEvidenceMissingJournalFailsClosed114` ensures an inaccessible journal fails inspection. Run from repository root:

```sh
go test -count=1 ./... -timeout 300s
go test -race -count=1 ./... -timeout 300s
go build ./cmd/scavium-faucet
```

No test PASS is asserted by this document; these commands must be executed in an environment with the required Go toolchain.

## Iter115 cumulative hardening — detached unresolved journal

The read-only inspection now refuses to return a seemingly clean sending inventory if any unresolved signed attempt is attached to a request that is no longer `sending`, or has no matching request. This check and the sending inventory share one SQLite read transaction. It does not mutate requests or signed attempts. A resolved journal associated with a non-sending request does not trigger this check.

This is **diagnostic fail-closed**, not a new global payout gate. Existing worker startup and dequeue barriers remain the runtime protections; a successful diagnostic is not proof of absence of broadcast or cross-process safety. Operator investigation must also cover unresolved signed attempts outside `sending`, including any inconsistent request status. Never clear such records or retry on the basis of this report.

Tests added: `TestSendingRecoveryEvidenceDetachedJournalFailsClosed115` (queued and sent requests with unresolved attempts), and `TestSendingRecoveryEvidenceResolvedNonSendingHistoryAllowed115` (resolved history is not a false alarm). Tests must be executed on Go 1.24+ before applying this cumulative incremental.

## Iter116 — invalid journal metadata guard

The read-only inspector fails closed when it encounters an empty `resolved_at` (not equivalent to SQL NULL), an empty transaction hash, an empty signed transaction payload, or multiple unresolved attempts for one claim. These are database-integrity anomalies, not evidence that broadcast did or did not occur. Do not manually normalize the values or retry payments. Preserve evidence, keep payout stopped, and investigate against the authoritative RPC and migration history. The guard does not cryptographically verify all journal fields; that remains the responsibility of the signed-journal verification path.

Regression tests: `TestSendingRecoveryEvidenceMalformedResolutionFailsClosed116` and `TestSendingRecoveryEvidenceEmptySignedPayloadFailsClosed116`. No Go test execution is claimed for this increment until validated with Go >=1.24.


### Iteración 117 — metadatos incompletos

Si la inspección informa metadatos inválidos (remitente, preparación, nonce o cadena), conservar intacta la base, no liberar ni reencolar la reserva y verificar contra evidencias RPC externas. Los controles son diagnósticos; no prueban que una transacción no haya sido transmitida.

### Actualización 118–119: invariantes del diagnóstico

El inventario de solo lectura ahora devuelve error si detecta dos o más solicitudes `sending` en una misma base SQLite; esto señala una violación del contrato de reserva exclusiva, no una autorización para cambiar estados. Asimismo, rechaza fechas `prepared_at` o `resolved_at` del journal que no puedan interpretarse como RFC3339Nano. El operador debe preservar una copia de la base, investigar el origen de la inconsistencia y conciliar evidencia de la cadena antes de cualquier acción. No corregir manualmente fechas o estados para conseguir un inventario limpio sin evidencia auditada. Estos controles no sustituyen exclusión distribuida entre bases independientes ni verificaciones EVM.

### Actualización 120–121: estado NULL y cronología de journal

La inspección rechaza un journal firmado sin resolver cuyo claim tiene estado SQL `NULL` (cuando el esquema permite esa corrupción). También rechaza resoluciones cuyo timestamp sea anterior al de preparación, aunque ambas fechas sean sintácticamente válidas. Son anomalías que requieren preservación de evidencia y conciliación externa; no prueban si existió broadcast. No editar fechas ni estados para superar el diagnóstico y no reencolar. El diagnóstico sigue sin exponer un endpoint público ni ejecutar transiciones.

## Iteraciones 122–123 — barrera estricta de arranque y pruebas entre conexiones

El arranque con emisor en vivo y worker habilitado invoca la inspección estricta después de la conciliación RPC inicial y del chequeo de intentos sin resolver. Una anomalía del journal o cualquier reserva `sending` bloquea el arranque. El diagnóstico es de solo lectura: no utilizar su resultado para justificar liberaciones, reintentos ni retransmisiones. Las pruebas de conexiones independientes usan un mismo archivo SQLite; no demuestran coordinación de emisores que utilizan bases diferentes. Antes de aplicar en producción, validar tests/race/build, reinicios reales y la operación sobre una copia de base con historial conocido.

### Extensión iter124–125

La inspección bloquea si encuentra un nonce firmado sin resolver compartido por claims diferentes para el mismo `(chain_id, sender_address)` normalizado; en bases migradas correctamente el índice único global ya evita ese escenario. También bloquea si distintos claims comparten el mismo hash de transacción al ignorar mayúsculas/minúsculas, aunque sus registros figuren resueltos. Ninguno de estos errores autoriza reintentos: conservar evidencia, revisar migraciones y contrastar RPC/cadena antes de una resolución operativa.

### Ampliación iter126–127

El diagnóstico de arranque también considera corrupto un hash de transacción repetido tras normalización de mayúsculas/minúsculas, incluso si ambas entradas pertenecen al mismo claim y figuran resueltas. Un journal resuelto con `claim_id` nulo o en blanco también bloquea el diagnóstico. Ninguno de estos resultados justifica eliminar filas o retransmitir; conservar evidencia, comparar con RPC y escalar a resolución manual auditada. Validación Go normal/race/build aún requerida.

### Iteraciones 128–129: historial resuelto huérfano

La inspección también bloquea journals firmados con `resolved_at` válido pero cuyo `claim_id` no existe en `requests`. No eliminar ni recrear automáticamente filas: preservar la base y contrastar con respaldos, historial de solicitudes y evidencia RPC. El historial resuelto correctamente asociado a un claim existente no impide por sí solo el arranque. Este control no prueba finalidad on-chain.

### Iteración 130 — orden de arranque

Con pagos reales y worker habilitado, el arranque realiza una inspección de integridad local **antes** de la reconciliación RPC y vuelve a inspeccionar después. Si el preflight falla, no intentar borrar filas, forzar `resolved_at` ni reencolar: conservar copia de la base y evidencia RPC, detener el worker y escalar a revisión manual. El preflight es de solo lectura; la reconciliación posterior puede escribir únicamente conforme a sus controles existentes. No se garantiza exclusividad entre bases independientes.

## Iteraciones 131–132 — arranque live sin worker

El preflight de integridad del journal se ejecuta antes de reconciliar en cualquier arranque live, aun si el worker está deshabilitado. Después de reconciliar, el inspector se vuelve a ejecutar: cualquier error de integridad bloquea el arranque. Una reserva `sending` pendiente bloquea la activación del worker; con el worker deshabilitado puede mantenerse el servicio para investigación sin iniciar pagos. No interpretar esto como autorización para liberar, reencolar o retransmitir. La inspección no bloquea escrituras de otros procesos durante el intervalo entre preflight y reconciliación. Validar con Go >= 1.24, race y pruebas RPC antes de aceptación.

### Iteraciones 133–135 — IDs canónicos y evidencia temporal de reservas (X.5)

- **133:** la clasificación de reservas `sending` rechaza IDs vacíos, solo espacios o con espacios al principio/final, evitando devolver evidencia con identidad no canónica. Regresión para ID compuesto por espacios.
- **134:** la inspección rechaza también `claim_id` no canónicos en journals firmados, aunque figuren resueltos; prueba de historial con ID terminado en espacio (omite el caso si el esquema impide crear ese legado).
- **135:** regresión read-only para `updated_at` inválido de una reserva `sending`, verificando que el diagnóstico no cambie el estado ni el timestamp original.
- **Alcance:** validación defensiva y pruebas; no hay recuperación automática, RPC nuevo, fencing, coordinación entre bases ni retransmisión. Go >=1.24 necesario para suite/race/build, todavía sin aceptación funcional.
- **Pendientes:** P0 X.5 recuperación y reconciliación EVM con finality/reorg, nonces y coordinación; X.7 autoridad, X.4 Wallet, X.6 HTTP/OpenAPI, X.3 catálogo, X.1–X.2 administración y aceptación general PhaseX.

### Corte 137: historial firmado en claims encolados

El diagnóstico de arranque y la reserva exclusiva deben **bloquear** un claim `queued` si existe cualquier registro en `signed_transaction_attempts` para ese claim, incluso con `resolved_at` no nulo. Un journal resuelto representa evidencia de un intento previo, no autorización para volver a pagar. Investigar manualmente la transición de estado y contrastar con la cadena; no borrar el journal ni reencolar para forzar un pago. La barrera de `DequeueOneForPayout` protege también contra alteraciones posteriores al preflight, únicamente dentro del mismo archivo SQLite.

**Validación pendiente:** Go >=1.24: suite normal, race, build, integración RPC y pruebas de reinicio. No habilitar producción ni retransmisión automática con este corte sin aceptación.


### Iteraciones 138–139 — defensa de reserva tras preflight (X.5)

- **138:** regresión de dos conexiones SQLite independientes: un claim `queued` con historial firmado resuelto impide que otro proceso reserve un segundo claim limpio en el mismo archivo. La prueba verifica que ambos estados permanecen `queued`. No demuestra exclusión entre archivos o bases independientes.
- **139:** `DequeueOneForPayout` también rechaza journals históricos huérfanos (incluidos los resueltos), aunque se hayan introducido después de la inspección de arranque. La condición se evalúa en el `UPDATE` transaccional y se acompaña de un error diagnóstico explícito si no hay reserva. Regresión read-only, omitiendo la inyección cuando el esquema prohíbe el estado legado.
- **Validación:** cambios formateados y ZIP verificable; pruebas Go, `-race` y build pendientes de Go >=1.24. No autoriza retry, liberación de `sending` ni retransmisión.
- **Pendientes P0:** recuperación segura con evidencia RPC, coordinación entre bases distintas, fencing/leases/nonces y finality/reorg; pendientes generales X.1–X.7 conservados.

### Iteraciones 140–141 — bloqueo en el momento de reservar

La inspección de arranque no constituye un bloqueo permanente frente a otras conexiones. La reserva exclusiva ahora vuelve a comprobar en su propia operación SQL la inexistencia de hashes duplicados (sin distinción de mayúsculas) y metadatos estructuralmente corruptos del journal firmado, incluso si los registros están resueltos. Ante errores de `duplicate signed transaction hash` o `corrupt signed journal metadata`, detener el worker, preservar la base y contrastar la evidencia con RPC. No borrar journals, cambiar `resolved_at`, reencolar ni retransmitir automáticamente. Validación Go >=1.24 y pruebas de integración pendientes; no desplegar en producción sin aceptación.

### Iteraciones 142–143 — fechas históricas en reserva

La reserva exclusiva rechaza fechas históricas no interpretables (`julianday` nulo) y resoluciones anteriores a la preparación. Ante bloqueo: no alterar manualmente estados ni retransmitir; conservar SQLite y consultar RPC para investigación. El preflight conserva la validación estricta RFC3339Nano. Validar suite/race/build con Go >=1.24 antes de aceptación.

### Iteraciones 144–146 — última barrera de timestamps en la reserva

El preflight comprueba timestamps `RFC3339Nano`, pero una conexión externa puede modificar el journal después del arranque. La reserva SQLite ahora vuelve a validar todos los timestamps históricos con Go dentro de la misma transacción de reserva, antes del commit. La verificación complementa `julianday`: rechaza formatos no RFC3339 y detecta resoluciones anteriores por diferencias de nanosegundos. Ante error se revierte la reserva; **no** se libera, reencola ni retransmite un pago existente.

Regresiones: `TestDequeueRejectsJournalTimeBeyondSQLitePrecision144145`, `TestDequeueAcceptsValidNanosecondJournal146`. Pendiente ejecutar con Go 1.24+, `go test -count=1 ./... -timeout 300s`, `go test -race -count=1 ./... -timeout 300s`, `go build ./cmd/scavium-faucet`.

La validación de historial completo por reserva puede ser costosa con journals extensos; medir y optimizar sin debilitar la atomicidad antes de producción. Continúan pendientes recuperación controlada, fencing, coordinación entre bases, reconciliación RPC real y reorgs.

### Implementación 26 — iteraciones 147–148 (acumulativas, pendientes de aceptación)

- **147:** `DequeueOneForPayout` valida con `time.RFC3339Nano` el historial firmado incluso cuando no hay un claim `queued` elegible. Antes, `UPDATE ... RETURNING` sin filas omitía la validación Go y podía devolver un poll vacío exitoso ante historial con fechas no canónicas que SQLite aceptaba. Nueva regresión de rechazo read-only con historial `confirmed` y sin claim pendiente.
- **148:** regresión positiva de poll vacío con journal histórico resuelto y tiempos nanosegundos válidos, para no introducir falsos bloqueos.
- **Alcance:** la validación temporal Go es transaccional en un único archivo SQLite; los controles SQL estructurales siguen evaluándose dentro de `UPDATE` solo cuando existe un candidato. No se declara una inspección general completa para polls vacíos. No hay recovery automático, coordinación entre bases, RPC, leases, fencing ni finality.
- **Validación pendiente:** suite Go >=1.24, `-race`, build e integración EVM; sin aceptación funcional. Recomendado aplicar el acumulativo 148 en desarrollo y ejecutar pruebas antes de ampliar pagos.

### Implementación 26 — iteraciones 149–151 (acumulativas, pendientes de aceptación)

- **149:** `DequeueOneForPayout` comprueba explícitamente la cardinalidad de `sending` en el camino `UPDATE ... RETURNING` sin filas. Si existen dos o más reservas `sending`, devuelve error de invariante en lugar de un poll vacío aparentemente normal; no cambia ningún claim.
- **150:** regresión positiva: una única reserva `sending` sin claim `queued` mantiene el poll vacío sin error, conservando compatibilidad con el caso de pago en curso.
- **151:** regresión de persistencia/reinicio con SQLite en archivo: un claim `queued` con historial firmado resuelto impide reservar otro claim limpio después de cerrar y reabrir el store. Verifica estados sin cambios.
- **Alcance:** defensa fail-closed y pruebas de reinicio en una base SQLite compartida. No constituye recuperación automática ni coordinación entre bases independientes, ni resuelve RPC, nonce fencing, finality o reorg.
- **Validación:** gofmt y estructura ZIP verificables; Go >=1.24, suite completa, `-race`, build e integración EVM pendientes de ejecución. Se recomienda aplicar acumulativo 151 en desarrollo y ejecutar pruebas antes de avanzar.

### Iteraciones 152–154: tipo de evidencia firmada

El journal `signed_transaction_attempts.signed_tx` debe ser un BLOB SQLite no vacío. Un valor TEXT no vacío (posible por afinidad permisiva) se considera evidencia estructuralmente inválida y bloquea tanto la inspección de arranque como la reserva exclusiva, incluso en polls vacíos. La validación de tipo no sustituye comprobación criptográfica ni prueba RPC. Regresiones negativas y positiva añadidas; requieren ejecución con Go >=1.24 antes de aceptación.

### Implementación 26 — iteraciones 155–157 (acumulativas, sin aceptación funcional)

- **155:** el poll vacío de `DequeueOneForPayout` comprueba identidad canónica y timestamps RFC3339Nano de una única reserva `sending` existente, aun sin candidato `queued`; evita aceptar evidencia de reserva corrupta introducida después del preflight.
- **156:** regresiones negativas para ID vacío/no canónico, fechas inválidas y actualización anterior a creación; se comprueba que el diagnóstico no modifica las filas.
- **157:** regresión positiva con una reserva `sending` válida, cierre y reapertura de SQLite; poll vacío normal y persistencia de estado.
- **Alcance:** validación defensiva de un archivo SQLite, no recuperación de reservas, no coordinación entre bases, no leases/fencing, no RPC/finality/reorg.
- **Validación pendiente:** Go >=1.24, suite completa, race detector, build e integración EVM. No se declara PASS funcional. No desplegar en producción sin aceptación.

### Iteraciones 158–160 — barrera de nonce en reserva exclusiva

La reserva transaccional comprueba ahora que no existan intentos firmados sin resolver de diferentes claims que compartan `(chain_id, lower(trim(sender_address)), nonce)`. La comprobación también se ejecuta en el camino sin candidato encolado; si detecta colisión, bloquea con diagnóstico y no autoriza reintentos. Un journal resuelto válido no se trata como colisión activa. La restricción SQL de la migración puede impedir insertar el escenario anómalo en primer lugar. No interpretar ninguna de estas comprobaciones como prueba de ausencia de broadcast ni como autorización de recuperación.

**Corte 160:** validación Go >=1.24, `go test`, `go test -race`, build e integración EVM pendientes; no desplegar en producción. Próximo trabajo P0: recuperación con evidencia RPC y control de propiedad del emisor, no más controles aislados sin aceptación de esta base.

### Iteraciones 161–163: seguridad de la cola antes de reservar
- Se rechaza cualquier `next_attempt_at` no nulo que no pueda interpretarse como RFC3339Nano en claims `queued`, incluso si no hay pago elegible.
- La transición a `sending` no se confirma si el identificador del claim reservado es no canónico o si sus fechas de creación/actualización son inválidas o están invertidas.
- Se conserva la elegibilidad de otros claims cuando una solicitud tiene un `next_attempt_at` futuro válido.
- Estas verificaciones son defensas locales SQLite, **no** recuperación automática ni coordinación entre bases independientes. Requieren pruebas Go 1.24, race, build y aceptación antes de producción.

### Iteraciones 164–166 (implementación 26; acumulativo, pendiente de aceptación)

- **164:** la reserva valida identidad canónica y cronología `created_at`/`updated_at` de **todos** los claims `queued`, incluidos los diferidos, dentro de la misma transacción; evita que un claim corrupto no elegido quede oculto tras otro elegible. Pruebas de identidad, fechas y cronología, con rollback del claim limpio.
- **165:** regresión de poll vacío con único claim diferido y `updated_at` inválido; el resultado debe ser error y no éxito vacío.
- **166:** regresión positiva con claim diferido válido y otro elegible; la primera reserva funciona y la segunda consulta retorna vacío sin errores.
- **Límite:** no habilita recuperación de `sending`, reintentos, broadcast, coordinación entre bases, leases/fencing, ni resuelve RPC/finality/reorg. La inspección O(n) del inventario `queued` requiere medición de rendimiento.
- **Validación:** gofmt y ZIP verificables localmente; suite Go >=1.24, race, build e integración EVM pendientes. Aplicar únicamente en desarrollo y no declarar PASS funcional sin ejecución.


### Incrementales 167–169 — precisión temporal de reserva (implementación 26)

- 167: la comparación `julianday` de SQLite tiene resolución efectiva de milisegundos; después del `UPDATE ... RETURNING` se verifica `next_attempt_at` mediante Go `time.RFC3339Nano` contra el instante capturado antes de reservar. Una selección prematura devuelve error y revierte la transacción; no se habilita pago anticipado.
- 168: prueba dirigida de reintento futuro por 100 microsegundos y aceptación posterior al vencimiento, usando reloj fijo.
- 169: pruebas de programación nula y fecha malformada; conservan el comportamiento fail-closed.
- Límite: no se ejecutó suite/race/build en este entorno (Go 1.23.2 frente al requisito Go 1.24); falta aceptación de usuario y pruebas de integración.
- Pendiente: X.5 recuperación segura de `sending`, coordinación/fencing, nonces, RPC/finality/reorg; medir costos de barridos de cola/journal y aceptación PhaseX.


### Iteraciones 170–172 — selección exacta de reintentos (implementación 26)

- **170:** el candidato de `DequeueOneForPayout` se elige dentro de la misma transacción mediante comparación de instantes Go `time.RFC3339Nano`, en lugar de `julianday` (que pierde precisión). La reserva sigue protegida por `UPDATE` condicional y guardas de journal; el chequeo final de fecha permanece como defensa redundante. Si todas las solicitudes están diferidas, se conserva el camino de poll vacío con sus diagnósticos.
- **171:** regresión determinista con reloj fijo: el reintento futuro por 100 microsegundos no bloquea la selección de otro claim elegible; luego del vencimiento vuelve a ser elegible.
- **172:** regresión de offsets RFC3339 equivalentes, desempate determinista por ID y cola totalmente diferida.
- **Costo/limitación:** se agregó otro recorrido O(n) de cola, además de la validación previa; debe consolidarse y medirse antes de producción. No se implementó recuperación de `sending`, fencing, coordinación entre bases, ni RPC/finality/reorg.
- **Aceptación pendiente:** Go >=1.24, suite completa, `-race`, build e integración EVM. No declarar PASS funcional sin ejecutar.

### Corte iter175 (implementación 26)

Las iteraciones 173–175 consolidan validación y selección del inventario `queued` en un único recorrido transaccional, preservando el rechazo de claims diferidos corruptos y el orden por instante real. No alteran el estado `sending`, no ejecutan recuperación ni retransmiten transacciones. Validar con Go >=1.24 (`go test -count=1 ./... -timeout 300s`, `go test -race -count=1 ./... -timeout 300s`, `go build ./cmd/scavium-faucet`). Mantener deshabilitado despliegue productivo hasta aceptación. Pendientes X.5: recuperación de `sending`, leases/fencing, nonce ownership, RPC/finality/reorg y coordinación entre bases.

### Iteraciones 176–178 — tipos físicos de fechas SQLite (implementación 26)

- **176:** el inventario `queued` verifica que `created_at`, `updated_at` y `next_attempt_at` (cuando existe) sean valores SQLite TEXT, además de validar RFC3339Nano. Pruebas negativas para los tres campos.
- **177:** el poll vacío con una reserva `sending` valida que sus dos timestamps sean TEXT; rechaza almacenamiento numérico y conserva la reserva sin modificar.
- **178:** el journal firmado exige `prepared_at` TEXT y `resolved_at` TEXT o NULL en la comprobación final transaccional; prueba de historial resuelto válido y corrupción posterior con cola vacía.
- **Limitaciones:** no recupera pagos, no introduce reenvíos, leases/fencing ni coordinación multi-base. Pruebas Go >=1.24, race, build e integración EVM todavía pendientes; evaluar costos de inspección del journal.

### Iteraciones 179–181 — selección streaming sin ordenamiento SQL (implementación 26)

- **179:** se elimina `ORDER BY id` del recorrido completo de solicitudes `queued`; la selección ya calcula el mínimo por instante RFC3339Nano e ID dentro de Go. No necesita ordenar previamente todas las filas en SQLite. Se preserva la validación de todas las filas y la transacción de reserva.
- **180:** regresión de orden de inserción inverso y offsets horarios equivalentes, comprobando el desempate determinista por ID.
- **181:** regresión negativa: una solicitud diferida corrupta debe detectarse aunque exista una candidata válida anterior.
- **Límite de rendimiento:** se elimina un ordenamiento SQL potencial, pero el barrido O(n) de `queued` y múltiples comprobaciones del journal permanecen. La mejora real requiere benchmark con datos representativos.
- **Aceptación:** no se declara PASS de Go/race/build hasta ejecutar con Go >=1.24 sobre la base completa; no hay recuperación automática de `sending`, coordinación multi-base, leases/fencing ni reconciliación RPC/finality/reorg.

### Iteraciones 182–184 — preflight transaccional de sending (implementación 26)

- **182:** `DequeueOneForPayout` inspecciona hasta dos reservas `sending` antes del UPDATE, incluso cuando existe un claim `queued` elegible. Rechaza explícitamente dos reservas sin cambiar la cola.
- **183:** el preflight único comprueba identidad, tipo físico TEXT y cronología RFC3339Nano de la reserva activa; elimina la inspección duplicada que solo se ejecutaba en polls vacíos. Pruebas de corrupción con trabajo elegible.
- **184:** prueba positiva de una sola reserva `sending` válida junto a un claim `queued`: poll vacío sin mutaciones.
- **Límites:** no se implementa recuperación/rebroadcast ni coordinación multi-base; journal sigue requiriendo varios barridos, pendiente benchmark. Requiere Go >=1.24, suite/race/build e integración EVM para aceptación.

### Iteraciones 185–187 — consistencia de preflight y lectura streaming (implementación 26)

- **185:** el inspector de arranque verifica `typeof(prepared_at)=text` y `typeof(resolved_at)` en `text/null`, evitando que un BLOB RFC3339 aparente ser una fecha aceptable; prueba negativa para ambos campos.
- **186:** se elimina el `ORDER BY` de los barridos completos de timestamps del journal, tanto en el inspector como en la reserva; ninguna validación depende del orden de las filas. El costo sigue siendo O(n), sin benchmark todavía.
- **187:** regresión positiva para historial firmado resuelto con fechas TEXT y sin reservas activas; el inspector no debe bloquear datos legítimos.
- **Estado:** cambios estáticos pendientes de suite Go >=1.24, race, build e integración EVM. No se implementó recuperación automática ni reconciliación RPC; X.5 permanece abierto.

### Iteraciones 188–190 — preflight único de timestamps firmados (implementación 26)

- **188:** `validateSignedJournalTimesForReservation` se ejecuta una sola vez, antes del `UPDATE`, dentro de la misma transacción SQLite. Se elimina su invocación duplicada de las ramas de reserva y poll vacío. Se preservan las guardas SQL de integridad y el rollback.
- **189:** regresión negativa con resolución anterior a preparación por 100 ns: el claim elegible debe permanecer `queued`.
- **190:** regresión positiva con historial resuelto válido: la reserva legítima debe continuar funcionando.
- **Límites:** no se reduce el costo de las demás consultas SQL al journal ni se implementa recuperación de `sending`; no hay lease/fencing, coordinación multi-base o RPC/finality/reorg. Suite Go >=1.24, race, build e integración EVM pendientes.


### Incrementales 191–193 — preflight consolidado de evidencia firmada

- 191: la inspección transaccional previa a reservar valida también metadatos esenciales del journal (`claim_id`, `tx_hash`, tipo y longitud del payload, nonce, emisor y cadena) en el mismo recorrido de timestamps; las barreras SQL atómicas permanecen.
- 192: regresiones de payload TEXT, payload vacío y chain ID inválido en historial resuelto, comprobando rollback de un claim encolado.
- 193: regresión de poll sin candidatos para impedir que el historial con payload TEXT corrupto pase inadvertido.
- Estado: implementación 26 abierta. Sin ejecución de tests Go/race/build en este entorno (Go 1.23.2 frente a go.mod >=1.24). No se ha implementado recuperación RPC ni retransmisión automática.


## Iterations 194–196 — Idle reservation without unnecessary UPDATE

- 194: `DequeueOneForPayout` handles an empty/deferred-only queue without attempting a conditional `UPDATE`; the same fail-closed blocker diagnostics are reused for the no-row outcome of a real reservation. The read-only transaction still commits normally.
- 195: regression for repeated idle polls preserving a deferred queued claim.
- 196: regression for unresolved signed journal evidence blocking an idle poll, without mutating the active sending claim.
- This is **not** a recovery/rebroadcast implementation. Existing SQLite preflight scans remain O(queue + journal); no benchmark claim is made.
- Local Go toolchain 1.23.2 cannot execute module tests requiring Go >=1.24; run the full test/race/build suite on the project host before accepting this patch.

### Incrementals 197–199 — Consolidated blocker inspection

`DequeueOneForPayout` now evaluates cross-row journal blockers using a single read-only SQL stream inside its reservation transaction, rather than multiple standalone blocker queries. It still validates individual signed evidence before this scan and retains SQL predicates on the conditional reservation write. The scan does **not** resolve or rebroadcast a signed transaction and must not be interpreted as permission to retry a `sending` claim. Validate the full Go test/race/build suite on Go >=1.24 before applying to any live payout worker. Recovery remains manual and fail-closed pending RPC-backed design and acceptance.

## Cut 202 — merged journal preflight, no automatic recovery

The reservation path now inspects the signed journal in a single transaction-snapshot pass before attempting any queued-to-sending transition. This checks individual signed evidence and cross-row blockers, including unresolved attempts and replay histories. Conditional SQL guards remain in the UPDATE for defense in depth. Tests added for corrupt BLOB timestamps, valid multi-row resolved history, and idle polling with unresolved signed evidence.

**Operational policy unchanged:** never manually reset a `sending` claim or rebroadcast a signed transaction based solely on elapsed time or an empty poll. Preserve the database and signed evidence; establish transaction outcome and finality through trustworthy RPC evidence and the documented reconciliation path before taking any recovery action. This cut does not implement automated recovery. Tests and race/build acceptance require Go >=1.24 and have not passed in this environment.


### Implementation 26 — iterations 203–205 (2026-11-14)

- **203:** Removed the redundant full signed-journal scan on the conditional UPDATE no-row branch. The same transaction has already performed the full preflight, and the UPDATE retains independent SQL fail-closed predicates. No automatic recovery or replay is enabled.
- **204:** Added regression for repeated polling while a legitimate sending reservation exists: a second queued claim must remain queued without error.
- **205:** Added a reproducible idle-poll benchmark with 0, 32, and 256 resolved signed journal rows. Benchmark results are **not available** in this environment (Go 1.23.2; module requires >=1.24).
- **Acceptance:** go test, race, build, and EVM integration remain unverified here. Do not deploy based on ZIP integrity alone. X.5 safe sending recovery, RPC reconciliation, finality, nonce ownership, fencing, and multi-process coordination remain open.

### Incremental 206 — validation required

- SQLite independent-connection reservation retries only busy transactions from a fresh snapshot; retry count is bounded and respects context cancellation.
- Test-only corrections distinguish raw persisted state from intentionally malformed timestamps that the normal claim decoder rejects.
- Apply incremental 206 to implementation 26 and run `go test -count=1 ./... -timeout 300s && go test -race -count=1 ./... -timeout 300s`. A PASS is not claimed until user test output confirms it.
