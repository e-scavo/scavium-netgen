# SCAVIUM Faucet — Implementación 26
## Contrato funcional consolidado para el corte 6572
### Coordinación con SCAVIUM Wallet Phase 10 impl26

**Estado:** contrato normativo consolidado r2 del mismo corte 6572, incorporando la respuesta de Wallet impl26. Listo para revisión final de concordancia entre proyectos; no implementado ni desplegado. Fecha: 14/12/2026. Base: `scavium-netgen-phaseX.impl26.iter6571.implementado.zip`, SHA256 `58d917571ec5e34556f6b921f1b7f924bfecbee648fdef1c676ba4ff9975290f`. La auditoría estática de Wallet impl25.1 se recibe como evidencia aportada por ese proyecto; no se ha inspeccionado aquí su código Dart.

**Control de revisión:** r2 sustituye a la propuesta de 17 apartados (SHA256 `5d9ba70dc6db8429a2906e1edbd79f2b12a05cd3263c896f98c1fd2df39581c1`). Se conservan el corte 6572 y Phase 10 impl26; r2 es revisión documental, no un incremental de software. Los fixtures de §15 son sintéticos y verificables; no representan respuestas de TESTNET.

## 1. Objetivo y límites

Completar el autoservicio de un ERC-20 aprobado y publicado provisionalmente: campaña en borrador, financiación ERC-20 y gas SCV, conciliación, habilitación explícita del token, habilitación explícita de campaña y posterior reclamo autorizado. Reutilizar la cuenta distribuidora, los ledgers 6562, los verificadores canónicos, la política 6564, la conciliación 6566, la admisión 6567 y recuperación 6568. No crear un segundo ledger ni un nuevo firmante. No convertir publicación, financiación o curaduría en autorización de pago. No iniciar automáticamente ninguna transferencia ni claim.

La aceptación SCPROV1 de 6571 queda cerrada. Sus datos son referencia de compatibilidad, no constantes de código: `tokreg_3207f1a783d9bbc0367e100e1594dcb4`, `sctest-provisional-1`, owner `0x22D35D752A4204CC58E3FA93E944A8cceD35c310`, contrato `0x5bD9C106c62c47c19B61613E03E38AB952ef765e`, red 1987374788, 18 decimales, importe y presupuesto diario `1000000000000000000` cada uno, approved/verified_owner_onchain, listed/provisional, distribución deshabilitada. No se repite registro, reverificación ni despliegue de contrato.

Fuera de alcance: retiros, devoluciones automáticas, patrocinadores, transferFrom, gas de terceros, cambios de identidad/economía de registro, escrow, custodia individual, reestructuración del frontend global y ejecución TESTNET. El corte no concede derechos de administración al owner. Se registra explícitamente como pendiente económico para MAINNET la recuperación/retiro de fondos no utilizados, incluidos depósitos legítimos no acreditables por rotación o bloqueo permanente. No considerar esa limitación resuelta por 6572.

## 2. Contraste con 6571

| Fuente del ZIP | Restricción o capacidad real |
|---|---|
| `internal/store/sqlite/authority_activation.go` | Create/UpdateOwnerCampaign exigen token enabled, incluso borrador; para aprobaciones verificadas no permiten habilitar por CRUD. Enable-verified exige identidad, economía, autoridad y canonicalidad. |
| `internal/admin/owner_business_preflight_iter5791.go`, `internal/admin/admin.go` | Existen preflights y capacidades de owner que también deben adaptarse; no basta con cambiar SQL. |
| `internal/funding/deposit_policy_iter6564.go` | TTL 2 min; can_credit depende de TokenEnabled; revisión vincula identidad y estado. |
| `internal/funding/service.go` | RegisterWithPolicy6564 exige TokenEnabled antes de VerifyDeposit. Read obtiene identidad, cotización, balances y obligaciones compartidas. |
| `internal/store/sqlite/campaign_funding_6562.go` | CreditVerifiedFunding vuelve a comprobar identidad/owner/source/type y unicidad global, pero NO comprueba enabled dentro del escritor. Debe incorporarse el nuevo predicado económico transaccional; no se trata de quitar un guard SQL de enabled inexistente en ese método. |
| `internal/store/sqlite/funding_reconciliation_iter6566.go` | Conciliación de crédito por hash en snapshot autorizado, sin RPC ni dependencia de enabled. |
| `internal/httpapi/handler.go`, `campaign_funding_6562.go`, `owner_catalog_iter6569.go` | Rutas owner existentes; GET individual de campaña no existe en 6571. Listado GET devuelve Campaign con campos Go (ID, TokenID, BudgetWei, Enabled, UpdatedAt, etc.). |
| `internal/domain/owner_catalog_iter6569.go` | DTO CatalogToken6569 (snake_case) y OwnerRegistration6569. No incluir datos owner privados en catálogo público. |
| `migrations/113_owner_campaign_funding_gate_6562.sql`, `115_owner_catalog_6569.sql` | Campaña requerida para wallet ERC-20; publicación y distribución independientes; suspensión/unlisting exige disabled; identidad de publicación inmutable. |
| `internal/store/sqlite/token_disable_authority_iter5048.go`, `extraordinary_token_revocation_iter5343.go`, `internal/httpapi/verified_revocation_iter5352.go` | Disable administrativo ordinario no puede revocar aprobaciones verificadas. Revocación extraordinaria con autorización independiente y nonce; no debilitarla. |
| `internal/httpapi/registration_timing_iter6571.go`, `internal/faucet/registration_reverify_iter6571.go`, `internal/store/sqlite/registration_reverify_iter6571.go` | Patrón temporal y transaccional para nuevas acciones owner: presupuesto acotado, reserva de prueba, auditoría, RPC final, rollback. |

Rutas y DTO históricos documentados en `docs/scavium-faucet/SCAVIUM_Faucet_Impl26_FUNDING_WALLET_API_Corte6562.md`, `...WALLET_IMPL19_API_Corte6564.md`, `...WALLET_CANONICALITY_Corte6565.md`, `...WALLET_RECONCILIATION_Corte6566.md`, `...WALLET_CLAIM_ADMISSION_Corte6567.md`, `...WALLET_CLAIM_RECOVERY_Corte6568.md`, `...WALLET_OWNER_CATALOG_Corte6569.md` y `...WALLET_REGISTRATION_Corte6571.md`. Las rutas de este contrato marcadas NUEVA o EXTENSIÓN no existen todavía en TESTNET.

## 3. Modelo de autorización y estados

Separar registro (`pending/approved/...`), publicación (`published`, `curation_status`), autorización persistida de distribución (`faucet_tokens.enabled`), autorización operativa efectiva, campaña y financiación. Provisional no equivale a suspendido, y curated no equivale a autorizado. `funded`, `solvent` y `affordable_claims` son resultados económicos, no permisos.

Introducir un control duradero de ciclo owner, con identidad inmutable y generación de autorización, sin duplicar saldos. Estado gestionado exclusivamente para ERC-20 `source=wallet_registration` con prueba de aprobación automática verificada, publicación coherente, identidad/economía exactas, sin alias ni registros contradictorios y sin restricciones administrativas. Las aprobaciones por rol solo entran si el rol está expresamente configurado y verificado por el servidor, no por el cliente. No reservar IDs configurados ni contratos ajenos.

Migración aditiva propuesta: no reescribir registros, tokens, publicaciones ni campañas históricas, ni habilitar nada por migración. Admitir como preparación inicial los tokens deshabilitados con procedencia demostrable de publicación automática 6569/6571, auditoría original concordante y sin deshabilitación/revocación administrativa posterior. SCPROV1 debe ser elegible por esta regla general, nunca por excepción hardcodeada. Si el historial es ambiguo, `blocked`; no inferir que todos los disabled pueden reactivarse. Los tokens legacy, SCTEST1 y SCV nativo mantienen su circuito actual; no se les concede automáticamente nueva autorización owner. Nuevos registros posteriores inicializan su control en la misma transacción de aprobación/publicación.

| Estado lógico | Crear/editar borrador | Financiar | Solicitar activación | Distribuir |
|---|---|---|---|---|
| preparation (aprobado, provisional o curated, listado) | Sí | Sí | Sí, con campaña financiada | No |
| enabled | Sí (nuevas campañas en borrador) | Sí | Campaña elegible | Solo campañas habilitadas y admisión vigente |
| owner_disabled | Sí | Sí | Sí, autorización nueva | No |
| admin_hold | No | No | No | No |
| resume_required (hold liberado) | Sí si elegible | Sí si elegible | Sí, prueba y activación nuevas | No hasta nueva activación |
| blocked (suspendido, retirado, identidad/registro inválido o restricción administrativa) | No | No | No | No |
| legacy | Según 6571 | Según 6571 | Según 6571 | Según 6571 |

En cualquier estado el owner conserva las consultas de identidad y ledger que le correspondan, incluida conciliación de un crédito anterior. Un bloqueo no destruye fondos, reservas ni journals. Si existe cambio real de titularidad, no reasignar créditos automáticamente ni mostrar recursos a terceros; resolución administrativa fuera del flujo ordinario.

### 3.1. Control administrativo obligatorio

No reutilizar el significado de `enabled=false` como prueba de permiso de reactivación. Nuevo hold operativo persistente por token o campaña, independiente de revocación del registro y curaduría. Hold tiene prioridad sobre toda ruta de activación (incluidas admin), admisión, selectores y autorización de nuevo envío. No concede a un admin ordinario la facultad de revocar aprobación verificada: conserva los flags de autorización histórica y la ruta extraordinaria existente. El flag efectivo se calcula como autorización persistida + ausencia de hold + generación vigente + coherencia de identidad. El catálogo público conserva publicación/curaduría, pero `distribution_enabled` representa autorización efectiva; el listado distribuible y catálogo de campañas elegibles excluyen los bloqueados. No confundir hold con suspensión de publicación.

Hold de token invalida también las generaciones de activación de sus campañas; hold de campaña afecta solo esa campaña. Release administrativo quita el hold pero deja `resume_required`, sin reactivar nada. Nueva activación explícita de token y luego de campaña (o solo campaña si el hold fue de campaña). No se reutiliza el recibo anterior para levantar una restricción. Revocación extraordinaria, suspensión o cambio de autoridad deben bloquear las nuevas capacidades en la misma transición duradera; liberar hold no levanta suspensión ni revocación. Mantener el requisito 115 de deshabilitar distribución persistida antes de unlisting/suspensión: owner puede deshabilitar voluntariamente, o admin usa el procedimiento extraordinario con aprobación independiente ya existente. El hold bloquea inmediatamente nueva actividad operativa mientras se resuelve ese procedimiento. Curar no quita hold ni concede distribución.

Hold/disable no cancela ni borra reclamos ya aceptados, firmas, pagos o reservas; preservar los caminos de reconciliación de recibos. Definir punto de corte concurrente con las transiciones de admisión, firma y broadcast existentes: impedir nuevas admisiones y nuevas autorizaciones de envío bajo hold; transacciones ya emitidas no se pueden revocar. Trabajo previamente firmado o en vuelo se trata por las reglas seguras de recuperación/quarantena existentes, no mediante reenvío o cancelación automática. No declarar quiescencia si existen trabajos en curso. El alcance se limita a recursos gestionados por 6572; no debilita controles existentes de SCTEST1 ni SCV.

## 4. Convenciones HTTP, firma de intención y versiones

### 4.1. Compatibilidad y representación

Prefijo `/api/v1`; alias `/api/v1/faucet` para rutas wallet, con idéntico contrato y un único namespace de receipts. JSON UTF-8 estricto en managed: objeto único, sin BOM, miembros duplicados/desconocidos, datos sobrantes ni sustitución por null. Limitar body y campos con las reglas históricas más las de este contrato. IDs nuevos `[A-Za-z0-9][A-Za-z0-9_.-]{0,95}`, exactos y sensibles a casing; no normalizar claves. Direcciones EVM válidas no nulas, hashes de 32 bytes, `0x` y hex; comparar por bytes. Cantidades monetarias strings decimales canónicos, rango uint256, no floats. Cadena decimal en string para DTO económicos nuevos, sin alterar los tipos existentes en configuración, DTO históricos ni respuestas legacy.

En los campos nuevos de intención, `request_key` normal managed contiene 1–128 caracteres ASCII, formato `[A-Za-z0-9][A-Za-z0-9._~-]{0,127}`; es opaco, sensible a casing, no secreto. La única excepción es la key reservada `deposit:0x` + 64 hex minúsculas (74 caracteres), un segmento URI inequívoco; no admitir barras, escapes ambiguos, espacios ni doble decodificación. Generar aleatoriamente y persistir antes de emisión. Reservar prefijo `deposit:` para depósitos managed. El scope de unicidad para operaciones managed es **(owner, request_key), transversal a las operaciones**, no una clave por endpoint. Una clave distinta no es un mecanismo para eludir un intento previo de la misma intención.

UTC RFC3339Nano; conservar el texto exacto del CAS emitido por backend, sin convertirlo en fecha de menor precisión en Dart/JavaScript. Versiones `sha256:<64 hex minúsculas>`, opacas al cliente, no son una firma. `resource_version` vincula identidad, autorización, estado, generación, control y versión de recurso; incluir revisiones monotónicas que eviten ABA incluso si se restaura un flag. Las dependencias parent/candidate se verifican también por sus propias versiones. No usar `CatalogToken.updated_at` como CAS de autorización. `expected_updated_at` histórico sigue requerido en PUT managed, además del nuevo CAS. Todos los errores nuevos usan `{"code":"...","message":"...","request_id":"...","details":{}}` (details siempre objeto, vacío si no hay detalles; conservar errores legacy). Cache-Control: no-store para owner, challenges y resultados de mutaciones; TLS, Origin/CORS actuales y redacción de logs obligatorias.

### 4.2. Dos clases de prueba EIP-191, sin EIP-712

**Identidad genérica (histórica).** POST `/wallet/challenge` body `{"address":"0xOWNER"}`, HTTP 201; Wallet firma exactamente el mensaje retornado. GET autenticado usa `owner_address`, `wallet_challenge_id`, `wallet_signature` en query. Las operaciones legacy, registro/reverificación 6571, metadatos, invitaciones, allowlist y admisión existente conservan sus contratos de proof. No cambiar retroactivamente la firma de reclamos. Consultar un recurso owner sigue consumiendo challenge; no equivale a SQLite estrictamente read-only.

**Intención específica 6572 (obligatoria managed).** Decisión D incorporada: las seis mutaciones de ciclo de §6/§8 y la acreditación de depósitos managed de §7 exigen una prueba nueva que vincule la intención completa. Las pruebas genéricas NO las autorizan. La emisión autenticada de intención puede utilizar una proof genérica fresca; la posterior ejecución requiere una segunda firma específica. Es un intercambio adicional deliberado que evita exponer capacidades propias o reservar claves ajenas sin autenticar. Reutilizar el firmador EIP-191 de Wallet para ambos mensajes. No migrar a EIP-712 ni duplicar el motor económico. Las mutaciones no económicas históricas quedan fuera de esta migración; sus guards managed de identidad/hold y sus receipts anteriores siguen obligatorios, sin permitir activación indirecta.

Una firma de intención no firma ni envía una transacción blockchain. El depósito ERC-20/SCV ya enviado se acredita mediante su hash, no mediante una segunda transferencia. Hold/release administrativo sigue autenticado por rol admin, nunca por proof Wallet.

### 4.3. Emisión autenticada (NUEVA)

POST `/api/v1/wallet/intent-challenge` (y alias), `Content-Type: application/json`, sin query. Body exacto:

```json
{
  "owner_address": "<owner>",
  "wallet_challenge_id": "<challenge genérico fresco>",
  "wallet_signature": "<firma EIP-191 genérica>",
  "intent": {
    "protocol": "scavium-faucet-owner-intent/6572",
    "audience": "https://faucet.testnet.scavium.network",
    "chain_id": "1987374788",
    "owner_address": "<owner normalizado>",
    "operation": "token_enable_verified",
    "resource_type": "token",
    "resource_id": "<token_id>",
    "request_key": "<clave original>",
    "token_id": "<token_id>",
    "registration_id": "<registro interno>",
    "token_contract": "<contrato normalizado>",
    "token_type": "erc20",
    "decimals": "18",
    "amount_wei": "1000000000000000000",
    "daily_budget_wei": "1000000000000000000",
    "expected_version": "<versión token>",
    "campaign_id": "<campaña candidata>",
    "expected_campaign_version": "<versión campaña>"
  }
}
```

Los valores entre `<...>` ilustran el formato; los fixtures descargables contienen valores válidos exactos. La identidad y el contenido del intent los propone Wallet como expectativa a verificar, no como evidencia de autoridad. Servidor valida proof genérica, scope, red/audience configurados, identidad/DTO y esquema de operación. No divulga datos ajenos ni realiza RPC de autoridad definitiva en emisión. Obtiene reserva de escritura, vuelve a comprobar elegibilidad, receipt, key y versiones, y crea duraderamente un único intento. Emisión y consumo de proof genérica atómicos; no cambia token, campaña, ledger ni auditoría de negocio. La emisión no constituye activación. Fallo de almacenamiento → 503, nunca respuesta positiva especulativa.

HTTP 201 (todos los campos obligatorios):

```json
{
  "challenge_id": "<wch_int_ + 32 hex>",
  "proof_type": "owner_intent_eip191_6572",
  "intent": { "...": "objeto canónico completo recibido y validado" },
  "request_sha256": "<64 hex>",
  "intent_sha256": "<64 hex>",
  "attempt_generation": "1",
  "previous_generation_fenced": false,
  "nonce": "<64 hex aleatorios>",
  "issued_at": "<RFC3339Nano>",
  "expires_at": "<RFC3339Nano>",
  "message": "<mensaje exacto de §4.6>"
}
```

No devolver valores genéricos reutilizables para ejecutar la intención. `attempt_generation` string decimal positivo creciente por key, sin reutilizar. TTL máximo 120 s; para depósitos `expires_at=min(issued_at+120s,policy.expires_at)`. Nonce CSPRNG 32 bytes, ID CSPRNG 16 bytes, diferentes por emisión. Persistir tipo de prueba, owner, hash exacto, nonce, mensaje (o representación recuperable exacta), ámbito, tiempos, intento y generación. La proof específica solo se presenta en el endpoint de negocio que corresponde a su operación. No crear un segundo endpoint que ejecute un intent arbitrario.

En una emisión de recuperación, **antes de devolver una prueba nueva**, el writer debe cercar el intento anterior conforme §10. Si receipt existente: 409 `operation_already_committed` o `operation_superseded` según estado; consultar receipt. Si activo: 409 `operation_in_flight`, sin proof nueva. Key incompatible: 409 `request_key_conflict`. Si hash de depósito ya acreditado, 409 histórico y conciliar. 400 por esquema inválido, 401 proof inválida, 404 recurso ajeno/inexistente, 409 estado/versión/política, 503 infraestructura. No repetir emisión automáticamente tras timeout; recuperar conforme §10.

### 4.4. Esquema exacto de la intención canónica

`intent` es un objeto plano de **valores string**, no un JSON arbitrario. Todos los campos de su esquema son obligatorios; no null, no extras ni objetos/arrays anidados. Los bool del payload HTTP se representan aquí por `"true"` o `"false"`; los enteros permitidos por el esquema por decimal canónico. Las bases son:

| Campo común | Valor / regla |
|---|---|
| protocol | `scavium-faucet-owner-intent/6572` |
| audience | origen HTTPS configurado y anunciado por el backend; esquema/host ASCII minúsculos, puerto no-default solo si corresponde, sin path/trailing slash/query/fragment/userinfo; no inferir de Host/forwarded |
| chain_id | string decimal positivo de la red efectiva |
| owner_address | 0x + 40 hex minúsculas, igual al owner autenticado |
| operation | enum exacto de la tabla inferior |
| resource_type, resource_id | token o campaign, ID de path (en create, ID del body) |
| request_key | key persistida |
| token_id, registration_id | identidad lógica e interna, exacta |
| token_contract | 0x + 40 hex minúsculas |
| token_type | `erc20` |
| decimals | decimal canónico |
| amount_wei, daily_budget_wei | importes exactos de aprobación |

Campos **adicionales** exactos por `operation`, además de los comunes:

| Operación | resource_type | Campos adicionales |
|---|---|---|
| campaign_create | campaign | name, scope, budget_wei, enabled (=false), starts_at, ends_at, expected_token_version |
| campaign_update | campaign | name, scope, budget_wei, enabled (=false), starts_at, ends_at, expected_updated_at, expected_version, expected_token_version |
| campaign_disable | campaign | expected_version, expected_token_version |
| token_enable_verified | token | expected_version, campaign_id, expected_campaign_version |
| campaign_enable_verified | campaign | expected_version, expected_token_version |
| token_disable | token | expected_version |
| funding_deposit | campaign | asset, tx_hash, origin_policy_id, policy_id, policy_revision, policy_expires_at, erc20_recipient, scv_recipient, min_canonical_confirmations |

Para create/update el ID de campaña HTTP `id` equivale a `resource_id`. El owner, token, contrato, economía, registro y versiones se contrastan con datos del backend. Para habilitar, versión del candidato vincula presupuesto/scope/fechas y versión del token vincula economía aprobada; no confundir cotizaciones live con cantidades prometidas. En funding_deposit la revisión y los IDs de política son el CAS de elegibilidad/identidad; no invalidar arbitrariamente por cambios de presupuesto que no afectan atribución. No incluir importe declarado de depósito: se deriva del recibo real.

Normalización previa y compartida: direcciones/hash por bytes y hex minúsculas con `0x`; versiones `sha256:` minúsculas; decimal `0` o `[1-9][0-9]*`, sin signo ni ceros iniciales; `chain_id` positivo uint256, `decimals` 0..255, `amount_wei` positivo uint256, confirmaciones en rango §7; enum exacto; IDs/key exactos. `name` es texto UTF-8 válido, no vacío, sin controles Unicode C0/C1, sin whitespace inicial/final; se consideran whitespace U+0020, U+00A0, U+1680, U+2000..U+200A, U+2028, U+2029, U+202F, U+205F y U+3000 (los demás whitespace C0/C1 ya están prohibidos). No aplicar NFC/NFD ni cambiar acentos, y rechazar si las validaciones históricas lo reescribirían. Scope `public|invite|allowlist`. Fechas de negocio opcionales representadas por `""` o RFC3339Nano UTC canónico (`Z`, hasta 9 decimales, sin ceros finales, sin segundo intercalar); Wallet convierte una fecha de interfaz antes de persistir la intención, no después de firmar. CAS `expected_updated_at` y `policy_expires_at` se copian exactamente de servidor y deben tener esa forma UTC. Rechazar UTF-8 inválido, surrogate aislado, controles en strings, valores de tipo equivocado y representaciones no canónicas. No recortar ni corregir una intención ya firmada. En payload HTTP managed, las direcciones/hash pueden venir en casing válido y se normalizan al reconstruir intent; montos/fechas/IDs deben respetar las formas acordadas.

### 4.5. Digest verificable independientemente (SCAVIUM-INTENT-LP1)

No usar `json.Marshal`, `JSON.stringify`, orden de mapa, serialización de double, JCS implícito ni `sha3_256` sobre JSON arbitrario. Se fija un formato de bytes simple y no ambiguo que Go/Dart pueden reproducir sin dependencia JSON canónica externa:

1. Validar esquema y formas de §4.4.
2. Prefijo ASCII exacto `SCAVIUM-FAUCET-INTENT-LP1\n` (LF real).
3. Ordenar las claves ASCII por sus bytes ascendentes.
4. Por cada par, anexar **sin separadores adicionales** `len(K):Klen(V):V`, con longitudes decimales ASCII canónicas de los **bytes UTF-8**, no caracteres ni unidades UTF-16. K y V son bytes crudos de clave y valor. Una cadena vacía produce `0:`. No hay terminador final.
5. `intent_sha256=lowerhex(SHA-256(bytes))`, 64 caracteres sin prefijo `sha256:`.

Para las seis operaciones de ciclo, `request_sha256=intent_sha256`. Excluyen los envoltorios HTTP, challenge, firma, nonce, fechas de emisión, generación y Request ID. Una nueva prueba con **misma intención/key/versiones originales** conserva el digest. Cualquier cambio de payload o CAS de ciclo requiere consentimiento distinto y key nueva, solamente tras resolver el intento anterior; no se cambia el request original para “recuperar” un timeout.

Excepción justificada `funding_deposit`: `request_key="deposit:"+tx_hash_normalizado`, estable por hash y reservado. `request_sha256` se calcula con el mismo formato sobre campos comunes + `asset,tx_hash,origin_policy_id` únicamente. `intent_sha256` siempre incluye el esquema completo de funding_deposit, incluidos todos los campos de política actual. Así el mismo hash y su intención económica original pueden recuperarse con una política compatible renovada, sin autorizar un destinatario diferente y sin crear un segundo crédito. Cambiar asset, campaña, owner, contrato, registro o política original es conflicto, no recuperación. El servidor aplica además unicidad global del hash del ledger.

### 4.6. Mensaje exacto y firma EIP-191

Construir las líneas siguientes **en este orden, con LF (0x0a), sin espacios adicionales y sin LF final**, sustituyendo los valores canónicos. No firmar JSON ni únicamente el hash.

```text
SCAVIUM Faucet owner intent v6572
Audience: <audience>
Chain ID: <chain_id>
Owner: <owner_address>
Operation: <operation>
Resource: <resource_type>:<resource_id>
Request key: <request_key>
Request SHA256: <request_sha256>
Intent SHA256: <intent_sha256>
Attempt: <attempt_generation>
Challenge ID: <challenge_id>
Nonce: <nonce>
Issued at: <issued_at>
Expires at: <expires_at>
```

UTF-8 exacto `M`; digest EIP-191 personal message:

```text
keccak256(0x19 || UTF8("Ethereum Signed Message:\n") ||
          ASCII(decimal(len(M))) || M)
```

`len(M)` es número de bytes. Es Keccak-256 de Ethereum, no SHA3-256 NIST. Firma secp256k1 recuperable `0x` + 130 hex (`r[32] || s[32] || v[1]`); v=0/1 o 27/28 normalizado, r/s en rango, low-s obligatorio, dirección recuperada igual al owner. Reusar las bibliotecas auditadas ya presentes en Go/Dart, no escribir criptografía productiva nueva.

Wallet reconstruye bytes de intent y digests, comprueba eco exacto, audiencia/red esperada, tipo, fechas, nonce/ID y mensaje exacto. Presenta resumen legible de la acción, recurso, candidato, importe/presupuesto cuando aplique, versiones y custodia. Solo tras consentimiento explícito firma el mensaje retornado; guarda key, intent, digests, generación y estado local antes de enviar. No mostrar mensajes/firma en logs. Si expiró o el servidor propone valores diferentes, detener; no firmar una corrección silenciosa. Los fixtures incluyen mensaje byte a byte, hashes SHA-256, hash EIP-191 y firma de una clave exclusivamente de prueba.

### 4.7. Ejecución y validación

El payload HTTP de la operación conserva los tres nombres `owner_address`, `wallet_challenge_id`, `wallet_signature`. En managed `wallet_challenge_id` debe ser el ID específico, no el genérico de emisión; `wallet_signature` la firma del mensaje específico. No enviar el objeto intent en la mutación de negocio: el servidor carga el challenge y reconstruye su esquema a partir de método/ruta canónica, body exacto, identidad confiable y versiones almacenadas. Compara los bytes/digests con los autorizados; no confiar en un digest suministrado por cliente ni usar campos guardados sin contrastar el body efectivo. Alias se normaliza al mismo `operation` y resource; no habilita sustitución entre tipos de ruta. Para depósitos reconstruir destinatarios y confirmaciones desde la política duradera validada, nunca desde un importe/recipient libre.

Antes de RPC, validar firma, ámbito, intento vigente y registrar admisión exclusiva del intento bajo reserva de escritura (§10). El preflight no consume la proof específica como si hubiera commit. El commit de negocio, proof consumida, receipt/audit original, estado/generación y terminal committed es atómico. Un intento admitido no puede ejecutarse dos veces aunque no haya consumido proof. Si se aborta, proof anulada/no reutilizable; si hubo resultado incierto, el fence de §10 impide que un worker anterior vuelva a hacer commit después de una nueva autorización. Revalidar expiración, versión, identidad, hold y control de intento dentro del writer; no aceptar solo una verificación anterior en memoria. Una proof genérica presentada a ruta managed, prueba de otra operación/target/key/versiones, replay, expiración o mensaje modificado → 401 `invalid_wallet_intent_proof`, sin negocio. Si el digest es válido pero el estado real cambió: 409, no cambiar silenciosamente el payload. Si storage/RPC no permite decidir: 503.

## 5. Descubrimiento y DTO aditivos

### 5.1. Descubrimiento de versión

EXTENSIÓN GET `/config`: añadir el objeto siguiente solo cuando se anuncie el contrato 6572:

```json
{
  "owner_economic_lifecycle": {
    "version": "6572",
    "enabled": true,
    "intent_proof": "eip191-v1",
    "intent_encoding": "SCAVIUM-INTENT-LP1",
    "operation_recovery": "fenced-v1",
    "managed_deposit_policy": "durable-v1",
    "intent_audience": "https://faucet.testnet.scavium.network"
  }
}
```

Es un campo público aditivo, no concede permisos ni expone identidad owner. `enabled=true` solo si esquema, guardas de admisión/envío, proofs, fencing, policies y adapters están realmente operativos; no anunciar parcialmente. Si falta, es false o algún identificador/audience no concuerda, Wallet no ofrece nuevas mutaciones managed ni intenta fallback con proof genérica. Conserva flujos legacy y lectura/recuperación segura. Audience es el origen de API configurado explícitamente en Faucet y contrastado por Wallet con su endpoint esperado; no aceptar un origen arbitrario retornado por servidor ni derivarlo del header Host. Si el subsistema se deshabilita después de gestionar recursos, las guardas de seguridad managed continúan aplicándose: no convertirlos en legacy ni devolver políticas positivas o permitir activaciones por rutas antiguas.

### 5.2. Listados propios y vistas de financiación

EXTENSIÓN GET `/wallet/tokens` (respuesta `{"tokens":[...]}`), GET `/wallet/campaigns` (`{"campaigns":[...]}`) y GET `/wallet/campaigns/{id}/funding` (Snapshot histórico). Añadir objeto privado `owner_lifecycle` en el elemento propio o snapshot, no en los DTO públicos. Mantener paginación y casing existentes. Los datos se construyen del mismo snapshot autorizado; si la identidad no coincide no devolver datos parciales como válidos. El objeto token definitivo para `mode=managed` (incluye `state=blocked` si la identidad propia sigue siendo comprobable):

```json
{
  "version": "6572",
  "mode": "managed",
  "state": "preparation",
  "resource_version": "sha256:<digest>",
  "registration_id": "<id interno>",
  "chain_id": "1987374788",
  "token_id": "<id lógico>",
  "token_contract": "0xCONTRACT",
  "owner_address": "0xOWNER",
  "token_type": "erc20",
  "decimals": 18,
  "amount_wei": "1000000000000000000",
  "daily_budget_wei": "1000000000000000000",
  "distribution_authorized": false,
  "distribution_enabled": false,
  "administrative_hold": false,
  "requires_reactivation": false,
  "can_create_draft": true,
  "can_request_enable": true,
  "can_request_disable": false,
  "reason": "eligible_for_preparation"
}
```

`can_request_enable` indica permiso preliminar de iniciar la preparación de una activación, no que exista una campaña financiada ni que RPC vaya a aprobarla. `distribution_authorized` es flag persistido; `distribution_enabled` es efectivo. `mode=legacy` no habilita nuevas operaciones; `mode=blocked` o `state=blocked` no autoriza mutaciones nuevas. `reason` código estable: eligible_for_preparation, eligible_for_activation, enabled, owner_disabled, admin_hold, resume_required, publication_suspended, publication_withdrawn, registration_ineligible, authority_conflict, legacy_policy. No divulgar motivos administrativos privados ni datos ajenos.

El objeto campaña definitivo `mode=managed`, también incluido en Funding Snapshot:

```json
{
  "version": "6572",
  "mode": "managed",
  "state": "draft",
  "resource_version": "sha256:<digest campaña>",
  "token_resource_version": "sha256:<digest token>",
  "campaign_id": "<id campaña>",
  "registration_id": "<id interno>",
  "token_id": "<id token>",
  "token_contract": "0xCONTRACT",
  "owner_address": "0xOWNER",
  "chain_id": "1987374788",
  "token_type": "erc20",
  "decimals": 18,
  "per_claim_wei": "1000000000000000000",
  "daily_budget_wei": "1000000000000000000",
  "budget_wei": "1000000000000000000",
  "campaign_authorized": false,
  "campaign_enabled": false,
  "distribution_enabled": false,
  "administrative_hold": false,
  "requires_reactivation": false,
  "can_edit_draft": true,
  "can_fund": true,
  "can_request_enable": false,
  "can_request_disable": false,
  "reason": "token_distribution_disabled"
}
```

Estados campaña: draft, enabled, owner_disabled, admin_hold, resume_required, blocked, legacy. Reasons adicionales: token_distribution_disabled, invalid_schedule, insufficient_funding (si comprobado), campaign_budget_exhausted. Los flags son orientativos, nunca reemplazan validación live ni el snapshot de financiación. `can_fund` refleja elegibilidad de recurso, mientras `deposit_policy.can_credit_*` refleja política obtenida del servicio. Cuando exista conflicto, prevalece la negativa. `distribution_enabled` en el objeto campaña es el estado efectivo del token; `campaign_enabled` es el efectivo de campaña (incluye token, generación y hold). `enabled`/`Enabled` históricos siguen representando flags persistidos. `can_request_disable` puede ser true bajo hold cuando hay autorización persistida que el owner puede detener; no levanta hold. `administrative_hold` en campaña incluye hold heredado del token. Los estados de preparación no implican financiación.

Para legacy, el objeto aditivo exacto es `{"version":"6572","mode":"legacy","state":"legacy","reason":"legacy_policy"}`; ausencia de todos los flags managed equivale a no aplicar el modo nuevo, no a negar las rutas legacy. Para recursos de procedencia ambigua que no pueden clasificarse con seguridad, `{"version":"6572","mode":"blocked","state":"blocked","reason":"registration_ineligible"}` (reason de la lista aplicable), sin capacidades positivas. Un managed conocido pero bloqueado mantiene su objeto completo, flags de mutación negativos salvo la facultad de detener propia cuando proceda. No emitir identidad no comprobable como válida. La recuperación de crédito histórico propio sigue disponible. Ninguna de estas extensiones se agrega al catálogo público ni a `/tokens`.

### 5.3. Fuentes Wallet

Selector de reclamos: exclusivamente `/tokens` y descubrimiento/compatibilidad pública actual. Preparación económica: owner tokens + owner registrations cuando haga falta, owner campaign y Funding Snapshot autenticado. No usar `client.listTokens()` como requisito para financiar; no añadir provisionales a ese listado. Coincidir red, token_id, contract, decimals, owner, campaign_id y registration_id cuando aplique; comparar direcciones por bytes, no casing; validar policy recipients contra el distribuidor autenticado, no hardcodear dirección. Reusar BigInt y journals existentes. `Browse published tokens` sigue usando catálogo público. No confiar en token_id solo ni usar un catálogo ajeno como autorización.

## 6. API de campaña en borrador (EXTENSIÓN)

POST `/wallet/campaigns` existente, 201; PUT `/wallet/campaigns/{id}` existente, 200; GET `/wallet/campaigns` 200. No agregar GET individual de campaña: se usa listado por páginas y se selecciona ID; para economía, GET funding. Managed usa intención específica de §4, no proof genérica. Las rutas legacy mantienen exactamente sus DTO y proof anteriores.

Payload create managed (campos requeridos):

```json
{
  "id": "<campaign_id>",
  "name": "<nombre>",
  "token_id": "<token_id>",
  "scope": "public",
  "budget_wei": "1000000000000000000",
  "enabled": false,
  "starts_at": "",
  "ends_at": "",
  "owner_address": "<owner>",
  "wallet_challenge_id": "<wch_int_...>",
  "wallet_signature": "<firma específica>",
  "request_key": "<unique_key>",
  "expected_token_version": "<versión token>"
}
```

PUT mismo contrato + `expected_updated_at` histórico exacto y `expected_version` de campaña. `expected_token_version` se exige también en PUT. No admitir campos de intención adicionales libres ni cambios de identidad. ID igual a path, owner y token inmutables en modo managed. No repoint de campaña financiada ni migración de ledger. Nombre, scope (public/invite/allowlist), fechas y presupuesto son editables en borrador/deshabilitada, nunca reducir por debajo de lo consumido/reservado ni eludir reglas existentes de cronología y cambio de scope. Presupuesto positivo y suficiente para al menos un importe por claim antes de activar; no exige depositar en el momento de crear borrador. Usar budget string sin decimales, validar límites existentes y `uint256`. `starts_at/ends_at` vacíos o RFC3339Nano UTC válidos; fin futuro, intervalo consistente. Scope/ventanas e invitaciones/allowlist conservan sus controles. Si `campaign_authorized=true` (aunque la generación esté invalidada y la campaña efectiva esté detenida), deshabilitarla explícitamente antes de editar el modo managed; no cambiar su snapshot de payout en caliente. Preservar el tratamiento de trabajos pendientes y las reservas.

El writer, no solo el handler, autoriza borrador si el predicado gestionado de §3 y owner/identidad coinciden, aunque token esté disabled. `enabled=true` en CRUD managed → 409 `verified_activation_required`, sin aceptar la intención ni activar; usar endpoint separado. Si se desconoce modo, fail closed para managed, no fallback genérico. Preservar protección concurrente del presupuesto y validaciones legacy.

Respuesta create/update: `domain.Campaign` actual con casing Go exacto (`ID`, `Name`, `TokenID`, `Scope`, `BudgetWei`, `Enabled`, `StartsAt`, `EndsAt`, `OwnerAddress`, `CreatedAt`, `UpdatedAt`) + `owner_lifecycle` completo de §5 + `operation_receipt` completo de §8.4 sin el `owner_lifecycle` anidado (evitar duplicación). `BudgetWei` histórico sigue siendo JSON number de big.Int; el importe exacto managed se obtiene exclusivamente del string `owner_lifecycle.budget_wei`. `StartsAt`/`EndsAt` conservan null si no definidos; no cambiar tipo ni casing. GET listado conserva los campos y añade solo `owner_lifecycle`, sin receipt. En modo legacy no exigir nuevos CAS ni receipt.

POST `/wallet/campaigns/{id}/disable` existente: managed body `owner_address`, `wallet_challenge_id` específico, `wallet_signature`, `request_key`, `expected_version`, `expected_token_version`. **No** introducir `expected_updated_at` en esta ruta (6571 lo rechaza); los dos CAS nuevos son solo managed. HTTP 200 `{"status":"disabled","id":"<id>","owner_lifecycle":{...},"operation_receipt":{...}}`, objetos completos definidos arriba. Legacy conserva `{"status":"disabled","id":"..."}` y proof actual. Deshabilitación voluntaria invalida generación de campaña; permite detener autorización propia incluso bajo hold, nunca levantarlo, reasignar fondos ni borrar reservas. Ya deshabilitada sin autorización persistida: 409 salvo recuperación por receipt. No requiere autoridad RPC positiva para detener. Incluir receipt y auditoría en la recuperación de §10.

Los nuevos CAS y proofs no reemplazan las condiciones históricas de titularidad y presupuesto. No exigir financiar todo el presupuesto para el nuevo endpoint enable-verified (ver §9); conservar el preflight legacy de activación 6562 para PUT histórico. CRUD managed no usa ese PUT para activar.

## 7. Financiación y política de depósitos (EXTENSIÓN SIN NUEVAS RUTAS DE CRÉDITO)

GET `/wallet/campaigns/{id}/funding` → HTTP 200 Snapshot 6562/6564 con `owner_lifecycle` aditivo. Se mantienen los campos históricos: `budget_wei`, `per_claim_wei`, `token_credited_wei`, `token_spent_wei`, `token_pending_wei`, `token_available_wei`, `gas_credited_wei`, `gas_spent_wei`, `gas_pending_wei`, `gas_available_wei`, `claims_confirmed`, `claims_pending`, `latest_deposit_at` (opcional), `solvent`, `distributor_token_balance_wei`, `distributor_native_balance_wei`, `current_gas_price_wei`, `next_claim_gas_ceiling_wei` (estos cuatro omisibles según DTO histórico), `affordable_claims` (string decimal), `enabled`, `status`, `deposit_policy` (opcional histórico), `campaign_id`, `token_id`. Los contadores son números históricos; todos los importes y `affordable_claims` son strings. `enabled` es flag persistido; `owner_lifecycle.campaign_enabled` indica efectivo. Los balances distribuidor son globales, no saldo del owner. No inventar 0 si falla RPC; `503` si snapshot live no disponible. El estado funded puede aparecer con token/campaña disabled. En 200 managed con identidad confiable se incluye el objeto `owner_lifecycle` completo; una política positiva es posible solo si ambas lecturas y guardas son válidas.

### 7.1. Política managed duradera, extensión aditiva de 6564

Se conserva DTO 6564 y TTL 2 min; se añade un identificador de política emitida y su fecha únicamente si hay autorización positiva managed:

```json
{
  "chain_id": "1987374788",
  "campaign_id": "<campaign_id>",
  "token_id": "<token_id>",
  "token_contract": "<contrato>",
  "erc20_recipient": "<distribuidor efectivo>",
  "scv_recipient": "<distribuidor efectivo>",
  "min_canonical_confirmations": 1,
  "can_credit_erc20": true,
  "can_credit_scv": true,
  "direct_transfers_only": true,
  "revision": "sha256:<digest>",
  "expires_at": "<RFC3339Nano>",
  "policy_id": "<pol_ + 32 hex>",
  "issued_at": "<RFC3339Nano>"
}
```

El 1 es ejemplo, no valor fijado. Las confirmaciones se obtienen del servidor; conservar uint64 JSON number histórico, managed exige positivo y representable exactamente por cliente (máx 2^53−1). `revision` managed de dominio nuevo vincula red, campaign, token, owner, contrato, identidad de registro, distribuidor, confirmaciones, elegibilidad y generación/control. No invalidar por fluctuación de saldo, metadato cosmético o presupuesto que no cambia identidad/atribución. Cambios de destinatario, identidad, permisos o generación relevante invalidan revisión. Su cálculo es interno y opaco a Wallet; no usar la revisión como credencial ni confiar en una expiración suministrada por cliente.

**Justificación de la extensión:** en 6564 la expiración retornada no es una credencial firmada y la revisión por sí sola no acredita qué instrucciones había emitido el backend antes de una transferencia. Para recuperación con hold/rotación exigimos una referencia duradera, no solo el journal del cliente. El nuevo registro de política es evidencia de autorización, no un segundo ledger ni un crédito. `policy_id` aleatorio CSPRNG 16 bytes, único; persistir append-only owner, identidad/economía de registro, campaña, red, contrato, ambos destinatarios, flags, confirmaciones, revisión, control/generación y tiempos emitidos. No eliminar mientras pueda existir depósito no conciliado; definir conservación/backup de evidencia como requisito del corte. No incluir claves ni firmas. No fabricar registros retroactivos para políticas legacy.

La consulta autenticada live conserva su proof genérica. Tras obtener snapshot y RPC, adquirir reserva SQLite, verificar identidad, elegibilidad y revisión todavía vigentes y persistir la política positiva antes de retornarla. Si cambió concurrentemente, devolver negativa coherente o 409/503, no autorización obsoleta. Ninguna transferencia ni crédito ocurre en GET; la emisión duradera de una política sí agrega evidencia, además del consumo del challenge. El backend debe recuperar la fila por ID al acreditar. `expires_at=issued_at+120s`, hora servidor. Política negativa managed: ambos `can_credit_*` false, sin `policy_id`/`issued_at` (los demás campos 6564 se preservan si identidad confiable); jamás puede utilizarse para transferir. Política vencida: sigue siendo evidencia histórica, no autorización corriente. Wallet no interpreta política negativa/ausente como permiso. Si la identidad no es comprobable, no emitir instrucciones válidas; 503 cuando live no disponible. Legacy mantiene exactamente 6564, sin IDs nuevos obligatorios.

### 7.2. Acreditación managed de un hash existente

POST `/wallet/campaigns/{id}/funding/deposits` → 201 Snapshot; se conservan los campos 6562/6564 y se añaden tres campos solo managed:

```json
{
  "owner_address": "<owner>",
  "wallet_challenge_id": "<wch_int_...>",
  "wallet_signature": "<firma específica>",
  "asset": "erc20",
  "tx_hash": "<hash>",
  "policy_revision": "sha256:<revisión actual>",
  "policy_expires_at": "<expiración actual>",
  "origin_policy_id": "<policy_id guardado antes de transferir>",
  "policy_id": "<policy_id actual>",
  "request_key": "deposit:<tx_hash normalizado>"
}
```

`asset=erc20|scv`. Primera acreditación puede usar la misma política como origin y current si todavía vigente. Ambos IDs, revisión, expiración y request_key son obligatorios managed; en legacy se mantiene el DTO histórico con revisión/expiración opcionales juntas y proof genérica. El servidor obtiene ambas políticas de su evidencia duradera; `policy_revision` y `policy_expires_at` deben coincidir exactamente con la actual. Origen debe corresponder al mismo owner/campaña/token/contrato/red/registro y haber autorizado el asset, con destinatarios exactos. La política actual debe estar positiva, vigente y coincidir con identidad y generación live; la origin no necesita seguir vigente. El esquema de firma §4.4 incluye los destinatarios y confirmaciones de la política actual, reconstruidos por servidor. La identidad histórica no puede sustituirse por datos indicados por el cliente.

No aceptar importe del cliente. Mantener transferencia directa desde owner, red, recibo exitoso, profundidad configurada, hash/bloque canónico, repetición de evidencia y evento ERC-20 Transfer correcto/único, o transferencia nativa directa SCV. No aceptar terceros ni acreditar gas de la transferencia del owner como si fuera depósito SCV. Exigir como mínimo la mayor profundidad de las políticas origin/actual y la configuración efectiva (sin rebajar controles existentes). Unicidad global del tx_hash, incluso variantes de casing, contra todos los owners/campañas/assets. Incorporar en la transacción de CreditVerifiedFunding el predicado de elegibilidad, snapshot de contrato/owner/distribuidor/red, política actual y generación de intento; revalidar evidencia y canonicalidad al límite de commit con presupuesto acotado. Challenge específico, crédito, auditoría/recibo económico, referencia a políticas e intento terminal atómicos; sin segundo ledger. No introducir crédito especulativo ni auto-activar.

HTTP 201 conserva Snapshot histórico. Si hay snapshot live tras commit, devolver DTO normal con `owner_lifecycle` y política solo si elegible en ese momento. Si falla lectura posterior, conservar 201 con `status="credited_chain_snapshot_pending"`, `solvent=false`, `affordable_claims="0"`, `campaign_id` y `token_id`; puede devolver los importes del snapshot durable o los strings vacíos históricos si ese snapshot tampoco estuvo disponible. No inventar balances cero, política positiva ni capacidades live. `owner_lifecycle` puede omitirse únicamente en ese resultado postcommit si no existe vista confiable. Wallet concilia por hash. No interpretar ausencia de DTO nuevo en 201 pendiente como fallo del crédito ni reenviar la transferencia.

### 7.3. Recuperar un mismo depósito: política expirada, hold o rotación

Wallet antes de transferir: obtener política fresca; verificar identidad owner/campaña/contrato, red, saldo, destinatario y cotización; informar claramente que es **custodia compartida sin retiro owner**; obtener consentimiento expreso; persistir journal previo (incluye política origin completa), enviar una sola vez; preservar hash incluso si HTTP falla. Una política expirada/negativa no permite iniciar un nuevo broadcast. No inferir el instante exacto del broadcast a partir del timestamp de inclusión del bloque. La política origin es evidencia de instrucciones emitidas, no prueba autónoma de cuándo salió la transacción.

Recuperación sin retransmitir:

| Situación | Procedimiento |
|---|---|
| Crédito ya persistido | GET conciliación 6566, recuperar journal; no nueva acreditación |
| Confirmación pendiente | conservar hash y esperar profundidad; nueva consulta antes de pedir autorización |
| Política origin vencida, identidad/recipient compatibles | obtener política positiva nueva; mantener origin_policy_id, asset, hash, owner, campaña y key; nueva intención específica que vincule policy_id/revisión/expiración actual; revalidación completa |
| Hold activo o suspensión/revocación | 409 `owner_lifecycle_blocked`; conservar hash y evidencia; conciliación de crédito anterior sigue accesible. No acreditar, liberar hold ni retransmitir |
| Release legítimo y nueva política compatible | nueva acreditación del mismo hash con evidencia origin, sin repetir transferencia; las generaciones previas no se reutilizan |
| Destinatario distinto tras rotación | 409 `funding_policy_recipient_changed`; aunque la nueva dirección esté habilitada, no atribuir automáticamente al ledger fondos que llegaron a un custodio distinto |
| Identidad, owner, contrato, red o campaña discordante | 409 `funding_deposit_attribution_conflict` o 422 `funding_deposit_invalid`, según conflicto persistido/evidencia; detener |
| Política origin no disponible | 409 `funding_origin_policy_unavailable`; conservar journal y abrir resolución supervisada, no inventar ID |

Compatibilidad exige igualdad de red, owner, campaign_id, token_id, contrato, registro, token_type/decimals/economía aprobada y ambos recipients; la transacción se verifica contra destinatario correspondiente al asset y el distribuidor efectivo actual. No exigir idéntica revision si cambió legítimamente la generación de hold o fecha de emisión. La renovación de política actual es la **única excepción** al payload inmutable de recuperación, conforme §4.5: nuevo `intent_sha256`, mismo `request_sha256` y key. Debe resolver/cercar el intento anterior antes de emitir nueva prueba. Si hay hash acreditado, la conciliación termina el flujo, aunque el estado actual tenga hold/rotación. Ninguna conciliación produce un crédito nuevo.

**Evidencia local mínima a conservar** (protegida, sin claves privadas ni firmas en logs): owner y cuenta/red, campaña/token/registro, parámetros de identidad, asset, policy origin completa y las políticas siguientes, destino y monto exacto autorizado, datos de cotización, consentimiento y fecha local, hash y, si Wallet lo tiene, nonce/tx raw de forma segura, recibo/bloque/confirmaciones observadas, Request IDs y códigos HTTP, estados del journal, key/digests/intención/generaciones. No incluir secretos ni usar un journal local como prueba única de autorización. No truncar strings de importes o RFC3339Nano.

### 7.4. Resolución supervisada de fondos legítimos no acreditados

El operador no debe resolver un incidente con UPDATE/INSERT manual en SQLite, crédito administrativo arbitrario, sustitución de propietario/campaña, desactivación de seguridad, transferencia automática adicional ni levantamiento implícito de hold.

1. Abrir caso único por chain_id y tx_hash, preservar journal y registro de política origin, evidencia de custodio histórico, recibo canónico, Transfer/valor y origen owner. Comprobar unicidad global y ausencia de crédito mediante lectura autorizada; si ya existe, recuperar, no mover fondos.
2. Diagnosticar por separado la validez on-chain y la elegibilidad actual. Conservar evidencia de hold/rotación y razón administrativa sin divulgarla en catálogo. No tratar un timeout o `not_credited` como permiso de reenvío. Si prueba insuficiente, caso pendiente.
3. Revisión por operador autorizado y control independiente documentado cuando exista restricción extraordinaria/cambio de custodia. Si el mismo destinatario sigue siendo el custodio efectivo y una autoridad legítima libera el bloqueo por su procedimiento normal, obtener una política compatible y seguir §7.3 con nueva autorización owner.
4. Si el custodio cambió permanentemente, registro revocado/owner distinto o la política no puede restablecerse legítimamente, mantener caso **unresolved**. 6572 no ofrece una ruta alternativa de crédito, reasignación o devolución. Solo podrá resolverse mediante procedimiento futuro auditado de recuperación/traslado/devolución, con autorización explícita y conciliación de custodia, no incluido ni autorizado por este corte.

Documentar y notificar al propietario el estado; no afirmar que los fondos se recuperaron hasta contar con evidencia. Retiros, devoluciones y resolución de custodia permanente quedan pendientes de diseño e implementación antes de considerar completo el circuito económico para MAINNET.

### 7.5. Conciliación sin cambios

GET `/wallet/campaigns/{id}/funding/deposits/{tx_hash}?asset=erc20&owner_address=...&wallet_challenge_id=...&wallet_signature=...` → 200 `DepositReconciliation6566` (`chain_id`, `campaign_id`, `token_id`, `owner_address`, `asset`, `tx_hash`, `status`, `credited_amount_wei`). `status=credited|not_credited`, importe exacto o `"0"` respectivamente. Consulta snapshot SQLite, no RPC, no crédito ni transferencia; proof genérica se consume. Reutilizar incluso en hold/disabled para owner autorizado, sin divulgar conflictos ajenos. Errores 400 invalid_funding_reconciliation, 401 invalid_wallet_proof, 404 campaign_not_found, 409 funding_deposit_attribution_conflict, 503 campaign_funding_unavailable.

`not_credited` no demuestra que la transacción no exista ni que no haya acreditación en vuelo. Para managed, consultar también GET operations con la key reservada `deposit:<hash>` para conocer el intento; este endpoint no sustituye el ledger 6566. La emisión autenticada de §4.3 realiza el fence definitivo. Nunca repetir una transferencia on-chain para resolver una acreditación HTTP.

## 8. Activación owner verificada (RUTAS NUEVAS)

Mantener dos autorizaciones explícitas con intent challenges independientes (§4); token habilitado no habilita automáticamente campaña. Antes de habilitar token debe existir al menos una campaña candidata propia deshabilitada, elegible y financiada para al menos un claim. No exigir depósito de todo el presupuesto. No exigir curaduría administrativa positiva; provisional listado es válido. No relajar autoapprove/autoridad ni política de distribución: control de ciclo debe estar habilitado por servidor. Si una aprobación por rol es válida, mismo mecanismo configurado y comprobado nuevamente. No permitir activación por simplemente cambiar `enabled` en PUT, ni mediante endpoint de metadata.

### 8.1. POST `/wallet/tokens/{token_id}/enable-verified`

```json
{
  "owner_address": "0xOWNER",
  "wallet_challenge_id": "<wch_int_...>",
  "wallet_signature": "<firma específica>",
  "request_key": "<unique_key>",
  "expected_version": "sha256:<token version>",
  "campaign_id": "<candidate_id>",
  "expected_campaign_version": "sha256:<candidate version>"
}
```

Precondiciones: token managed, publicado y no suspendido/hold, mismo registro aprobado, autorización on-chain vigente, contrato y metadatos exactos, economía igual al registro, campaña candidata disabled efectiva, misma identidad, sin hold, scope/ventana/presupuesto válidos, saldo atribuido y solvencia live para al menos un claim según §9. Activación atómica de token/generación y audit/receipt/proof; NO cambiar campaña, curaduría, fondos ni registros originales. Si token ya habilitado efectivamente y no es recuperación del mismo key, 409 `resource_state_conflict`.

### 8.2. POST `/wallet/campaigns/{campaign_id}/enable-verified`

```json
{
  "owner_address": "0xOWNER",
  "wallet_challenge_id": "<wch_int_...>",
  "wallet_signature": "<firma específica>",
  "request_key": "<unique_key>",
  "expected_version": "sha256:<campaign version>",
  "expected_token_version": "sha256:<token version>"
}
```

Token efectivamente habilitado, campaña own managed deshabilitada, versión y autorización token actuales, nueva proof específica y nueva revalidación de autoridad, misma financiación/solvencia. No permitir activar campaña de un token con hold, ni antes de activar token. Permitir ventana futura válida; la admisión sigue cerrada hasta starts_at. Para invite/allowlist, preservar reglas y requerir que exista forma válida de acceso antes del reclamo (sin confundir con financiación). Fin vencido, presupuesto inválido, insolvencia o falta de fondos → 409, sin activar. Activación no reserva un claim, ni acredita ni realiza transferencias.

### 8.3. POST `/wallet/tokens/{token_id}/disable` (NUEVA)

Body `owner_address`, `wallet_challenge_id` específico, `wallet_signature` específica, `request_key`, `expected_version`. Deshabilitación voluntaria, solo owner registrado y autenticado, no necesita prueba positiva de autoridad on-chain para detener su propia distribución; no concede nuevas facultades. CAS, auditoría, cascada de campañas dependientes, invalidación de generaciones y política, protección de pagos pendientes. No revocar aprobación ni curar/ocultar token. Permitir que owner detenga incluso si hay hold, sin liberarlo. Ya deshabilitado: 409 salvo recuperación por mismo key. Rutas administrativas ordinaria/extraordinaria conservan sus reglas; esta ruta no se puede invocar con credenciales admin en sustitución de proof owner. 


### 8.4. Respuesta uniforme de nuevas acciones, HTTP 200

```json
{
  "request_key": "<unique_key>",
  "operation": "token_enable_verified",
  "resource_type": "token",
  "resource_id": "<token_id>",
  "status": "committed",
  "applied": true,
  "replayed": false,
  "resource_version": "sha256:<new version>",
  "audit_id": "<decimal id>",
  "committed_at": "<RFC3339Nano>",
  "request_sha256": "<64 hex>",
  "intent_sha256": "<64 hex>",
  "attempt_generation": "1",
  "owner_lifecycle": { "version": "6572", "mode": "managed", "state": "enabled", "resource_version": "sha256:<new version>" }
}
```

En respuesta real `owner_lifecycle` es el objeto completo del recurso de §5, no el extracto mostrado. `operation=token_enable_verified|campaign_enable_verified|token_disable`. En create/update/disable campaña, esos mismos campos excepto `owner_lifecycle` se devuelven en `operation_receipt` (operation=campaign_create|campaign_update|campaign_disable), junto al DTO histórico de §6. `audit_id` y generación son strings. `resource_version` es versión original resultante del commit, no un hash que calcule Wallet.

Para managed, se cierra la opción de replay mutante 200 que figuraba como posibilidad en la propuesta anterior: `applied=true,replayed=false` identifica el commit original; recuperación de commit se hace **por GET** (§10), no emitiendo otra firma sobre operación ya comprometida. Proof consumida/replay → 401; una nueva emisión con key ya comprometida → 409 `operation_already_committed` o `operation_superseded`; no modificar el recurso. No cambiar semántica legacy. No prometer que el cliente recibió un 200 porque la escritura fue exitosa; reconciliar si hay incertidumbre. No incluir firma, raw SQL, datos secretos o información ajena.

## 9. Prerrequisitos económicos y atomicidad

TokenDisponible=max(0, acreditado−gastado−reservado); GasDisponible igual. Presupuesto lógico restante = presupuesto campaña−gastado−reservado (no menor que 0). Debe cubrir >=1 importe per claim, gas disponible >= next_claim_gas_ceiling_wei y ERC-20 disponible >= per claim. `solvent=true` con saldo real global SCV >= obligaciones protegidas de gas y saldo real del contrato >= obligaciones protegidas de ese contrato. `affordable_claims>=1` según 6562. Presupuesto diario del token debe admitir al menos un importe según sus reglas (si 0 significa sin límite en una política existente, conservar semántica); disponibilidad diaria efectiva, cooldown y demás restricciones siguen en admisión. Mantener reserva 3×100000×precio gas, liquidación real gasUsed×effectiveGasPrice, protección de terceros y límites. No modificar presupuesto de registro ni mover fondos entre campañas.

Preflight read-only de prueba/identidad y autoridad RPC fuera de writer, luego adquisición de reserva de escritura antes de leer snapshots definitivos (evitar read-to-write SQLITE_BUSY), comprobación final de proof/caducidad, versiones, owner, publicación, registros, controles, créditos/reservas y presupuesto. Comparar obligaciones con evidencia de saldos live reciente y vinculada al snapshot, revalidar canonicalidad/altura y consistencia antes de commit, con presupuesto acotado; si no cabe en tiempo abortar, no aprobar con evidencia incompleta. Reutilizar verificadores de 6571 y activación 6571, no llamar a un método administrativo que abra una transacción independiente ni confiar en un booleano de preflight. Una sola transacción de negocio para flags, cascadas, receipt, audit, proof específica y control/terminal del intento. Previamente debe existir admisión exclusiva de §10; su fence se comprueba dentro del mismo writer. En depósito, incluir identidad/policy origin y actual y unicidad global del hash, no un segundo saldo. Si cambios concurrentes, bloqueo, RPC, trigger, disco o cancelación: rollback. Lectura de saldos es una observación, no inmoviliza fondos on-chain; admission y sender vuelven a verificar solvencia y reservas. Fail closed ante adapter faltante o distinto Store. No relajar canonicalidad ni autoapprove, no ampliar global busy_timeout, no bajar FULL ni modificar WAL por rendimiento.

## 10. Recuperación, idempotencia y cercado de intentos (NUEVA LECTURA)

### 10.1. Contrato de lectura

GET `/wallet/operations/{request_key}` (y alias) + proof **genérica** query habitual. Ámbito (owner, key), lectura consistente de intento, receipt, audit original y estado actual; sin RPC ni acción de negocio. Únicamente cubre las seis operaciones de ciclo managed y el estado de intento de acreditación managed (§7); no prometer recuperación universal de 6571. Metadatos, invitaciones y allowlist mantienen sus receipts anteriores; créditos se comprueban siempre por hash con 6566 y reclamos con 6568. No introducir un segundo ledger; el intento económico referencia el crédito original y su evidencia.

HTTP 200 para receipt de ciclo propio existente, ejemplo:

```json
{
  "request_key": "<key>",
  "status": "committed",
  "operation": "campaign_create",
  "resource_type": "campaign",
  "resource_id": "<id>",
  "request_sha256": "<64 hex>",
  "intent_sha256": "<64 hex>",
  "attempt_generation": "1",
  "result_version": "sha256:<version original>",
  "audit_id": "<decimal id>",
  "committed_at": "<RFC3339Nano>",
  "current_matches": true,
  "current_version": "sha256:<version actual>"
}
```

`status=committed|superseded`. Superseded significa hubo commit original pero estado/generación actual ya no coincide; no restaurar ni declarar activación vigente. `current_matches=false` en superseded, `current_version` omitido si ya no existe o no es accesible; no filtrar estado de otro owner. El receipt original y sus hashes nunca se sustituyen por valores del estado actual. Si registro/recibo/auditoría no permiten una lectura íntegra, 503, no inferir ausencia ni emitir un receipt sintético por igualdad de flags.

Para la key reservada de un depósito managed, `status=committed` proyecta **el crédito durable original** y el intento que lo originó, con este esquema distinto y exacto:

```json
{
  "request_key": "deposit:<hash normalizado>",
  "status": "committed",
  "operation": "funding_deposit",
  "resource_type": "campaign",
  "resource_id": "<id>",
  "request_sha256": "<64 hex>",
  "intent_sha256": "<64 hex>",
  "attempt_generation": "1",
  "committed_at": "<RFC3339Nano>",
  "asset": "erc20",
  "tx_hash": "<hash normalizado>",
  "credited_amount_wei": "<importe exacto>",
  "reconciliation_required": true
}
```

Sin `result_version/current_matches` ni estado superseded para un crédito inmutable; hold/rotación posterior no anula el crédito. Verificarlo siempre mediante 6566. Si un crédito propio anterior al corte no tiene intento managed, GET operations no inventa receipt nuevo; devuelve 409 `funding_deposit_already_credited` cuando puede establecerlo con seguridad para ese owner, y Wallet usa 6566. Un crédito ajeno no debe divulgarse. No introducir un segundo crédito ni una auditoría de acreditación por esta lectura.

HTTP 200 sin receipt propio en snapshot íntegro, con intento conocido:

```json
{
  "request_key": "<key>",
  "status": "not_committed",
  "operation": "token_enable_verified",
  "resource_type": "token",
  "resource_id": "<id>",
  "request_sha256": "<64 hex>",
  "intent_sha256": "<64 hex>",
  "attempt_generation": "1",
  "execution_state": "in_flight",
  "deadline_at": "<RFC3339Nano>",
  "retry_eligible": false
}
```

Sin intento propio, devolver exactamente `{"request_key":"<key>","status":"not_committed","execution_state":"never_issued","retry_eligible":true}`. Key ajena indistinguible de ausencia propia. Ningún `not_committed` demuestra ausencia definitiva ni que una solicitud anterior no pueda hacer commit después. `retry_eligible` significa que puede **solicitarse** una emisión de recuperación bajo fence, no que sea seguro reenviar POST ni que el servidor garantice nueva autorización. Si no puede determinarse un estado coherente, responder 503 `owner_lifecycle_unavailable`, no `retry_eligible=true`.

| execution_state | Significado | retry_eligible |
|---|---|---|
| never_issued | No hay intento propio durable en el snapshot | true |
| issued | Challenge específico emitido todavía vigente, puede existir un POST retrasado | false |
| in_flight | Intento admitido y no terminal, plazo vigente | false |
| aborted | Intento terminal sin commit de negocio, proof anulada | true |
| expired | Intento no terminal fuera de su deadline, todavía requiere fence de escritura | true |

`deadline_at` es expiración del challenge para issued; para in_flight, `min(expires_at, admitted_at+25s)`; para aborted/expired, el deadline original correspondiente. Usar hora UTC del servidor, no el reloj cliente. Una respuesta 503 o una desconexión no demuestra aborto. No ofrecer firma de sustitución mientras `retry_eligible=false`.

### 10.2. Protocolo duradero de admisión y fence

Mantener control de intento separado del ledger y del receipt de negocio, con historial de generaciones, `request_sha256` inmutable por key, `intent_sha256` de cada autorización, challenge ID y deadline, estado issued/running/aborted/committed/fenced. `fenced` de generación antigua nunca es candidato a ejecutar; GET muestra la generación corriente. Debe ser compartido por todas las instancias del mismo store y sobrevivir reinicio, no depender de map en RAM, de un PID, de un sleep de Wallet o de asumir que el socket fue cerrado. Proteger invariantes mediante restricciones/índices, transacciones y guardas; conservar referencia al audit/receipt original.

- **Emisión (§4.3):** después de autenticar proof genérica, adquirir reserva SQLite antes de leer receipt/intento definitivo. Si key ya tiene receipt, devolver conflicto de recuperación; si digest lógico distinto, `request_key_conflict`. Si intento previo sigue issued/running dentro de plazo, `operation_in_flight`. Si no existe, emitir generación 1. Si está aborted o vencido, volver a comprobar receipt y ledger en el writer y **cercar/anular duraderamente generación anterior**, incrementar generación, emitir nueva prueba y consumir proof genérica en la misma transacción. `previous_generation_fenced=true` en esa respuesta; no emitir proof nueva si el fence no pudo persistirse. Conservar generación y payload original, excepto renovación de política expresamente permitida en §4.5/§7.3.
- **Admisión de ejecución:** comprobar firma específica, ámbito y bytes antes de RPC costoso. Bajo writer, verificar que intento sigue issued y actual, challenge vigente, sin receipt ni conflicto, y marcar running una sola vez con deadline. No consumir todavía la proof como negocio comprometido; queda reservada y no puede volver a admitirse. Si otro envío de la misma proof/intent llega, rechazar; no duplicar RPC/negocio. No mantener bloqueo SQLite durante toda verificación RPC. No abrir un intento si la autorización está vencida.
- **Commit de negocio:** adquirir writer antes de leer snapshot definitivo; volver a verificar generación corriente, running, digest, challenge/expiración, deadline, versiones, elegibilidad, ausencia de receipt/duplicado, evidencia canónica y demás guardas. Proof consumida, cambio de recurso o crédito único, audit/receipt, referencia ledger y terminal committed en **una transacción**. No realizar un commit basado exclusivamente en la admisión inicial. Si se aborta de forma comprobada, terminar/anular intento en transición durable condicionada a la misma generación y ausencia de receipt. Fallo al registrar aborto → mantener estado incierto hasta fence. No marcar aborted sobre un commit que pudo prosperar.
- **Cercado tras crash o deadline:** una solicitud antigua podría haber adquirido writer antes del vencimiento. Por eso GET de estado y expiración no son barrera. La nueva emisión debe esperar el writer y, bajo esa reserva, observar el commit anterior si ocurrió, o invalidar la generación anterior antes de emitir la nueva. Si vence su propio presupuesto, responder 503, no asumir que logró el fence. Todo worker antiguo comprueba generación bajo writer antes del commit; después de fence no puede escribir negocio. Este orden serializable, y no un timeout arbitrario, impide el commit tardío posterior a la nueva autorización. No prometer que un cliente pueda recuperar una proof de ejecución perdida sin nuevo consentimiento.

### 10.3. Algoritmo Wallet para resultado incierto

1. Persistir key, payload original, intent, request/intent SHA-256, versiones y estado antes de emitir y enviar. Si se perdió respuesta de emisión, también hay intento potencial; no emitir otro automáticamente.
2. Obtener proof genérica fresca y consultar operations, y el recurso actual por lectura owner; para depósito, consultar primero 6566 por el hash existente. No repetir PRE ni transferir de nuevo.
3. Si committed, comprobar digest/operación/target/audit y recuperar resultado original, refrescar estado. Si superseded, mostrar que hubo commit pero no es estado vigente; no volver a activar. Si receipt discordante con journal, detener y requerir resolución. Si `not_committed` con issued/in_flight, esperar con consultas explícitas/acotadas; no ofrecer nueva autorización. Si 503, estado desconocido.
4. Si aborted/expired/never_issued permite `retry_eligible=true`, ofrecer **preparar** recuperación del mismo key e intención (no envío directo). En depósito, conservar hash/origin y obtener política compatible nueva si hace falta. Autenticar emisión con proof genérica nueva. Solo tras recibir y verificar la nueva respuesta de §4.3 que garantiza el fence (generación mayor y `previous_generation_fenced=true` si había una anterior) ofrecer confirmación y firma específica nueva. Si no había intento, generación 1 es válida; si apareció concurrentemente, el servidor reevalúa bajo writer. Un 409 de receipt/active impide firma y devuelve al paso de lectura.
5. Conservar payload y versiones originales durante recuperación de ciclo. Si recurso cambió y no hay commit recuperable, no adaptar esa intención silenciosamente. Resolver el intento anterior (terminal abortado o cercado sin operación de negocio), refrescar versiones y obtener consentimiento de una intención distinta con key nueva. Para evitar una key nueva con intento antiguo aún activo, se fija un scope conservador de serialización: **a lo sumo un intento de ciclo issued/running vigente por (owner, token_id)** entre las seis operaciones, incluso si apuntan a campañas distintas de ese token. Bajo writer comprobar intentos de ese scope, CAS y fence/receipts; responder 409 operation_in_flight si hay otro vigente, sin devolver proof nueva. Los depósitos usan scope de intento por hash/owner y pueden concurrir con otros hashes; la elegibilidad live y el writer impiden crédito obsoleto y el ledger protege unicidad global. Hold/release y controles admin no quedan bloqueados por un intent owner en curso, y sus cambios invalidan las generaciones correspondientes. Una deshabilitación owner también respeta el fence; si existe una operación de ciclo en curso, esperar/resolver o usar el mecanismo administrativo legítimo de hold, sin asumir que una firma owner de detención puede eludir otra autorización activa. Para un intento vencido cuyo payload ya no es aplicable, la emisión de una intención nueva puede cercarlo bajo la misma reserva antes de crear su propio intento, después de comprobar ausencia de commit y scope de owner; no puede sustituir una intención aún vigente. Auditar el cierre del intento, no falsificar un receipt de negocio. Las keys distintas no evitan los gates de versión, orden o ledger.
6. No automatizar ningún POST económico, no retransmitir fondos ni crear key por timeout. Toda mutación recuperada exige nueva firma específica; GET autenticados siguen usando proof genérica. Si no hay evidencia concluyente, conservar journal y detener.

Los fixtures y el algoritmo de digest §4 permiten comprobar `request_sha256` independientemente en Wallet. No inferir el hash desde un objeto reserializado sin la normalización acordada. El digest identifica intención; no sustituye la firma ni el receipt/audit original.

## 11. Control administrativo propuesto (NUEVA RUTA)

GET/PUT `/api/v1/admin/owner-lifecycle/{kind}/{id}`, kind=token|campaign, únicamente rol administrativo con autorización explícita en middleware/allowlist (no viewer/operator por defecto, no proof Wallet, no alias público). GET 200 `{"kind":"token","id":"...","held":false,"requires_reactivation":false,"resource_version":"sha256:<digest>"}`. PUT `{"action":"hold|release","reason":"<motivo obligatorio>","request_key":"<key>","expected_version":"sha256:<digest>"}`. action es uno de los valores, no string con barra. 200 mismo DTO de estado + `request_key`, `audit_id`, `replayed`; 400 input, 401/403 autenticación/rol, 404 recurso, 409 estado/version/key, 503 infra. Solo managed; control hold no altera titularidad/registro ni concede revocación. Release exige motivo y no reactiva. Auditoría atómica y receipt admin separado por actor; mismas protecciones de versiones. Política pública sigue consultable, sin divulgar motivo privado.

GET/PUT `/admin/publication` y `/admin/verified-revocation` permanecen con permisos, DTO y controles existentes; no convertir la revocación independiente en hold ni viceversa. Acciones admin enable-verified existentes se preservan para legacy; para managed no pueden eludir el gate económico/hold: responder 409 `owner_lifecycle_required` y dirigir al flujo owner (no usar firma owner simulada desde admin). Esta decisión queda aceptada; no rompe compatibilidad legacy. Las demás escrituras admin que toquen recursos managed deben preservar control/generación y no posibilitar bypass, incluido cambio de identidad/economía, creación de campañas enabled, reactivación por PUT y deshabilitación posterior. Si no pueden probar la autorización, 409. No alterar facultad de curar/suspender bajo el procedimiento existente. `hold/release` debe quedar operable mediante procedimiento administrativo autenticado, con permisos, CAS, receipt, ejemplo de llamadas y guía de recuperación; no se exige reestructurar frontend administrativo. No exponer claves ni credenciales admin en Wallet. El procedimiento administrativo forma parte de la entrega 6572, no de esta especificación ejecutada.

## 12. Códigos HTTP y recuperación

| HTTP | Código/estado | Acción Wallet |
|---|---|---|
| 200 | lectura válida / activación / update / disable | comprobar receipt/digest y refrescar vistas autorizadas |
| 201 | challenge específico emitido / campaña creada / crédito persistido | no duplicar; si status=credited_chain_snapshot_pending conciliar |
| 400 | invalid_json, invalid_owner_resource, invalid_campaign, invalid_request_key, invalid_version, invalid_intent, invalid_funding_deposit | corregir intención solo tras resolver intento anterior; no reintentar automáticamente |
| 401 | invalid_wallet_proof, invalid_wallet_intent_proof | distinguir proof genérica de específica; reconciliar y nueva autorización si procede; no reutilizar proof |
| 403 | origin/rol no autorizado | detener |
| 404 | resource_not_found / campaign_not_found | no exponer ajenos; consultar catálogo propio |
| 405 | method_not_allowed | error de integración |
| 409 | owner_lifecycle_blocked, owner_lifecycle_required, verified_activation_required, resource_state_conflict, resource_version_conflict, authority_conflict, campaign_funding_insufficient, shared_balance_insolvent | refrescar y resolver causa; no mutación automática |
| 409 | request_key_conflict, operation_in_flight, operation_already_committed, operation_superseded | consultar operations; no emitir firma mientras intento activo ni reactivar por receipt supersedido |
| 409 | funding_policy_stale, funding_origin_policy_unavailable, funding_policy_recipient_changed, funding_deposit_unconfirmed, funding_deposit_already_credited, funding_deposit_attribution_conflict | conciliar hash; política compatible o resolución supervisada, nunca retransmitir |
| 422 | funding_deposit_invalid | evidencia incompatible; preservar hash |
| 503 | owner_lifecycle_unavailable, wallet_transport_unavailable, wallet_proof_unavailable, campaign_funding_unavailable | resultado incierto: reconciliar; no inferir ausencia |

Los códigos son objetivos normativos para operaciones nuevas/managed; mantener históricos en rutas legacy sin cambios. Parseo/schema inválido → 400; firma/tipo/ámbito/expiración/consumo inválido → 401; firma válida con estado/versiones cambiadas → 409; conflicto de key lógico detectado antes de emitir nuevo challenge → 409. No convertir prueba genérica en válida por fallback. Para prueba específica cuya intención no corresponde al endpoint/body efectivo, 401 aunque la firma sea matemáticamente válida. No revelar recursos ajenos. `operation_in_flight` puede incluir `details.request_key` y `details.deadline_at` solo del owner autenticado; no garantiza que después de esa fecha no exista commit. Los ejemplos de error en fixtures tienen `request_id` de prueba, code estable y message informativo; no parsear message. En 503 posterior a posible commit, `details` puede incluir `request_key` y `recovery_required:true` si seguro, nunca confirmar rollback que no se pueda demostrar. Status/request_id no son claves de idempotencia.

No mapear corrupción/fallo de RPC a 404, ni authority negativa a timeout. Diagnóstico de autoridad separado: `verified`, `not_authorized`, `verification_timeout`, `unavailable`; un resultado no verified no habilita. Error de infraestructura RPC/SQLite -> 503, negativa comprobada -> 409. El status original de funding 201 se conserva en 6572. Si la respuesta se perdió, GET operations/6566 y el fence son determinantes; no deducir commit solo de una línea de status recorder HTTP.

## 13. Presupuestos temporales propuestos

No subir timeout global Go. Usar wrapper en borde net/http con ResponseController (modelo 6571) para métodos/rutas exactos y alias. Challenge genérico 12 s contexto/15 s escritura/20 s cliente (existente). Emisión de intención (incluye fence) 12/15/20 s, sin autoridad RPC; si no cabe en tiempo abortar y recuperar. Activaciones, CRUD managed, deshabilitaciones, control hold y depósito POST: contexto total 25 s, escritura 28 s, Wallet 40 s, proxy read/send 30 s. La TTL de intención (máx 120 s) y de política (120 s) no son timeouts HTTP; el deadline efectivo de ejecución nunca supera la expiración de proof. GET funding live: mismo presupuesto 25/28/40 s por RPC; GET operations y conciliación sin RPC: 12/15/20 s. No usar expiry ni un timeout local como prueba de ausencia de commit; §10. Aplicar a rutas históricas compartidas únicamente la extensión de presupuesto, sin cambiar semántica ni reducir su presupuesto anterior. Si middleware requiere setear deadline antes de reconocer modo, delimitar por método/ruta exacta, no por subcadena. Autoridad 18 s máx dentro de los 25; subfase final canonicalidad máx 3 s incluida, no acumulativa ilimitada. Depósito usa todo el presupuesto de operación con preflight/canonicalidad final acotados; no encadenar nuevos timeouts después del límite. Contexto residual puede ser menor; abortar en ese caso. Explicitar flush de respuestas mutantes y diagnóstico si no llega; una escritura no prueba recepción. Nginx 30 s confirmado en el despliegue 6571, verificar de nuevo solo cuando corresponda el futuro despliegue, no hoy. Si se requiere plazo mayor, revisar contrato completo, no elevar unilateralmente server/client. Shutdown y operaciones en vuelo: quiescencia antes de despliegue, no asumir que serverShutdownTimeout histórico cubre 25 s.

## 14. Persistencia, auditoría y compatibilidad

Migración nueva aditiva (número a confirmar al implementar), preserva DDL y hashes históricos. Registro control/generación con identidad y estado administrative hold/resume_required; challenges específicos separados inequívocamente de genéricos, intentos duraderos/generaciones con fence compartido, políticas positivas emitidas append-only (§7), receipt append-only y audit en transacción; no cambios a datos históricos salvo alta de control explícitamente demostrable. Audits propuestos `owner_token_enable_verified_6572`, `owner_campaign_enable_verified_6572`, `owner_token_disable_6572`, `admin_owner_lifecycle_hold_6572`, `admin_owner_lifecycle_release_6572`; para CRUD conservar acciones históricas y acoplar receipt nuevo, no duplicar auditorías de una misma mutación. Depósito reutiliza evidencia del ledger original, referencia a ambas políticas y a la generación/intent original, no crear crédito adicional. La emisión autenticada y fencing son estados de autorización sin auditoría de negocio duplicada. Preservar evidencia de emisión/anulación y de cada generación, sin registrar secretos; una proof anulada no puede ser admitida por handler genérico ni por otra ruta. Registrar actor real, target, key/digest, versiones/generaciones, tiempo, mecanismo/chain/block/hash de autoridad cuando aplica, sin firma ni mensajes sensibles. No usar campos del cliente como evidencia on-chain. No reescribir auditoría original 14/15. Logs de ruta normalizada `:id`, Request ID, etapa, latencia, conteos RPC y códigos SQLite seguros, no URL firmada ni cuerpo.

Garantizar regresiones de SCTEST1: catálogo, campaña existente, policy 6564, conciliación, reserva, reclamo histórico/contabilidad, sin opt-in automático a nuevo modo. SCV nativo/configurado conserva CAPTCHA/Wallet Proof, legacy admisión, cuotas y distribuibilidad; no someterlo al ledger owner ERC-20 ni a nuevos requisitos de funding. Los controles de custodia compartida continúan protegiendo reservas globales. Compatibilidad con clientes sin 6572: mismas rutas y campos previos, nuevas capacidades ignorables, no promover enabled por defecto. No modificar cliente para mezclar catálogos. No desactivar validaciones por compatibilidad.

## 15. Plan de pruebas focales y entrega de un único corte

Conservar las regresiones focales 6571 y añadir matrices que cubran toda la transición en un ciclo de implementación real con pruebas internas repetidas:

1. Migración limpia/reaplicación/reapertura: SCPROV1-equivalente elegible por procedencia; disabled histórico ambiguo, suspendido/revocado, alias, owner ajeno y legacy no promocionados; guards y SHA históricos intactos.
2. HTTP real y SQLite: CRUD de borrador disabled, edición/versiones, límites de presupuesto/scope, policy con can_credit true sin distribución, catálogo/selector separados. GET propio no fuga, proof único, token/campaña de tercero rechazados.
3. Financiación ERC-20 y SCV con token disabled: canonicalidad, red, destino, monto real, policy stale, rotación, hash global, reorg, RPC fallido, commit perdido/conciliación durable; transición hold/identity durante verificación impide crédito no permitido. No retransmisiones ni doble acreditación.
4. Activación token/campaña por orden, sin financiación/solvencia/autoridad/registro exacto/versión → rechazar, role configurado, metadatos, canonicalidad final, expiración proof, RPC lento, context cancel. Activa token y deja campaña disabled; campaña con prueba independiente. Mantener gates sender y admission.
5. Hold admin y release, control propio de disable, cascada, suspensión/curaduría/extraordinary revocation intactas, no bypass por admin enable, CRUD o API pública; carrera activación/hold, revocación, replay y nuevas operaciones; impedir admisión/envío nuevo bajo hold y preservar pendientes/reconciliación. Pruebas sobre flags efectivos y raw separados.
6. Idempotencia y auditoría: commit atómico con proof/audit/receipt, fallos inyectados, concurrente multi-handle/proceso, crash/reopen, stale/superseded, key mismatch, otro owner, 503 no equivale a ausencia, GET operaciones sin RPC. Real socket delayed response con pérdida de respuesta y recuperación sin reenvío.
7. Regresiones existentes de 6562–6571: SCTEST1 y SCV, fondos compartidos, no exposición de owner, frontend/assets y guardas históricas. Ejecutar focales dos pasadas y auditoría estática, vet/build correspondientes; no suite general salvo autorización. Entrega ZIP incremental acumulativo solamente cuando implementación real, pruebas y documentación estén selladas. Contrastar la implementación contra los fixtures normativos de §15.1 antes de que Wallet ejecute aceptación.

Wallet impl26: adaptar `campaign_funding_panel.dart`, `faucet_funding_recovery_service.dart`, `faucet_funding_transfer_service.dart`; mantener servicios de firma y recuperación. Añadir UI de capacidades, versión, preparación/validación del digest LP1, emisión genérica autenticada y firma EIP-191 específica, confirmaciones explícitas de CRUD/enable/disable/acreditación y lectura operations; pruebas de catálogo separado, identidad/recipient mismatch, BigInt, HTTP delayed/lost, no auto-transfer/retry, hold, legacy y owner isolation. No inventar rutas si versión no anunciada. El frontend admin debe permitir ejercer control con credenciales/roles actuales, no incluirlo en Wallet; procedimiento admin seguro autenticado, probado y documentado; no exigir rediseño frontend.

### 15.1. Matriz adicional vinculante y fixtures interoperables

Además de las regresiones anteriores, probar explícitamente:

| Grupo | Positivos y negativos exigidos |
|---|---|
| Intención y normalización | Vectores byte a byte LP1 Go/Dart, orden de claves, UTF-8 no ASCII/longitud, vacío, uint256 grande, RFC3339Nano, payload modificado, miembro duplicado/desconocido, cambio de operación/recurso/key/version/candidato/audience/chain, genérica en ruta managed, específica en ruta genérica, firma inválida/high-s, expiración, nonce/proof consumida, alias equivalente y sustitución entre rutas. |
| Emisión y fence | Autenticación previa, no fuga entre owners, colisión de key transversal, intento emitido con respuesta perdida, POST retrasado, dos admisiones concurrentes, GET not_committed antes de commit, intento activo/retry_eligible false, intento vencido aún con writer, fence que espera un commit real, fence que invalida worker antiguo, abortado y nueva generación, crash/reopen, error al marcar abortado, receipt discordante, CAS y cambio de key sobre recurso/dependencia aún activo. |
| Depósitos managed | ERC-20 y SCV disabled, policy origin=current, expiración exacta server-side, ID/expiry falsificado, origin ausente o ajena, renovación compatible mismo hash y request digest con intent digest distinto, confirmaciones no rebajadas, hold durante RPC/commit, crédito anterior recuperable bajo hold, release legítimo, rotación permanente incompatible, no segundo crédito, no broadcast adicional, conflictos multi-owner y reservas compartidas. |
| HTTP y estado | Wire real con respuesta tardía/perdida, 201 crédito con snapshot pendiente, 200 committed/superseded/not_committed, 400/401/404/409/422/503, deadlines por ruta y alias, logs normalizados sin proof ni secretos. |
| Compatibilidad Flutter | Config sin capacidades/con false/managed correcto, DTO aditivos con casing histórico, `BudgetWei` number grande más string exacto, counters históricos, `affordable_claims` string, precios y saldos superiores a 2^53, timestamps de 9 decimales, ausencia de datos live postcommit, tokens provisional fuera del selector, catálogo/ledger owner separados, no reenvío, no activar automáticamente. |
| Control admin | Permisos hold/release, release sin reactivación, cascadas y versiones/generaciones, concurrencia con activación/crédito/admisión/envío, revalidación de autoridad, suspensiones y revocación extraordinaria intactas, no bypass histórico admin/CRUD, quiescencia y reservas preservadas. |

Los fixtures del contrato se entregan junto a este documento:

- `SCAVIUM_Faucet_Impl26_FIXTURES_OWNER_ECONOMICO_Corte6572.json`: casos sintéticos JSON; cada caso es independiente salvo las secuencias de recuperación expresamente relacionadas. Incluye HTTP status/body, estados token/campaña, política y snapshots, payload de cada mutación, challenge específico, mensaje, bytes LP1 en hex, SHA-256, EIP-191, firma de prueba y variantes de recuperación/error. Los hashes de `resource_version`/`revision` son valores opacos sintéticos de fixture, no algoritmo productivo de generación. La red de prueba y el origen `.invalid` no son instrucciones para TESTNET. El firmante sintético nunca es el owner real SCPROV1; no usar la clave de fixture para fondos ni producción. Las proofs genéricas de emisión se consideran contexto de autenticación sintético sembrado por el harness, no credenciales reales.
- `verify_contract_6572_fixtures.py`: verificador de referencia offline de estos ejemplos (sin RPC, sin SQLite productiva, sin cambios al repositorio). Comprueba vectores y firmas, invariantes de DTO, aritmética exacta, estados de recuperación, vínculo de keys/receipts y cobertura de casos. No es implementación del backend ni prueba de que 6572 funcione. Usar bibliotecas criptográficas existentes en producción; el código de referencia de fixture no se incorpora al servicio.
- `SHA256SUMS-CONTRATO-6572`: integridad del Markdown consolidado, JSON y verificador.

Verificación local de documentación, desde el directorio extraído:

```bash
sha256sum -c SHA256SUMS-CONTRATO-6572
python3 verify_contract_6572_fixtures.py SCAVIUM_Faucet_Impl26_FIXTURES_OWNER_ECONOMICO_Corte6572.json
```

Cobertura de esta revisión: 96 ejemplos HTTP, 10 vectores firmados, 26 vectores negativos y 6 secuencias de recuperación. Los ejemplos de respuesta representan el contrato previsto, no capturas de un servicio desplegado. La prueba focal posterior debe contrastar el JSON real de Go y el parsing/verificación real de Dart con estos fixtures. No interpretar PASS documental como aceptación funcional.

## 16. Secuencia de aceptación posterior (todavía NO autorizada)

Una vez implementado y aceptado DEV de Faucet y local de Wallet, desplegar solo con autorización del operador. Validar que la migración no cambió SCPROV1 ni SCTEST1. Luego, con autorizaciones separadas: crear borrador SCPROV1, comprobar distribución false, obtener política y fondos owner, transferir ERC-20, confirmar/conciliar/acreditar, transferir SCV, confirmar/conciliar/acreditar, comprobar financiación/solvencia, habilitar token (campaña sigue disabled), habilitar campaña, confirmar elegibilidad pública y preparar primer claim explícito. No hardcodear importe gas: usar quote actual, preservar costes owner y presupuesto aprobado. Para claim reutilizar POST /claim, Wallet Proof/captcha según política, Idempotency-Key y recuperación 6568; ERC-20/gas reservados, recibo canónico, evento Transfer y liquidación contable. Verificar ausencia de duplicados y recursos históricos preservados. La financiación no autoriza reclamo; no ejecutar sin consentimiento individual. No repetir aceptación SCPROV1 de registro/publicación ya cerrada.

## 17. Decisiones acordadas y cierre contractual

A. **Aceptada.** Financiación previa a habilitación, ledger por campaña y activación en dos pasos con una campaña candidata financiada para al menos un reclamo; no exige financiar todo el presupuesto. No autoactivar.

B. **Aceptada.** Scope managed por procedencia automática demostrable; histórico no se promueve indiscriminadamente. SCTEST1 y SCV nativo mantienen su circuito y sus contratos.

C. **Aceptada.** Hold operativo persistente, separado de curaduría y revocación; release sin reactivación; acciones admin legacy no pueden eludirlo. Para managed las rutas admin enable históricas no autorizan la nueva vía; mantener procedimiento extraordinario y un procedimiento hold/release autenticado y documentado, sin exigir rediseño frontend.

D. **Resuelta en r2 según propuesta Wallet.** EIP-191 de intención específica, sin EIP-712, obligatoria en seis mutaciones de ciclo y acreditación managed (§4). Proof genérica para lecturas, emisión de intención y operaciones históricas. Emisión autenticada por proof genérica + firma específica separada, esquema LP1, request/intent SHA-256, generación/fence duradero, CAS y consentimiento. La emisión autenticada y el cierre de replay mutante por GET son decisiones de precisión de este contrato, no nuevos cortes. No cambiar el protocolo histórico de claims.

E. **Aceptada con precisión.** Políticas positivas managed duraderas (referencias origin/current) y recuperación del mismo hash con política compatible (§7); prohibido crédito bajo hold y elusión por rotación. Resolución supervisada sin crédito/traslado/devolución manual no soportados; retiros y recuperación de fondos no utilizados siguen pendientes de cara a MAINNET. UI informa custodia y ausencia de retiro.

F. **Aceptada.** Campos históricos conservados, owner_lifecycle aditivo, discovery explícito, rutas nuevas exactas, recovery acotado y fixtures verificables. GET de operations informa estado de intento managed; el ledger y conciliación 6566 conservan autoridad sobre el crédito.

El contrato consolida los puntos recibidos de Wallet impl26. Las precisiones de D/E/§10 y los fixtures quedan para comprobación final de concordancia por Wallet antes de programar; no requieren abrir 6572.1 ni un corte de desarrollo separado. Si se detecta incompatibilidad, resolverla en este mismo documento antes de congelar la interfaz. No se afirma que estas rutas nuevas estén ya implementadas ni se autoriza ninguna operación TESTNET. No repetir PRE/POST SCPROV1 aceptado. La aceptación del contrato no equivale a aceptación de software, despliegue o financiación real.

Fuente 6571 conservada: SHA256 `58d917571ec5e34556f6b921f1b7f924bfecbee648fdef1c676ba4ff9975290f`. No se han modificado archivos del repositorio, SQLite ni TESTNET ni ejecutado suites. Únicamente revisión documental y verificación offline de fixtures. X.5 sigue como referencia histórica 82%/18% hasta revisión formal de hitos. Fin del contrato consolidado 6572 r2.

