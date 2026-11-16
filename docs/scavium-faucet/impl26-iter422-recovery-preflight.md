
## Second internal pass — concrete SQLite adapter and fail-closed outcomes

`Store.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{...})` provides a concrete callback for `WithConfirmedRecovery422`. It invokes the existing renewing, fenced reconciler with explicit RPC client, confirmation depth, owner, lease TTL and maximum batch size. It refuses invalid configuration, RPC/fence failures and any inspected signed attempt that remains unresolved. It never submits a transaction. Configure only before starting the worker, with a trusted canonical-header-capable RPC and an operator-approved confirmation policy. **No automatic production wiring is introduced.**

Tests added in the SQLite package cover an unresolved receipt, invalid configuration, a lease held by another owner and cancellation. The worker tests independently cover ordering and fail-stop. These tests are source-level additions and must be executed on Go 1.24+ before accepting the ZIP.

## Acceptance gates before applying incremental 422

1. Verify Go 1.24+ and run `go test -count=1 ./... -timeout 300s` and `go test -race -count=1 ./... -timeout 300s` from the repository root.
2. Run `go build ./cmd/scavium-faucet` and inspect any failure before applying the incremental.
3. Do not enable the opt-in hook in production without integration validation against the intended chain/RPC and a review of lease owner identity and timeout policy.
4. If any suite fails, do not treat the patch as validated; send the complete output for the next internal correction cycle.

### Iteración interna adicional — verificación posterior del inventario

La reconciliación acotada no basta por sí sola para declarar habilitada la
reserva siguiente. Tras completar el lote, el adaptador inspecciona el inventario
persistido de `sending` y el conteo de intentos firmados pendientes. Cualquier
reserva `sending`, incluso sin journal o con journal ya resuelto, requiere
revisión manual; un conteo de journal no nulo también bloquea. Los errores de
inspección se propagan fail-closed. La inspección es de solo lectura y no
reemplaza la barrera transaccional de reserva exclusiva: otros procesos pueden
cambiar el estado inmediatamente después de la lectura.

Se añadió una prueba de paso con inventario vacío. Se mantiene pendiente la
prueba E2E con reserva `sending` sin journal, restart real y RPC externo.

### Iteración interna adicional 422 — opt-in estricto y regresiones de inventario

- Un `WithConfirmedRecovery422(nil)` explícito ahora falla cerrado en vez de desactivar silenciosamente el preflight; la configuración por defecto sin opt-in no cambia.
- Se agregaron regresiones para reservas `sending` sin journal y para historial firmado resuelto cuyo claim sigue `sending`. Ambos estados deben bloquear nuevos pagos, sin broadcast.
- Estas pruebas son nuevas y **no se declaran PASS**: el entorno disponible tiene Go 1.23.2 y el módulo exige Go 1.24. La seguridad entre procesos, la revalidación de lease y la integración EVM real siguen pendientes.

## Extensión acumulativa iter423: inspección bajo fencing

El preflight realiza la comprobación de reservas `sending` y journal pendiente antes de liberar el lease renovable; una revalidación final del fence impide que el retorno exitoso oculte un vencimiento durante la comprobación. La reserva transaccional exclusiva sigue siendo la autoridad final y la recuperación no emite transacciones. La API pública de reconciliación renovable conserva el comportamiento anterior si no se configura el hook interno. La implementación no equivale a finality ni a coordinación de nonces entre bases diferentes.

### Iteración 424 — inspección inicial antes del lote

La modalidad opt-in inspecciona ahora el inventario de reservas y el journal
**dentro del lease adquirido y antes de la reconciliación**. Si la inspección
falla, no se inicia el lote ni se persisten observaciones RPC nuevas. La
inspección final de 423 sigue bajo el mismo lease. No implica atomicidad
entre la liberación del lease y la siguiente reserva: el mecanismo SQLite de
reserva exclusiva continúa siendo la barrera final. Prueba adversarial añadida;
requiere validación Go 1.24+ antes de aplicar en desarrollo.

### Iteración 425 — clasificación antes del lote

La inspección inicial ahora rechaza inmediatamente una reserva `sending` sin journal firmado, con historial firmado resuelto o sin una única referencia firmada pendiente. Solo un intento firmado no resuelto con referencia RPC completa puede llegar a la reconciliación canónica. La comprobación se realiza con el fence vigente, antes de registrar nuevas observaciones. El rechazo exige intervención manual; nunca prueba que el broadcast no ocurrió.

### Incremental 426 — fence revalidado antes de la consulta RPC

El preflight opt-in revalida el token de fencing inmediatamente después de la
inspección inicial y antes de ejecutar el reconciliador canónico. Si el lease
se perdió durante la lectura, no se inicia el lote. Se conserva el control
posterior a la inspección final, el heartbeat y la barrera transaccional de
reserva exclusiva. Se agregaron pruebas adversariales para historial firmado
en una reserva reencolada y cancelación previa. No se habilita broadcast.

**Evidencia pendiente:** ejecución Go 1.24+, `-race`, restart multiproceso,
RPC EVM real y confirmación de política de reorg/finality.

### Incrementales 427–429 — regresiones acumuladas de seguridad

Se añaden pruebas end-to-end del callback `ConfirmedRecoveryPreflight422`: resolución canónica confirmada e idempotencia, ausencia reiterada de recibo, error RPC, corrupción de hash del journal, recibo en bloque no canónico y RPC lento con lease renovable. Todas exigen que la reconciliación nunca retransmita y que los estados ambiguos permanezcan bloqueados. No se modifican las APIs ni se habilita el callback por defecto. Las pruebas están **pendientes de ejecución** con Go >=1.24 y no sustituyen la integración multiproceso ni las pruebas EVM reales.

#### Iter430–432: ampliación acumulativa de regresiones

Iter430 cubre configuración inválida y receptor SQLite nulo; iter431 verifica que un preflight no suplante un lease perteneciente a otro operador; iter432 comprueba que el worker vuelva a ejecutar el preflight en cada lote, bloqueando el siguiente cuando la recuperación deja de ser segura. Son pruebas nuevas aún sin ejecutar con Go 1.24+; no constituyen habilitación de producción.

## Iter433–435 — pruebas de recuperación sobre archivo SQLite físico

Los entrypoints públicos del reconciliador rechazan Store nulo. Se añaden
regresiones de cierre/reapertura de DB con intento firmado pendiente, lease
compartido entre dos handles, reserva sending sin journal después de reapertura
y preflight vacío desde segunda conexión. Estas pruebas no reemplazan la
validación multiproceso, EVM real, reorg, ni ejecución de `go test -race`.
