# PhaseX.7 — ERC20 on-chain authority verification and automatic registration

> **Current state (impl24):** SQLite opt-in owner/role verification, verified administrative activation, and transactional disable/audit are implemented. The developer-provided normal and race test runs pass. Live trusted-RPC compatibility and deployment smoke are not yet certified. Earlier checkpoints below are historical, not the current implementation state.

**Status: IMPLEMENTED BEHIND OPERATOR OPT-IN / PRODUCTION ROLLOUT NOT CERTIFIED.** This document defines the security contract and tracks historical checkpoints. PhaseX remains permanently open and independent of Phase 31+.

## Security invariant

Wallet challenge/proof proves control of the signing address, **not** contract ownership. Auto-approval is permitted only after fresh, positive, unambiguous on-chain authority verification against an operator-configured trusted SCAVIUM RPC endpoint. Missing/reverted/ambiguous responses, RPC failure, wrong chain, unsupported proxy/contract, stale chain state or unverifiable authority => `pending` manual admin review, never auto-approval. An explicit contract mismatch, invalid signature, malformed address, native asset, reserved token ID or other invalid request => controlled rejection. No requester-supplied RPC URLs.

## Authority policy and rollout

1. **Initial allowlisted path:** EVM contract exists at requested chain/address and has code; read and validate ERC20 metadata (`name`, `symbol`, `decimals`, where exposed), and call `owner()` using `eth_call`. Require an ABI-valid, nonzero address equal to the wallet-proof signer; verify network/chain ID and token contract address. For a recognized EIP-173 `owner()` interface, treat positive current owner as authorized only when the contract is not an unsupported proxy. Unknown proxies fail closed to manual review. Check metadata against the chain; reject inconsistent contract claims or route ambiguous metadata to manual review.
2. **Explicit opt-in policy, separately gated:** role-based `hasRole(role, signer)` may authorize registration only for a configured, documented role (not arbitrary caller-provided role). Do not equate `DEFAULT_ADMIN_ROLE` with token ownership by default; establish an allowlist of supported role policies. Include contract/interface verification.
3. **Future mechanisms, disabled by default:** EIP-1271 contract-wallet signatures (must bind proof to chain, contract and operation); EIP-1967/ProxyAdmin authority (upgrade rights are not token-owner rights); deployer transaction evidence (deployer is not necessarily current owner); custom governance/multisig authorities. None may silently auto-approve without an explicit vetted rule.

## Workflow

- Submit registration using the existing Phase 30 one-use challenge and existing PhaseX Wallet endpoint; preserve legacy/native claim behavior and admin review APIs.
- Validate request and unique pending token ID before consuming challenge; do not let unverified claims become enabled tokens. For supported verified ownership, atomically create approved registration + enabled dynamic token + durable audit with recorded evidence. For inconclusive authority, atomically persist pending registration + durable submission audit; admin may review.
- Audit: signer, chain ID, contract, authority mechanism, evidence result, RPC block number/hash (where available), verification time, policy version, reason and decision. Do not store secrets. Never claim finalized ownership based solely on an unfinalized/reorg-prone observation; use configured confirmation/finality policy.
- Prevent TOCTOU: revalidate authority immediately before privileged approval or owner campaign mutations, using fresh chain state. Ownership transfers revoke future privileges; allow emergency admin suspension. No unbounded authority cache. Handle RPC outage by failing closed for privileged operations, without invalidating existing public claims.
- Maintain transactional SQLite invariants (registration/token/audit all-or-nothing, duplicate concurrency/idempotency) and safe in-memory parity (non-durable fallback cannot claim durable guarantees). Preserve operator override and manual review.
- Auto-approval is a separate configurable feature flag, default **off** until verified integration tests and operator deployment approval. Preserve current manual-review behavior when disabled.

## Acceptance and rollout

Tests: positive owner; different signer; zero/invalid owner; missing code; wrong chain; malformed/reverting `owner()`; ERC20 metadata mismatch; unsupported proxy; role policy disabled/enabled; EIP-1271 unsupported; RPC timeout/outage; reorg/stale evidence; transfer of ownership between submission and campaign; replay/expired challenge; concurrent duplicate registration; audit failure rollback; SQLite vs in-memory; HTTP auth/content-type/method/error envelopes; admin review fallback; no changes to existing claims. Use a deterministic mock JSON-RPC or local EVM test chain, not public RPC in CI. Validate gofmt, go test -count=1 ./..., bash -n, OpenAPI/docs/runbook/deployment and production smoke in controlled environment.

Deployment: document RPC endpoint, chain ID, request timeout, confirmation depth, feature flag, rate limiting and observability. Never overwrite production `.env` automatically. Enable in staged order: read-only verification/metrics -> manual decision with evidence -> opt-in auto-approval for supported `owner()` only -> explicit role policy. Roll back by disabling auto-approval without deleting approved tokens or breaking legacy claims; revoke/suspend unsafe grants via audited admin action.

## Execution steps

- `.agent/stepX.7.0.md`: architecture/policy and cross-doc baseline.
- `.agent/stepX.7.1.md`: trusted RPC + ERC20/owner verifier.
- `.agent/stepX.7.2.md`: explicitly allowed roles and unsupported mechanism fallback.
- `.agent/stepX.7.3.md`: wallet-proof integration and transactional approval.
- `.agent/stepX.7.4.md`: admin evidence/review, revalidation and audit.
- `.agent/stepX.7.5.md`: comprehensive security/integration/deployment validation.

**No automatic registration is considered delivered until all six steps and production-safe validations pass.**

## Implementation progress after impl13 audit

The `internal/chain/VerifyERC20Owner` verifier is now implemented as an isolated,
fail-closed primitive with unit tests for owner match, wrong chain, absent code,
proxy storage, RPC failure and confirmation depth. It accepts only an injected
RPC reader; the caller must supply the operator-configured trusted endpoint.
This primitive **does not** establish ERC20 interface/metadata compatibility,
fully detect every proxy type, authenticate smart-contract wallets, or itself
approve registrations. In particular, the presence of `owner()` is not a
universal proof of a token issuer's authority. It must not be used for automatic
approval until the remaining X.7 steps, runtime wiring, atomic approval,
authority revalidation and complete acceptance tests are implemented.
The default remains manual review; no automatic approval feature is enabled.

## Impl14 audit — ERC20 metadata guard

The isolated `VerifyERC20Owner` primitive now requires canonical, bounded ABI
responses for `name()`, `symbol()` and `decimals()` at the same confirmation-
delayed block as `owner()`. Invalid, unavailable, noncanonical, or unsupported
metadata fails closed to manual review. This intentionally excludes legacy
bytes32 metadata and tokens with decimals above 36 from this verification path;
manual review remains available. Metadata is recorded in the returned evidence.

**Not implemented by this patch:** trusted RPC/config runtime wiring, explicit
role policies, automatic transactional approval, durable evidence, HTTP/API
exposure, privileged-operation revalidation and end-to-end deployment tests.
No automatic approval is enabled; PhaseX.7 remains incomplete. An ERC20 metadata
response and matching `owner()` are necessary but not sufficient authorization
for production auto-approval. The existing primitive is not a proof of full
ERC20 behavior or all proxy patterns.

## Impl21 audit: authentication before RPC

The persistent Wallet registration path now validates and consumes its one-use
wallet proof **before** initiating expensive trusted-RPC authority verification.
Malformed/unauthenticated requests cannot use registration as an RPC amplifier.
The positive owner() path still requires operator opt-in and stores newly
approved tokens disabled. This change does **not** complete authority
revalidation, AccessControl role policy, in-memory parity, or full end-to-end
PhaseX.7 acceptance.

## Consolidated impl21 worktree: bounded authority RPC

The accumulated implementation applies the previous authentication-before-RPC
partial on top of impl21. On-chain authority checks now use a separate five-second
context deadline; canceled requests and RPC responses arriving after cancellation
are never accepted as positive evidence. RPC failure or timeout retains the
existing manual-review behavior when the caller remains connected. This is a
defense-in-depth improvement, **not** a completed continuous authorization
mechanism. Automatic token/campaign activation remains blocked until safe
revalidation is implemented. Role-based authorization and full integration tests
remain open.

## Consolidated impl21 iteration 2 — isolated AccessControl verification

The chain package now includes `VerifyERC20Role` as an **isolated, fail-closed
primitive** for operator-selected, nonzero `bytes32` roles. It checks the
ERC-165 AccessControl interface (`0x7965db0b`), calls
`hasRole(bytes32,address)` at the same confirmation-delayed block as the
chain, bytecode, proxy and canonical ERC20 metadata checks, and requires a
canonical true ABI result. The default-admin zero role is deliberately
rejected. Unit tests cover positive verification, role/signer ABI binding,
negative roles, invalid booleans, absent interface, proxy, metadata and chain
mismatch.

**Not enabled:** no user-supplied role can select this mechanism; no
operator-configured role allowlist or Wallet integration has been wired yet.
Therefore `VerifyERC20Role` is not called by the automatic approval path and
cannot confer privileges. The existing `owner()` opt-in and manual fallback
remain unchanged. Continuous authority revalidation, safe activation,
operator role policy, SQLite/in-memory parity, full integration tests and
production approval remain outstanding. This incremental ZIP is cumulative
against the original impl21 archive, including authentication-before-RPC and
bounded-RPC corrections.

### Iteración acumulativa 3 — inspección de proxy

El verificador fail-closed ahora revisa también `eip1967.proxy.admin` junto con los slots de implementación y beacon. Un valor no nulo obliga a revisión manual aunque `owner()` y los metadatos ERC20 respondan positivamente. Incluye regresión específica. No habilita activación ni revalidación continua; esos trabajos permanecen abiertos.

### Iteración acumulativa 4 — política de roles opt-in

`SCAVIUM_FAUCET_TOKEN_AUTHORITY_ROLE` permite configurar **un único** rol
`bytes32` (64 dígitos hexadecimales con prefijo `0x`, distinto de cero) desde
el entorno confiable del operador. Si no está configurado, el registro automático
sigue utilizando exclusivamente `owner()`. Si está configurado, se intenta
`hasRole` solamente cuando `owner()` no produce evidencia positiva; la
comprobación exige ERC-165, bloque confirmado, metadata canónica y ausencia de
proxy reconocido. La solicitud Wallet nunca suministra el rol. La evidencia
positiva se persiste con mecanismo `access_control:0x...` mediante la misma
transacción SQLite y el token sigue deshabilitado. Errores, resultados ambiguos
y falta de roles conducen a revisión manual. No se admite `DEFAULT_ADMIN_ROLE`.

**No equivale a cerrar PhaseX.7:** siguen pendientes la revalidación on-chain
antes de habilitar tokens/campañas y operaciones privilegiadas, el flujo
operativo seguro de reactivación, la paridad in-memory y pruebas de integración
con un nodo RPC real. Mantener la activación bloqueada hasta completar esos
controles.

## Consolidated impl21 iteration 5 — role approvals remain activation-locked

SQLite now records `verified_role_onchain` separately from `verified_owner_onchain`
for positive operator-configured AccessControl evidence. All existing SQL
activation guards apply to **both** reasons: token enable/update and campaign
create/update/enable cannot activate either automatically approved class without
fresh authority revalidation. The separate reason improves auditability and
prevents future policy decisions from accidentally treating role grants as owner
grants. A regression test exercises all activation paths for role approvals.
This does not implement privileged-operation revalidation or enable activation.

## Consolidated iteration 6 — ERC-165 fail-closed validation

Role verification now checks the ERC-165 interface itself (`0x01ffc9a7`),
requires the reserved invalid interface (`0xffffffff`) to return canonical
`false`, and requires the AccessControl interface (`0x7965db0b`) to return
canonical `true`, before calling `hasRole`. This rejects contracts that
indiscriminately answer `true` to interface queries. It is an additional
verification guard, **not** privileged-operation revalidation. Tokens approved
by either automatic mechanism remain disabled until a separately implemented
and tested revalidation/activation path exists.

## Consolidated iteration 7 — ERC20 interface sanity checks

Both owner and role verification now require canonical 32-byte `uint256`
responses from `totalSupply()` and `balanceOf(address)` at the same confirmed
block as metadata and authority. Malformed or reverting calls fail closed to
manual review. These read-only checks prevent metadata-only mock contracts
from passing the basic ERC20 interface gate, but **do not** prove transfer
semantics or guarantee that the token is economically safe. Privileged-operation
revalidation and activation remain disabled/pending.

### Iteración 8 — política única de verificación (sin activación)

Se centralizó la elección de mecanismo en `chain.VerifyERC20Authority`:
`owner()` tiene precedencia; solamente si falla se intenta el rol `AccessControl`
configurado por el operador. La cancelación impide intentar mecanismos alternativos.
El registro persistente usa esta política única y mantiene revisión manual ante
cualquier ausencia de evidencia positiva. Se añadieron pruebas de precedencia,
rol ausente, rol no autorizado y cancelación. **No se ha habilitado la activación**
de tokens/campañas ni se considera resuelta la revalidación privilegiada.

### Iteration 9 — immutable identity for automatically verified registrations

SQLite now rejects changes to the contract address, owner address, ERC20 type,
name, symbol, or decimals for tokens whose registration was automatically
approved via `owner()` or an operator-configured `AccessControl` role. This
applies even when the token is disabled. A second SQL predicate guards against
concurrent identity changes between validation and update. Operational fields
remain editable while disabled; activation still requires a future fresh
on-chain authority verification flow. The new regression test exercises both
rejection and permitted operational updates. This does not close PhaseX.7.

### Iteración 10 — Semántica de errores en activación protegida

Los bloqueos SQLite de `UpdateCampaign` y `SetCampaignEnabled` ahora devuelven `ErrAuthorityRevalidationRequired` cuando existe una aprobación on-chain protegida, en lugar de confundirla con un recurso inexistente. Las comprobaciones de fallo de actualización de token distinguen asimismo revalidación, identidad inmutable y ausencia de registro. Los predicados SQL siguen siendo la barrera atómica; las lecturas posteriores solo clasifican el error. Se ampliaron las aserciones de regresión para ambos mecanismos. **No se habilita aún la activación tras revalidación**: permanece pendiente el circuito de evidencia fresca y commit transaccional.

### Iteración acumulativa 11 — respuestas de storage fail-closed

La inspección de slots EIP-1967 ahora exige una palabra EVM de **32 bytes exactos** en cada respuesta `eth_getStorageAt`. Una respuesta RPC vacía, truncada o sobredimensionada se considera evidencia insuficiente y deriva a revisión manual, en vez de interpretarse como un slot cero. Se incorpora regresión de respuesta truncada. Esto **no** implementa todavía la revalidación transaccional necesaria para activar tokens y campañas.

### Iteración 12 — snapshot único para política Ownable/AccessControl

`VerifyERC20Authority` obtiene ChainID, altura confirmada, código, slots proxy y
metadatos ERC20 una sola vez. La verificación `owner()` y el fallback al rol
configurado se ejecutan contra el **mismo bloque confirmado**, sin repetir
`BlockNumber()` ni cambiar el punto de observación entre mecanismos. Las APIs
individuales `VerifyERC20Owner` y `VerifyERC20Role` conservan su comportamiento.
Se agregó una regresión con un RPC simulado cuya altura cambia en cada lectura.
La revalidación transaccional para habilitación de tokens y campañas sigue
pendiente; esta mejora no debe interpretarse como habilitación de ese flujo.

### Iteration 13 — verified activation primitives (not yet HTTP-wired)

The SQLite store now provides `RevalidateAndEnableToken` and
`RevalidateAndEnableCampaign`. Both use an operator-owned `chain.AuthorityReader`,
verify authority at a confirmed block, check on-chain token identity, and
commit activation plus audit in one SQLite transaction. Conditional updates
reject concurrent identity changes. Campaign activation also requires the token
already enabled. The existing generic enable/update methods remain fail-closed.

**Integration boundary:** these methods are store-level primitives, not public
HTTP endpoints. An authenticated, authorized admin service must supply the
trusted RPC, chain ID, confirmation policy and role; no request may supply RPC
or role values. No activation is enabled through existing admin routes yet.
Tests against Go 1.24 and RPC mocks remain required before production use.

### Iteration 14 — activation path regression coverage

Added store-level tests exercising the real SQLite activation transactions with a
mocked trusted chain reader: successful token activation and audit, wrong chain,
RPC outage, ownership transfer, duplicate activation, campaign activation gated
on an enabled token, and a concurrent identity mutation during on-chain reads.
The tests explicitly assert fail-closed behavior and absence of activation audit
for rejected identity changes. These tests have been added but **not executed**
in the available Go 1.23 environment; the module requires Go 1.24. They do not
substitute for authenticated HTTP/admin wiring or integration tests.

### Iteración 15 — Control optimista de revisiones durante la activación

Los métodos SQLite `RevalidateAndEnableToken` y `RevalidateAndEnableCampaign` ahora condicionan el `UPDATE` transaccional a `updated_at` de los registros leídos antes del RPC. Para campañas también se exige la misma revisión del token asociado. Esto evita que una actualización administrativa concurrente (presupuesto, fechas, nombre, configuración operativa o metadatos) se active sobre una verificación realizada para una revisión anterior. Si la revisión cambia, la transacción no habilita el recurso ni emite auditoría de éxito. Se agregaron regresiones con modificaciones durante las llamadas RPC. **Limitación:** el control presupone que todas las escrituras relevantes actualizan `updated_at`; escrituras SQL externas que omitan ese campo no quedan cubiertas. La integración HTTP administrativa y la suite Go 1.24 siguen pendientes.

### Iteration 16 — Administrative activation wiring

Authenticated admin routes `POST /api/v1/admin/tokens/{id}/enable-verified`
and `POST /api/v1/admin/campaigns/{id}/enable-verified` now invoke the
SQLite revalidation/activation transaction via the admin service. The RPC,
chain ID, confirmation depth, and optional role are supplied only by operator
configuration and the runtime chain client, never by the request. No RPC or
non-durable store means fail-closed; the token endpoint also excludes reserved
configuration-backed IDs. Both routes require the existing admin middleware.
The successful transaction already writes durable audit; HTTP logging is
supplementary. The activation RPC is bounded by a 10-second deadline.

**Remaining:** Go 1.24 compilation and full tests, admin endpoint integration
regressions, in-memory/SQLite parity, and comprehensive lifecycle review.

### Iteration 17 — HTTP authorization and fail-closed regressions

Added handler-level regression tests for both `enable-verified` routes. The
suite checks missing and invalid bearer credentials (401), wrong HTTP method
(405), authorized dispatch to the matching activation service, absence of
activation support (503), and trusted RPC / authority failure surfaced as a
conflict (409). Empty token IDs no longer match the verified-activation route.
These tests exercise the HTTP authentication/dispatch boundary with a service
stub; they do **not** prove SQLite/RPC integration or production readiness.
They are not yet executed because the available compiler is Go 1.23.2 and the
module requires Go 1.24.0.

**Deployment decision:** do not apply this cumulative incremental to a
production faucet until Go 1.24 tests and an end-to-end activation lifecycle
have passed. Continue reviewing parity between in-memory and persistent modes.

### Iteration 18 — transactional audit and campaign token-swap guard

- Added rollback regression coverage for token and campaign activation when the
  durable `admin_audit_logs` insert fails. Activation and its audit must commit
  or roll back together.
- Fixed `UpdateCampaign` to inspect **both** the current persisted token and the
  requested replacement token before allowing an enabled campaign update.
  Previously the guard inspected only the replacement token, allowing a
  verified campaign to be redirected to an unverified catalog token through
  the legacy update path without fresh on-chain authority verification.
- Added a regression using a real second catalog token to cover this bypass.
- These regressions require execution with Go 1.24 or later; the available
  runtime is Go 1.23.2, so this iteration is **not test-certified**.

### Iteración 19 — prueba HTTP/SQLite/RPC de extremo a extremo

Se incorporó `internal/httpapi/authority_activation_integration_test.go` con un almacén SQLite real, un RPC simulado y el handler HTTP autenticado. El caso comprueba rechazo ante caída del RPC sin habilitación, rechazo de campaña antes de habilitar su token, activación satisfactoria de ambos recursos y rechazo de activaciones duplicadas. La prueba utiliza el servicio administrativo persistente real, no un stub del servicio de activación. **La prueba está incorporada pero aún no ejecutada:** el entorno de generación tiene Go 1.23.2 y `go.mod` exige Go 1.24. No debe interpretarse como certificación de integración hasta que compile y pase con Go 1.24 o superior.

### Iteración 20 — regresiones de autorización HTTP + SQLite

Se amplió el test de integración HTTP/SQLite/RPC para probar que una activación
rechazada por ChainID incorrecto o transferencia de titularidad no genera una
auditoría de éxito, y que una campaña debe revalidar su propia autoridad incluso
cuando su token ya fue habilitado. Se comprueba una sola auditoría persistente
por activación exitosa y ninguna auditoría adicional por intentos duplicados.
El RPC simulado ahora rechaza selectores inesperados en vez de responder un
`uint256` cero genérico, evitando falsos positivos en las pruebas.

**Pendiente:** ejecutar el test con Go >= 1.24 y completar la paridad del modo
in-memory; no desplegar este acumulativo en producción hasta esa validación.

### Iteration 21: verified activation evidence and campaign lifecycle

- Verified token/campaign activation now rechecks request cancellation and the
  30-second evidence freshness window after obtaining the SQLite transaction,
  rather than trusting only the check before database contention.
- Verified campaign activation rejects an already expired or internally invalid
  schedule before performing RPC calls. Existing campaigns with a future start
  remain eligible for preactivation (claim enforcement still checks start time).
- Added a regression asserting an expired campaign cannot be activated and
  cannot create a successful activation audit entry.
- These changes do **not** certify the whole phase. Go 1.24 test execution and
  full in-memory/SQLite parity remain pending.

### Iteration 22 — campaign schedule commit-time guard

Verified campaign activation now rechecks schedule validity in the same SQLite
`UPDATE` that enables the campaign. The guard rejects expired campaigns and
invalid start/end ordering even if a concurrent or legacy writer changes the
schedule during the RPC verification without updating `updated_at`. The
activation audit remains in the same transaction, and a failed update rolls
back without an activation-success audit. A regression test mutates `ends_at`
during the mocked RPC call while intentionally preserving the revision.

This is a targeted concurrency fix, **not** evidence of complete PhaseX.7
acceptance. Go 1.24 compilation and end-to-end execution remain required.

### Iteración 23 — CAS de estado completo para activaciones

Las activaciones verificadas comparan dentro del `UPDATE` transaccional no solo
`updated_at` e identidad ERC20, sino también los campos operativos observados
antes del RPC (importe, presupuesto diario, origen y metadatos del token; nombre,
segmento, presupuesto, propietario y fechas de campaña). La activación de campaña
vuelve a comparar esos campos del token asociado. Esto rechaza modificaciones
concurrentes que no incrementen `updated_at`, incluidos escritores SQL heredados.
Se agregaron regresiones con cambios directos a SQLite durante la llamada RPC.
La suite Go sigue requiriendo ejecución con Go 1.24 o superior antes de integrar.

### Iteration 24: atomic operator authority-policy snapshots

The SQLite-backed administrative service now protects the trusted authority
configuration (RPC reader, chain ID, confirmation depth, and configured role)
with a read/write mutex. Each verified token/campaign activation captures a
single policy snapshot before making RPC calls; an operator reconfiguration
cannot cause a request to mix the RPC of one policy with the chain ID or role
of another. A concurrent regression test exercises policy replacement and
snapshot reads. The test must still be run with Go >= 1.24, including `-race`.

This does **not** certify PhaseX.7: full Go test execution, runtime parity and
end-to-end deployment acceptance remain outstanding. Do not apply the
cumulative patch to production solely on the basis of this change.

### Iteración 25 — sincronización de IDs reservados

La configuración dinámica de IDs reservados en el servicio administrativo SQLite
ahora se publica bajo un `RWMutex` independiente de la política RPC. Las lecturas
de la lista de IDs inmutables durante las operaciones administrativas usan el
mismo bloqueo. Se agregó una regresión de actualización y lectura concurrentes
para facilitar la verificación con `go test -race`. La activación verificada
continúa limitada al almacenamiento persistente; la implementación in-memory
no debe conceder aprobaciones on-chain sin evidencia y auditoría durables.

**Validación pendiente:** ejecutar la suite con Go 1.24 o superior y `-race`.

### Iteración acumulativa 26 — durabilidad y paridad explícita

- El alta automática verificada en SQLite vuelve a validar cancelación y antigüedad
  de evidencia después de adquirir la transacción y antes del commit. Si se
  cancela la solicitud o vence la evidencia, se revierte el alta, el token y
  la auditoría conjuntamente.
- Se incorpora una regresión que exige cero filas de registro, catálogo y
  auditoría ante cancelación antes de persistir.
- **Paridad deliberadamente limitada:** el backend in-memory conserva el alta
  pendiente y la revisión manual, pero no habilita autoaprobación on-chain ni
  endpoints `enable-verified`, porque no garantiza evidencia/auditoría durable.
  Se incorpora una prueba HTTP explícita del rechazo `503` en ese modo.
- Estas pruebas son código incorporado, **no ejecutado** en el entorno de
  preparación (Go 1.23.2; el módulo requiere Go 1.24.0). Antes de integrar:
  `go test -count=1 ./...` y `go test -race ./cmd/scavium-faucet/internal/...`
  con Go 1.24 o superior.

### Iteración acumulativa 27 — activación de campañas y IDs reservados

La activación administrativa `enable-verified` de campañas ahora consulta la
campaña persistente antes de iniciar la revalidación RPC y rechaza aquellas
cuyo `token_id` colisiona con un identificador reservado por configuración.
La activación verificada de tokens ya rechazaba IDs reservados; esta corrección
extiende esa protección al acceso indirecto mediante campañas. La consulta
requiere un almacén persistente con `GetCampaign` y falla de forma cerrada si
no está disponible. Se agregó una prueba de regresión que verifica que no se
invoca la activación persistente para una campaña asociada a un ID reservado.

**Validación pendiente:** ejecutar `go test -count=1 ./...` y `go test -race ./...`
con Go >= 1.24. La verificación estática y el formato no sustituyen esos tests.

### Iteración 28 — revalidación final antes del commit

Las activaciones verificadas de tokens y campañas vuelven a comprobar el contexto
(cancelación/timeout) y la vigencia de la evidencia **después de escribir la auditoría
pero antes de confirmar la transacción**. Un bloqueo prolongado durante la escritura
de auditoría ya no permite confirmar una autorización caducada; se revierte la
activación junto con su auditoría. Se agregó una prueba de regresión del validador
para evidencia fresca, caducada, futura y contexto cancelado. La prueba integral
Go 1.24 y la validación `-race` siguen pendientes; no habilitar producción aún.

### Iteration 29 — operator policy replacement and in-flight activation

Verified token and campaign activations now retain the authority-policy read lock
through the entire trusted-RPC verification and SQLite activation transaction.
`ConfigureAuthorityActivation` takes the corresponding exclusive lock, so a
policy change or revocation cannot complete while an activation is still using
the preceding configuration. This strengthens the earlier per-request snapshot
(which only prevented torn configuration reads). The maximum activation timeout
remains 10 seconds; policy refresh can wait for an in-flight activation. A
regression test covers both activation paths with a blocking persistent store.

This is a concurrency hardening measure, not evidence of passing the full suite:
Go 1.24+ compilation, integration and race tests must still run before rollout.


### Iteración 30 — confirmaciones mínimas obligatorias

El verificador de autoridad y las activaciones administrativas persistentes rechazan
explícitamente `confirmations == 0`. No se admite el bloque `latest` como evidencia
confirmada, aun si una configuración administrativa inválida llegase al servicio.
Se incorporaron pruebas negativas para el verificador y para activaciones SQLite.
La suite Go sigue requiriendo ejecución con Go 1.24 o superior antes de integrar.

### Iteration 31 — reserved-ID policy pinning during verified activation

The administrative token and campaign activation paths now hold the reserved-ID
policy read lock until the underlying authority verification and SQLite commit
return. Previously the reserved-ID check released its lock before the RPC call;
a concurrent runtime configuration refresh could reserve the token ID during
verification, allowing activation under a stale reservation policy. Runtime
reserved-ID updates now publish the matching in-memory fallback set while
holding the SQLite administrative policy lock. Regression coverage checks that
both activation paths hold the lock until completion. These tests still require
execution with the project's Go 1.24 toolchain; the phase is not certified.

### Iteración 32 — deshabilitación y auditoría atómicas

El servicio administrativo SQLite utiliza `DisableTokenWithAudit` para confirmar en una sola transacción el estado deshabilitado y la auditoría `token_disable`. Si falla la auditoría, la transacción revierte el cambio sin intentar rehabilitar un token verificado mediante el método administrativo ordinario (que exige revalidación on-chain). Se agregó una prueba con trigger SQLite de error para comprobar rollback y éxito posterior. La ejecución de la suite Go sigue pendiente.

### Iteración 33 — deshabilitación transaccional en cascada

Al deshabilitar un token persistente habilitado, SQLite deshabilita en la misma transacción todas las campañas activas asociadas y escribe una auditoría `token_disable` con el número de campañas afectadas. Si falla la auditoría, se revierten token y campañas. Una segunda deshabilitación no produce una auditoría de éxito duplicada. Las campañas no se reactivan automáticamente al volver a habilitar el token; requieren su propia revalidación. Las pruebas de rollback, cascada e idempotencia fueron agregadas pero **no ejecutadas** en este entorno (Go 1.23.2 frente a mínimo 1.24).

### Iteration 34: atomic administrative campaign disable

The persistent administrative service now calls `DisableCampaignWithAudit` when
supported by SQLite. The enabled-to-disabled transition and its `campaign_disable`
audit entry share one transaction; an audit failure rolls back the state change.
Repeated disables do not manufacture successful audit events. Legacy non-SQLite
stores retain their existing fallback behavior. A SQLite trigger-based regression
test covers rollback, success, and duplicate rejection. Execution of the Go
suite remains required before production rollout.

### Iteración 35 — protección de campañas ante escrituras directas

Las escrituras directas `SetFaucetTokenEnabled(false)` y `UpdateFaucetToken` que
intentan deshabilitar un token con campañas habilitadas ahora fallan cerradas
mediante una condición SQL atómica. La operación administrativa
`DisableTokenWithAudit` sigue siendo el camino permitido: deshabilita token y
campañas dependientes con auditoría en una sola transacción. Se agregó una
regresión que cubre ambas rutas directas y la cascada transaccional.

**Validación pendiente:** ejecutar las pruebas Go 1.24+ (incluyendo `-race`)
y revisar la totalidad de los caminos de escritura de catálogo y campañas.

### Auditoría de integración sobre impl22 (13-11-2026)

Se corrigió un error de compilación en `internal/chain/token_authority.go`:
`verifyRoleAt` invocaba `CallContract` usando `response, err =` sin que
ambas variables estuvieran declaradas en el ámbito. Se cambió a declaración
local `response, err :=` para la consulta `hasRole`.

Validación efectuada sobre el ZIP completo `scavium-netgen-phaseX.impl22.zip`:
la extracción e integridad ZIP son correctas; todos los archivos Go del
faucet pasan el análisis sintáctico/formato de `gofmt -e` sin diferencias.
**No equivale a compilar ni aprobar las pruebas**: el entorno de revisión
cuenta con Go 1.23.2 y no tiene en caché las dependencias de Go 1.24.

Antes de considerar PhaseX.7 completa se requiere, en un entorno Go 1.24+
con dependencias disponibles, ejecutar desde la raíz del repositorio:

```bash
go test -count=1 ./...
go test -race -count=1 ./cmd/scavium-faucet/...
```

No se debe usar `go test ./... count=1`: `count=1` se interpreta como
un paquete; el flag correcto lleva guion y se ubica antes de `./...`.
Corregir y repetir cualquier fallo de compilación, tests o carrera antes de
habilitar producción. La certificación funcional sigue pendiente.

## impl23 — HTTP verified-activation dispatch correction

The token dispatcher resolves `POST /api/v1/admin/tokens/{id}/enable-verified`
before requiring `TokenAdminService`. This endpoint requires the independent
`AuthorityActivationService` interface, not token catalog management. Missing
authority support still returns 503; a failed authority revalidation still
returns 409; unsupported methods return 405. Ordinary token list/create/update
and disable operations continue to require `TokenAdminService`. A dedicated
HTTP regression test covers a service with activation capability but no token
catalog capability.

**Acceptance status:** the provided impl23 test output reports successful
Go and race tests outside `internal/httpapi`, with failures in this dispatcher.
The new correction has not been compiled or tested in this review environment
(Go 1.23.2; module requires Go 1.24). Run both suites on Go 1.24+ before
claiming PhaseX.7 closure; integration against an actual trusted RPC endpoint
and final operational acceptance remain unverified.


## impl24 acceptance reconciliation

| Gate | Evidence / disposition |
| --- | --- |
| Repository tests | PASS in developer-provided `go test -count=1 ./...` output for impl24 |
| Faucet race tests | PASS in developer-provided `go test -race -count=1 ./cmd/scavium-faucet/...` output for impl24 |
| Independent local reproduction | Script `scripts/verify-scavium-faucet-phasex7.sh` added; cannot execute here (Go 1.23.2, dependencies unavailable) |
| Real SCAVIUM trusted RPC smoke | NOT VERIFIED: positive owner/role, wrong chain, stale evidence, timeout and transfer scenarios |
| Production-like deployment / rollback | NOT VERIFIED: operator sign-off, opt-in and flag-off rollback exercise |
| EIP-1271, unknown proxies, deployer-based rights | Explicitly unsupported; manual review only |

**Release gate:** leave `SCAVIUM_FAUCET_TOKEN_AUTO_APPROVE=false` until the remaining real-RPC and operational gates are evidenced. Run `bash scripts/verify-scavium-faucet-phasex7.sh` on Go 1.24+ and retain its output.
