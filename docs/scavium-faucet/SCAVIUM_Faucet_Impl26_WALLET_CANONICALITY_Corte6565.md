# Adenda Wallet — Canonicalidad financiera Faucet 6565

Fecha: 2026-12-10. Compatible con Wallet Phase10 impl21.2 y el contrato `SCAVIUM_Faucet_Impl26_WALLET_IMPL19_API_Corte6564.md`, que se conserva inalterado. Esta adenda actualiza el estado operativo y el criterio interno de canonicalidad; no introduce otro protocolo de firmas, payload ni endpoint.

## Estado conocido y origen de la evidencia

El operador informa que Wallet transfirió correctamente **2 SCTEST1** al distribuidor autorizado y conservó su journal. La acreditación falló en Faucet 6564 con HTTP 422 `funding_deposit_invalid`. La firma, la recepción ERC-20 y las confirmaciones fueron comprobadas independientemente contra R01 y R02 según la evidencia aportada. Este documento no afirma haber realizado una nueva consulta RPC ni firmado la transacción.

| Dato observado | Valor |
| --- | --- |
| Chain ID | `1987374788` |
| Campaña | `sctest1-pilot-1` |
| Token | `sctest1` |
| Importe en unidades mínimas | `2000000000000000000` |
| Owner | `0x22D35D752A4204CC58E3FA93E944A8cceD35c310` |
| Contrato | `0xE8169c2f1285302629a0a99cB852a9f9829047E9` |
| Distribuidor destinatario | `0x5FA808aD3C53c8b7554bcc033F0e10c2b039bBD4` |
| TX original | `0x98280213961bda90705b8d9083940413265bb46e639770b6fd8faef7be984122` |
| Bloque | `9195186` |
| Nonce | `1` |
| Receipt status | `1` |
| Gas utilizado / precio observado | `51527` / `1000` wei |
| Confirmaciones informadas por Wallet | `380`, frente a `1` requerida |
| Hash canónico publicado y receipt | `0x7ed73135eadaa2208048b9f46ffd299d377ebf98ef0ed1551c6dd57f515adac8` |
| `Header.Hash()` genérico observado | `0xe668d258dca4431e882716cd74b0bdf8864880bf8a6c4ae7de77e1aa973c468e` |
| Rechazo | `2026-12-10T19:35:15Z`, request ID `db5ebee4d35ad0781a37168dad8d6061` |

Estas cifras identifican la operación existente; no son una nueva recomendación de transferencia ni una cotización de gas actual. La red, receptor y contrato vigentes deben cotejarse mediante la política de la instancia activa antes de acreditar.

## Criterio corregido en Faucet

La verificación usa la identidad **publicada por RPC** para el bloque solicitado, unida a la cabecera de la misma respuesta. Cuando se compara una cabecera obtenida por separado, también se comprueba su coherencia con la respuesta canónica. Una discrepancia legítima entre el hash genérico y el publicado ya no invalida por sí sola un depósito Besu/QBFT.

Se preservan los controles de cadena, transacción, firmante, owner, contrato, destinatario, importe, evento ERC-20, receipt exitoso, confirmaciones, unicidad y registro durable. Las relecturas previas al registro detectan cambios durante la ventana de verificación. La corrección abarca `asset=erc20` y `asset=scv`.

Si la lectura del hash publicado falta, es inválida o falla, Faucet se detiene sin acreditar. No se reemplaza por `Header.Hash()`, ni se considera válida por acumular confirmaciones. Esta comprobación de canonicalidad RPC no sustituye una prueba independiente de firmas/quorum de consenso QBFT.

## Contrato API que mantiene Wallet

### Consulta financiera

`GET /api/v1/wallet/campaigns/{campaign_id}/funding`

Alias `/api/v1/faucet/wallet/campaigns/{campaign_id}/funding`. Se mantienen `owner_address`, `wallet_challenge_id` y `wallet_signature`, proof de un solo uso, aislamiento de owner y todos los campos de snapshot y `deposit_policy` definidos en 6564. Cada solicitud requiere su propio challenge nuevo. Las cantidades y `chain_id` siguen siendo cadenas decimales exactas; el número de confirmaciones de la política sigue siendo entero JSON.

La consulta no acredita, activa ni ejecuta reclamos. El consumo del challenge es una escritura de autenticación; «consulta sin mutación financiera» no implica que se reutilice el proof.

### Registro de depósito

`POST /api/v1/wallet/campaigns/{campaign_id}/funding/deposits`

Alias `/api/v1/faucet/wallet/campaigns/{campaign_id}/funding/deposits`. Se mantiene el payload 6564. Para la aceptación posterior autorizada de la transferencia original:

```json
{
  "owner_address": "0x22D35D752A4204CC58E3FA93E944A8cceD35c310",
  "wallet_challenge_id": "<challenge NUEVO para este POST>",
  "wallet_signature": "<firma NUEVA mediante flujo owner existente>",
  "asset": "erc20",
  "tx_hash": "0x98280213961bda90705b8d9083940413265bb46e639770b6fd8faef7be984122",
  "policy_revision": "<revision de deposit_policy ACTUAL>",
  "policy_expires_at": "<expires_at ACTUAL, todavía vigente>"
}
```

Los placeholders ilustran el contrato y no son comandos ejecutables. Wallet no debe reutilizar el challenge consumido o la política caducada del POST rechazado. Los dos campos de política siguen siendo opcionales en conjunto para compatibilidad antigua; cuando están presentes, deben ser ambos válidos. El importe acreditable lo obtiene Faucet de la evidencia, nunca de un importe enviado por el cliente.

| Resultado HTTP / código existente | Tratamiento de Wallet |
| --- | --- |
| `201`, snapshot normal | Crédito registrado; refrescar la consulta financiera y conciliar el journal. |
| `201`, `credited_chain_snapshot_pending` | El crédito es durable; falta recuperar el snapshot. Refrescar GET con challenge nuevo. No repetir la transferencia ni asumir que no se acreditó. |
| `409 funding_deposit_already_credited` | No transferir otra vez. Conciliar el crédito ya existente con la campaña/journal. |
| `409 funding_deposit_unconfirmed` | Esperar y revisar confirmaciones canónicas. Conservar la misma TX, sin retransmitir tokens. |
| `409 funding_policy_stale` | Obtener política actual y nuevo proof antes de otro intento autorizado; comprobar si cambió el destinatario. |
| `422 funding_deposit_invalid` | La evidencia falla una condición verificable, incluida una discrepancia del hash canónico. Guardar request ID, UTC y código; investigar antes de otro intento. |
| `503 campaign_funding_unavailable` | La infraestructura no puede comprobar o registrar con certeza; incluye hash canónico publicado no disponible. No representarlo como depósito inválido definitivo ni como saldo cero. Consultar estado y correlacionar el request ID antes de reintentar. |
| `401 invalid_wallet_proof` | Renovar challenge y comprobar el flujo de firma. No cambiar de propietario automáticamente. |
| `404 campaign_not_found` | Mantener aislamiento de owner; no inferir datos privados ni recrear la campaña. |

El código público no expone los motivos internos detallados. El GET público `/api/v1/campaigns/compatibility` y su alias mantienen el contrato 6564. Este correctivo no habilita por sí solo la campaña ni permite un reclamo.

## Diagnóstico interno correlacionable

El backend añade el mensaje `funding deposit diagnostic 6565` con `request_id`, `operation`, `reason`, `error_class`, códigos SQLite acotados cuando corresponden y `elapsed_ms`. Ejemplos de etapas son `canonical.read`, `canonical.recheck`, `receipt.recheck`, `confirmations.recheck` y `credit.commit`. Los motivos permiten separar `canonical_unavailable`, `canonical_hash_mismatch`, `receipt_changed`, confirmaciones insuficientes, sender/contrato/destinatario/importe inválidos y errores del registro.

No registrar ni trasladar al chat firmas, challenges, proofs completos, cuerpos/query de solicitudes, secretos, direcciones o hashes de transacciones a través de ese diagnóstico, URLs RPC ni `err.Error()` crudo. Para una incidencia aportar request ID, UTC, método/ruta sin query sensible, HTTP y código público. Los datos de la transferencia incluidos arriba provienen de la evidencia operativa que el usuario suministró deliberadamente y no de nuevos logs del servidor.

## Aceptación siguiente y permisos

1. **DEV:** SDK Go1.23.2 obtenido y comprobado; los focos de canonicalidad, funding, HTTP, mantenimiento y guardia ya se ejecutaron con PASS. Revalidar el ZIP aplicado mediante el runner; los resultados efectivos de build, integridad y aplicación limpia se registran en el log de validación de este corte. No confundir DEV PASS con aceptación del depósito real.
2. **Despliegue:** autorizar y ejecutar Phase30 supervisado; confirmar que el servicio utiliza el binario 6565 correcto. La aceptación operativa del depósito no se prueba contra el binario 6564 conocido por fallar.
3. **Acreditación:** con autorización específica, reintentar el registro normal del **hash original** desde Wallet, con política y challenge nuevos, conservando la campaña deshabilitada.
4. **Conciliación:** comprobar un único crédito de `2000000000000000000` SCTEST1 en la campaña y el journal correspondiente. No confundir el saldo global recibido en el distribuidor con el crédito de campaña.
5. **Pasos posteriores:** acordar financiación SCV de reclamos, su acreditación, activación y reclamo por separado. La existencia de millones de SCV globales no asigna automáticamente un crédito de gas a esta campaña.

No hay una nueva transferencia SCTEST1 pendiente de ejecutar: la transferencia ya ocurrió. El despliegue, reintento de acreditación y restantes operaciones reales permanecen pendientes de autorización/aceptación.
