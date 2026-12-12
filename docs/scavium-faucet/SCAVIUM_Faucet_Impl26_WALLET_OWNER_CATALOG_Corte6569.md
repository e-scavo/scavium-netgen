# SCAVIUM Faucet — corte 6569 — Contrato de catálogo y autoservicio Wallet

Base: ZIP implementado 6568.1. Destino: Wallet Phase 10 impl23+.
El corte es aditivo. Las rutas de registro, campañas, financiación y claim existentes
mantienen su contrato. No se ha realizado ninguna operación remota o financiera.

## Auditoría funcional

| Capacidad | 6568.1 | 6569 |
|---|---|---|
| Challenge, firma de control, registro ERC20, autoridad on-chain | Existente | Reutilizado |
| Registro verificado automático (TokenAutoApprove) | Existente; registro aprobado, token deshabilitado | Publicación provisional atómica, distribución sigue deshabilitada |
| Curaduría y activación verificada | Aprobación/activación y catálogo habilitado | Estado de publicación separado de activación |
| Catálogo público de tokens distribuibles | GET /tokens; excluye los deshabilitados | Conservado, nuevo catálogo de descubrimiento |
| Tokens propios y registros pendientes/rechazados | Registro y revisión admin; sin listado owner | Listados autenticados |
| Metadata de owner | Sin actualización específica | Descripción y web; identidad/economía protegidas |
| Campañas propias, crear, editar, deshabilitar | Existente | Conservado |
| Invitaciones y allowlists | Administración global | Listar y gestionar por owner y campaña |
| Financiación, reserva, conciliación de depósitos | Existente | Reutilizada; identidad del token y campaña en misma lectura |
| Historial de reclamos por campaña | Sin proyección owner dedicada | Lectura owner con gate de identidad de pago |
| Elegibilidad pública por par exacto | Existente, exige token_id/campaign_id | Conservada |
| Descubrimiento público de campañas | Sin listado | Listado por token, no filtra ámbitos privados |
| Recuperación de claim e idempotencia | Existente 6568 | Conservada |

## Estados

- Registro pendiente/rechazado no publica automáticamente.
- Si `SCAVIUM_FAUCET_TOKEN_AUTO_APPROVE=true` y la política existente de
  verificación ERC20 (cadena, firma, propietario o rol permitido, metadatos,
  canonicalidad) pasa, el registro verificado ya existente crea una
  publicación `provisional`, `published=true`, `distribution_enabled=false`.
- `curated`: curaduría explícita administrativa; por sí sola no activa pagos.
- `suspended`: oculto al público; no permite habilitar distribución.
- `legacy`: registro histórico sin evidencia nueva de curaduría. Los tokens
  históricos habilitados siguen visibles. Los deshabilitados sin publicación
  no se incorporan automáticamente.
- `configured`: tokens de configuración estática, no son recursos del owner.
- `published` es el estado efectivo de visibilidad, no una autorización de
  distribución. `distribution_enabled` representa la autorización del token,
  no una garantía de pago. La política global y la solvencia siguen aplicando.
- Para retirar/suspender una publicación habilitada para pagos se exige
  deshabilitar primero por el mecanismo verificado existente. No se otorga al
  owner una facultad administrativa global ni se elude el control de activación.
- Los permisos de creación y activación de campañas preexistentes siguen
  vigentes: publicar provisionalmente no autoriza crear/activar una campaña
  distribuible sobre un token aún deshabilitado.
- Para republicar un token previamente publicado se requiere firma fresca,
  política de autoaprobación habilitada, nueva prueba on-chain y revalidación
  canónica antes del commit. Un legacy deshabilitado necesita revisión admin.
- Decisión de seguridad: no alterar configuración de autoaprobación en TESTNET
  ni asumir titularidad contractual de registros históricos.

## API 6569

Prefijo `/api/v1`; las rutas nuevas públicas/Wallet admiten también
`/api/v1/faucet/...`. Respuestas JSON, `Cache-Control: no-store`. Los listados
aceptan `limit` y `offset` (límite máximo 500, offset máximo 1000000; usar
páginas hasta recibir menos registros que el límite).
Las cantidades monetarias son strings enteros decimales en wei.

### Públicos (sin firma)

`GET /api/v1/catalog/tokens?limit=50&offset=0`

```json
{"tokens":[{"id":"sctest1","symbol":"SCTEST1","name":"SCAVIUM Test Token 1","type":"erc20","address":"0xE8169c2f1285302629a0a99cB852a9f9829047E9","decimals":18,"amount_wei":"1000000000000000000","published":true,"curation_status":"provisional","distribution_enabled":false}]}
```

`GET /api/v1/catalog/campaigns?token_id=sctest1&limit=50&offset=0`
Opcional `address=0x...` para aplicar también preflight de dirección existente.

```json
{"campaigns":[{"id":"pilot-public","token_id":"sctest1","name":"Piloto público","amount_wei":"1000000000000000000","public_eligible_now":false,"reason":"campaign_disabled","live_admission_required":true}]}
```

`starts_at`, `ends_at` se incluyen cuando existen. Solo campañas con scope
`public`; no se publican owner, presupuesto, balances, invitaciones, allowlist
ni otros campos privados. Token desconocido/no publicado: 404. La elegibilidad
es orientativa, no reserva de fondos ni prueba de admisión: revisa visibilidad,
habilitación, ventana, modo global, presupuesto token/campaña, dirección si
se solicita y señal contable gruesa de financiación. No calcula una cotización
RPC de gas ni garantiza solvencia on-chain en esta respuesta. Se conservan
los checks live del claim, CAPTCHA Web, Wallet Proof y controles antifraude.
El GET antiguo `/tokens` no incluye provisionales deshabilitados, y el antiguo
`/campaigns/compatibility` conserva semántica y contrato.

### Autenticados Wallet (owner)

Para GET, usar exactamente `owner_address`, `wallet_challenge_id`,
`wallet_signature` como query params, más `limit`/`offset`. Cada consulta
requiere challenge fresco firmado, de un solo uso, según el flujo existente.
No enviar credenciales globales de administrador. No registrar URL completas
ni firmas en clientes.

| Método/ruta | Respuesta |
|---|---|
| GET `/wallet/tokens` | `{"tokens":[CatalogToken]}` incluye propios deshabilitados |
| GET `/wallet/token-registrations` | `{"registrations":[{"id","token_id","symbol","name","address","status","reason","created_at","updated_at"}]}` |
| GET `/wallet/campaigns/{id}/invitations` | `{"invitations":[{"code","max_uses","uses","enabled","updated_at"}]}` |
| GET `/wallet/campaigns/{id}/allowlist` | `{"allowlist":[{"address","note","created_at"}]}` |
| GET `/wallet/campaigns/{id}/claims` | `{"claims":[{"claim_id","campaign_id","token_id","address","amount_wei","status","tx_hash","created_at","updated_at"}]}` |

`tx_hash` solo cuando el gate de pago preexistente verifica identidad única
y estado sent/confirmed. No se exponen códigos de invitación en historial.

Mutaciones: cuerpo JSON, añadir `owner_address`, `wallet_challenge_id`,
`wallet_signature` a todos los ejemplos siguientes. `request_key` debe
persistirse antes del primer envío; reintentos usan la misma clave y payload
con **challenge nuevo**. Respuesta `200 {"status":"ok","replayed":false}`
o `replayed:true` cuando el estado materializado aún coincide; divergencia
o clave reutilizada con otra intención devuelve 409. No convertir 409 en
una nueva operación automáticamente.

PUT `/wallet/tokens/{token_id}`
```json
{"action":"update","request_key":"wallet-metadata-0001","description":"Descripción pública","website":"https://example.org"}
```
También acepta `published:true|false`. Solo descripción (máx 2000 bytes),
web HTTPS (máx 512 bytes, sin credenciales ni fragmentos) y visibilidad.
No acepta cambio de contrato, owner, símbolo, nombre, decimales, importes,
presupuesto, curaduría ni autorización de distribución.

POST `/wallet/campaigns/{id}/invitations`
```json
{"action":"create","request_key":"wallet-invite-0001","code":"0123456789abcdef0123456789abcdef","max_uses":5}
```
Generar código aleatorio criptográfico en Wallet (16–32 bytes hex lowercase);
el ejemplo no es un secreto real. Scope invite para crear; `max_uses` 1..1000000.
Para deshabilitar:
```json
{"action":"disable","request_key":"wallet-invite-disable-0001","code":"0123456789abcdef0123456789abcdef"}
```
No reutilizar códigos ni reactivar uno consumido. Deshabilitar conserva usos.

POST `/wallet/campaigns/{id}/allowlist`
```json
{"action":"add","request_key":"wallet-allow-0001","address":"0x1111111111111111111111111111111111111111","note":"Participante"}
```
Scope allowlist para añadir. Nota <=512 bytes. Para quitar, acción `remove`,
misma dirección y clave nueva para esa intención, sin nota.
El owner puede deshabilitar/quitar entradas incluso tras cambio de scope.

No hay cambio contractual en GET/POST `/wallet/campaigns`, PUT
`/wallet/campaigns/{id}`, POST `/wallet/campaigns/{id}/disable`, GET funding,
POST funding/deposits, ni GET funding/deposits/{tx_hash}. Seguir las guías
6564/6566 y mantener los journals. El dueño de un token wallet_registration
y de la campaña deben coincidir para acceder a su financiación. No modificar
la herramienta de conciliación histórica ni repetir transferencias.

### Moderación (solo admin global)

GET `/api/v1/admin/publication?token_id=sctest1` devuelve CatalogToken.
PUT mismo path, JSON:
```json
{"token_id":"sctest1","action":"curate","expected_updated_at":"<valor del GET>"}
```
`action` curate o suspend; CAS del timestamp; 409 si estado cambió o
distribución habilitada al suspender. No hay acceso owner/operator/viewer
a esta ruta por la mera firma Wallet. Curaduría preserva opt-out del owner.
Desuspensión mediante curate, sin habilitar pagos.

### Errores de rutas nuevas

400 `invalid_owner_resource`/`invalid_json`: entrada inválida.
401 `invalid_wallet_proof` (o envelope de prueba existente): prueba inválida,
expirada o consumida. 404 `resource_not_found`: inexistente o ajeno.
409 `resource_conflict`: política, estado, intención o replay incompatible.
405 método no permitido; 503 `owner_catalog_unavailable`: no se pudo
determinar respuesta. No asumir ausencia frente a 503.
Los errores de origen y autenticación existentes conservan contrato.

## Migración, seguridad y aceptación

115_owner_catalog_6569.sql: tablas separadas de publicación/recibos de
mutación, índices, guards de publicación y de recibos, verificación DDL en
Open. No cambia ni reconstruye los 25 reclamos históricos, no habilita
tokens/campañas y no acredita nada. Consumo de challenge y escritura de
recurso/audit/receipt forman una transacción. No se vuelca código de
invitación, firma o metadata completa en la auditoría nueva. Historial
financiero de 6568 no se toca. Aceptación real requiere despliegue autorizado
y pruebas readonly; ninguna operación financiera nueva está autorizada.

Wallet debe consumir los endpoints nuevos de forma aditiva, gestionar
estados explícitos, no confundir `published` con capacidad de claim, y
reutilizar las pantallas y flujos existentes. No es necesario regenerar
ningún claim ni depositar para validar el catálogo.
