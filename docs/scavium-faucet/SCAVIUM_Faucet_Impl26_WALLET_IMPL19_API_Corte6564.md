# SCAVIUM Faucet — Contrato API Wallet impl19, corte DEV 6564

**Fuente:** ZIP completo Impl26 6563.1 del operador. **Destino:** Faucet DEV 6564 (TESTNET sigue binario 6563).
**Sin migraciones ni transferencias.** Todas las cantidades se expresan como cadenas de enteros decimales exactos, en wei/base units.

## A. Política de depósito exclusiva de un owner

**Ruta vigente extendida (sin añadir un challenge adicional):**

`GET /api/v1/wallet/campaigns/{campaign_id}/funding?owner_address=...&wallet_challenge_id=...&wallet_signature=...`

Alias: `/api/v1/faucet/wallet/campaigns/{campaign_id}/funding`.

**Autenticación:** proof criptográfico de propietario, challenge fresco de un solo uso; el owner de la campaña se comprueba contra SQLite después de validar el proof. Para otra cuenta válida, `404 campaign_not_found`. No se utilizan tokens administrativos.

La respuesta mantiene **todos** los campos previos de `funding.Snapshot` (`budget_wei`, `token_credited_wei`, `gas_credited_wei`, `affordable_claims`, `status`, etc.) y añade `deposit_policy`:

```json
{
  "campaign_id": "sctest1-pilot-1",
  "token_id": "sctest1",
  "enabled": false,
  "budget_wei": "2000000000000000000",
  "token_credited_wei": "0",
  "gas_credited_wei": "0",
  "affordable_claims": "0",
  "status": "unfunded",
  "deposit_policy": {
    "chain_id": "1987374788",
    "campaign_id": "sctest1-pilot-1",
    "token_id": "sctest1",
    "token_contract": "0xE8169c2f1285302629a0a99cB852a9f9829047E9",
    "erc20_recipient": "0x5FA808aD3C53c8b7554bcc033F0e10c2b039bBD4",
    "scv_recipient": "0x5FA808aD3C53c8b7554bcc033F0e10c2b039bBD4",
    "min_canonical_confirmations": 1,
    "can_credit_erc20": true,
    "can_credit_scv": true,
    "direct_transfers_only": true,
    "revision": "sha256:<64 lowercase hex digits>",
    "expires_at": "2026-12-10T12:00:00Z"
  }
}
```

**Valores anteriores solo ilustrativos**, nunca fijarlos en Wallet. `deposit_policy` se obtiene del **firmante configurado realmente**, chain ID confirmado por RPC, token/owner/campaña vinculados en SQLite y `MinConfirmations` de la instancia activa. El tiempo de expiración es UTC RFC3339Nano, 2 minutos después de emitir la respuesta. `chain_id` y todos los wei son **strings**; `min_canonical_confirmations` es un **entero JSON sin signo**; `can_credit_*` y `direct_transfers_only` son **bool**; `revision` y direcciones son strings.

`can_credit_*` refleja disponibilidad del token en el catálogo (un token deshabilitado no permite acreditar); una campaña `enabled=false` **sí puede recibir financiación**. Una política no autoriza transferir, no acredita depósitos ni reserva saldo global.

**Revisión:** SHA-256 determinístico de dominio, Chain ID, campaign ID, token ID, owner, token contract, distribuidor, profundidad de confirmaciones y habilitación del token. Se renueva al rotar destinatario, contrato, red, token o política. Al expirar, Wallet debe obtener otro GET firmado **antes de presentar/broadcast** y, preferentemente, antes de registrar el hash.

### Acreditación posterior

**Ruta existente:** `POST /api/v1/wallet/campaigns/{campaign_id}/funding/deposits` (alias `/api/v1/faucet/...`).

Payload existente, ampliado con dos campos **opcionales para clientes nuevos**:

```json
{
  "owner_address": "0x22D35D752A4204CC58E3FA93E944A8cceD35c310",
  "wallet_challenge_id": "<fresh one-time challenge>",
  "wallet_signature": "<valid owner signature>",
  "asset": "erc20",
  "tx_hash": "0x<64 hexadecimal characters>",
  "policy_revision": "sha256:<64 lowercase hex digits>",
  "policy_expires_at": "<exact expires_at from signed GET>"
}
```

`asset` debe ser `erc20` o `scv`; cada transferencia tiene su propio hash y challenge. Cuando cualquiera de `policy_revision`/`policy_expires_at` está presente deben estar **ambos**, no vencidos, coincidir con la política activa y no indicar una caducidad irreal. Si no coinciden: `409 funding_policy_stale`, **sin acreditar**. Clientes antiguos que omiten ambos campos siguen siendo compatibles, pero la validación **on-chain actual** del destinatario permanece obligatoria.

Respuestas: `201` con snapshot normal o `credited_chain_snapshot_pending` (crédito ya durable, snapshot RPC pendiente; no reintentar crédito a ciegas); `401 invalid_wallet_proof`; `404 campaign_not_found`; `409 funding_deposit_already_credited` o `funding_deposit_unconfirmed` o `funding_policy_stale`; `422 funding_deposit_invalid`; `503 campaign_funding_unavailable`.

**Transferencias admitidas:** 
- ERC-20: `transfer(recipient, positiveAmount)` **directamente** al contrato de la política (`tx.to=token_contract`, `value=0`), originada por el owner; `Transfer` correspondiente y único en el recibo del contrato.
- SCV: transferencia nativa **directa** a `scv_recipient`, desde el owner, `value>0`, `input` vacío.
- Recibo exitoso, hash canónico, red coincidente, confirmaciones suficientes, no pendientes ni duplicados globales. **Cero** tokens o SCV se rechazan; aprobaciones/`transferFrom` o eventos falsos no se acreditan. El servidor determina el importe del recibo, nunca del JSON cliente.
- **Rotación:** el verificador de depósitos reconoce únicamente el **destinatario distribuidor activo**. Depósitos destinados a una dirección antigua NO se reatribuyen automáticamente ni se acreditan mediante esta API. Requieren revisión operativa fuera del self-service. Renovar la política antes de transferir y **no** fijar direcciones en Flutter.

Transfer fee ERC-20 y gas de la transacción de depósito se pagan desde la Wallet **por separado** del SCV de gas que se acredita para **reclamos futuros**. Presupuesto lógico de campaña no es saldo on-chain ni crédito.

## B. Compatibilidad pública token/campaña

**Ruta nueva GET** (sin firma):

`GET /api/v1/campaigns/compatibility?token_id=sctest1&campaign_id=sctest1-pilot-1`

Alias: `/api/v1/faucet/campaigns/compatibility`.

Ejemplo de campaña pública habilitada (cuando efectivamente se habilite):

```json
{
  "chain_id": "1987374788",
  "token_id": "sctest1",
  "campaign_id": "sctest1-pilot-1",
  "token_type": "erc20",
  "amount_wei": "1000000000000000000",
  "public_eligible_now": true,
  "reason": "eligible",
  "explicit_campaign_required": true,
  "starts_at": "2026-12-10T12:00:00Z",
  "ends_at": "2026-12-17T12:00:00Z"
}
```

`starts_at` y `ends_at` **se omiten** si no hay ventana; no son requeridos. La consulta utiliza una identidad `token_id` **explícita**, sin fallback al token nativo predeterminado, y coteja `campaign.token_id` con ella.

Códigos y privacidad:
- `200`: campaña **pública**, token compatible en catálogo habilitado. `public_eligible_now` indica si está habilitada, dentro de ventana y Faucet activo. Para pública deshabilitada: `false`, reason `campaign_disabled`; en ventana futura `campaign_not_started`, vencida `campaign_ended`; Faucet pausado `faucet_unavailable`.
- `400 invalid_campaign_pair`: identificadores mal formados, vacíos, múltiples o faltantes.
- `404 campaign_pair_not_found`: par desconocido, token despublicado, campaña **invite/allowlist** o incompatibilidad. Respuesta indistinguible, no filtra secretos/propietarios.
- `405`: método no GET.
- `503 campaign_compatibility_unavailable`: datastore/servicio no disponible.
- No se publican owner address, presupuesto de campaña, invitaciones, depósitos, balances o cuotas privadas.
- Cabecera `Cache-Control: no-store`.

**Garantía:** esta lectura **no** garantiza presupuesto disponible, cuota, CAPTCHA, financiación o estabilidad futura del modo Faucet. El `POST /api/v1/claim` sigue siendo la autoridad transaccional: revalida token/campaign/ventanas/política/cuotas y **exige campaña** para ERC-20 registrado por Wallet. Wallet debe incluir siempre `token_id` y `campaign_id` explícitos en el reclamo, sin confiar en rotaciones del token nativo por defecto.

## C. Aceptación y despliegue

Pruebas focalizadas DEV: owner firmado y replay 401, wrong owner 404, token disabled, chain mismatch, receiver rotation, expiry/HTTP 409 sin acreditar, compatibilidad pública/enabled/disabled/private/mismatch/unknown/default rotation; regresiones 6562/6563 de recibos, duplicados y 201 snapshot pending.

**No se modifican migraciones 112/113** y el código sólo añade lecturas y una comprobación opcional de versión para el registro existente. TESTNET sigue **6563** hasta despliegue explícito. No transferir, acreditar, activar ni reclamar sin autorización.
