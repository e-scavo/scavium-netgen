# SCAVIUM Faucet 6568 → Wallet Phase 10 impl22 — Recuperación del reclamo existente

Fecha: 2026-12-11. Contrato aditivo; no requiere modificar la firma, el mensaje del challenge, la admisión `wallet_proof`, los importes ni el POST existente para seguir usando Wallet impl22.

## 1. Estado que debe conservar Wallet

El primer reclamo ERC-20 es **PASS on-chain**, informado por el operador. Guardar y recuperar el journal existente:

- Claim: `claim_fc202b4b0f0d453ec3bbbf9781a38add`.
- Campaña/token: `sctest1-pilot-1` / `sctest1`.
- TX: `0x62e0b19a61329dbbbe33ef3145e8639240f08947f16f2ed295d097e73bc006d7`.
- Cadena: `1987374788`; importe: `1000000000000000000` unidades mínimas.
- Correlación HTTP original: `fca77e1a309ca0d5148343c899d4f45e`.
- Conservar la clave original `Idempotency-Key` del journal; no generar otra para recuperar esta operación.

La aceptación contable y la recuperación del resultado HTTP real continúan pendientes. No ejecutar otro claim, no retransmitir la TX ni consumir el segundo SCTEST1. La herramienta de reparación es de operación Faucet, no una API financiera que Wallet deba llamar.

## 2. Consulta existente por claim ID, sin cambios

```http
GET /api/v1/claim/claim_fc202b4b0f0d453ec3bbbf9781a38add
```

Alias conservado: `/api/v1/faucet/claim/{claim_id}`. Es el camino preferente cuando Wallet conoce el claim ID, incluido este caso histórico. No crea una solicitud ni necesita emitir/consumir un nuevo challenge.

## 3. Nueva consulta por la clave original

```http
GET /api/v1/claim-result?address=RECIPIENTE_ORIGINAL&token_id=sctest1&campaign_id=sctest1-pilot-1
Idempotency-Key: CLAVE_ORIGINAL_DEL_JOURNAL
```

Alias idéntico: `/api/v1/faucet/claim-result`. El handler admite sólo GET; otros métodos devuelven 405 y `Allow: GET`. El preflight OPTIONS lo atiende el middleware CORS existente, con 204 cuando corresponde. Las respuestas del handler de consulta llevan `Cache-Control: no-store`; esa afirmación no incluye el preflight atendido antes por CORS.

| Campo | Ubicación | Contrato |
| --- | --- | --- |
| `Idempotency-Key` | Cabecera | Obligatoria, una sola cabecera, reglas canónicas vigentes. No ponerla en la URL ni en logs. |
| `address` | Query | Obligatoria, una sola dirección válida no cero; beneficiario original del claim. |
| `token_id` | Query | Token original explícito recomendado. Omitirlo conserva la resolución legacy del token predeterminado actual; puede no coincidir si ese predeterminado cambió. |
| `campaign_id` | Query | Campaña original; omitida/vacía sólo para el contexto sin campaña. |
| `X-Claim-Invitation-Code` | Cabecera | Sólo si la intención original utilizó invitación; una única cabecera no vacía, ASCII imprimible sin espacios ni controles, hasta 128 bytes. |

Se rechazan parámetros desconocidos, repetidos y query mal formada. Los valores de query deben ser ASCII imprimible sin espacios ni caracteres de control en ninguna posición, con un máximo de 128 bytes. El CORS existente incorpora la cabecera de invitación sin ampliar la lista de orígenes permitidos.

La lectura resuelve clave, claim y hash del pago en una sola sentencia SQLite. Exige clave única de tipo TEXT; la identidad de beneficiario/token/campaña/invitación debe coincidir con la intención original. Un contexto distinto no revela si existe un claim ajeno.

No consulta la habilitación actual de campaña ni vuelve a exigir CAPTCHA/proof/cooldown: esos gates pertenecen a la admisión del POST ya realizado. No consume challenge, no reserva fondos, no encola, no crea claims y no llama RPC.

### Respuesta HTTP 200

Es el `ClaimResponse` vigente: `id`, `address`, `amount_wei`, `status`, `created_at`, `updated_at`, más los campos de token/campaña. Se publica `tx_hash` para estados `sent` o `confirmed` con una única transacción persistida coherente; los demás estados no publican ese hash mediante esta lectura. Los importes se mantienen como strings decimales. El GET no devuelve la clave de idempotencia.

Para el claim histórico deben comprobarse los siguientes campos de la respuesta, además de conservar el resto del objeto:

```json
{
  "id": "claim_fc202b4b0f0d453ec3bbbf9781a38add",
  "token_id": "sctest1",
  "token_type": "erc20",
  "campaign_id": "sctest1-pilot-1",
  "amount_wei": "1000000000000000000",
  "status": "confirmed",
  "tx_hash": "0x62e0b19a61329dbbbe33ef3145e8639240f08947f16f2ed295d097e73bc006d7"
}
```

Este ejemplo expresa el resultado esperado del GET; no constituye una captura del servidor 6568. El contrato de consulta no certifica por sí solo que el gas ya esté liquidado: esa aceptación se verifica en la financiación y el audit de mantenimiento.

| HTTP / código | Significado y acción Wallet |
| --- | --- |
| 200 | Resultado existente: conciliar el mismo journal con ID/estado/hash. |
| 400 `invalid_request_key` | Clave ausente o inválida; corregir la lectura del journal, no crear otra clave. |
| 400 `invalid_claim_result_query` / `invalid_address` | Identidad mal formada o ambigua. |
| 404 `claim_not_found` | No hay resultado para esa intención en esa instantánea, o el contexto no coincide. No autoriza otro POST. |
| 503 `claim_unavailable` | Lectura, consistencia o capacidad no disponible; mantener resultado desconocido y reintentar GET de forma acotada. |
| 405 `method_not_allowed` | Sólo GET. |

El GET por claim ID conserva sus códigos históricos. Los códigos de la tabla anterior corresponden específicamente a la nueva ruta por clave.

## 4. POST con commit durable y respuesta incierta

No cambian el cuerpo del POST `/api/v1/claim`, su alias, admisión, claves ni validación de firma.

Cuando sólo falló Enqueue y una lectura confirma que exactamente el mismo claim ya avanzó, Faucet puede devolver HTTP 202 con su estado actual. No significa otro envío.

Cuando se sabe que el claim quedó persistido pero no puede recuperarse su respuesta, 6568 devuelve:

```json
{
  "code": "claim_unavailable",
  "message": "claim committed; recover its existing result",
  "details": {
    "claim_id": "ID_DURABLE_EXISTENTE",
    "outcome": "claim_committed",
    "recovery_required": true
  },
  "request_id": "ID_DE_ESTA_RESPUESTA_HTTP"
}
```

HTTP **503**. Los clientes impl22 que procesan el código existente siguen recibiendo el mismo error normalizado; los nuevos campos son aditivos. Wallet debería guardar `details.claim_id` y consultar por ID. Si no tiene ID, utilizar la clave e intención originales con el nuevo GET. La cancelación de un request sigue sin anunciar éxito; cuando el commit fue conocido puede conservar estos detalles de recuperación.

La ausencia de `details.claim_id` en una falla de transporte o en un HTTP 500 antiguo no prueba que no hubo commit. No borrar el journal ni sustituir la clave por esa ausencia.

## 5. Identificadores que no son equivalentes

- `claim_id`: identificador durable del reclamo, consultable por el GET existente.
- `Idempotency-Key`: identifica la intención original; el nuevo GET la resuelve sin ejecutar el POST.
- `tx_hash`: evidencia de la transferencia; se compara con el hash que devuelve el claim y con la verificación on-chain existente.
- `X-Request-ID` / `request_id`: correlación de una petición HTTP y sus logs. No es una clave persistida de búsqueda de claims. No se añade una ruta que simule resolver el claim por ese campo.

## 6. Cambio mínimo recomendado en Wallet

Conservar los journals impl22, reconocer la respuesta postcommit y añadir el GET por clave como recuperación cuando no se conozca el ID. Mantener el GET por ID existente y comparar token, campaña, beneficiario, importe y hash con la intención original antes de reconciliar el journal. Mostrar por separado estado de transferencia y financiación si la conciliación contable del operador todavía está pendiente.

No hace falta modificar contratos de tokens, desplegarlos otra vez, repetir depósitos, cambiar la firma de challenges ni volver a ejecutar el piloto. El corte no incluye cambios del repositorio Flutter. La validación local y el contrato preciso quedan entregados al equipo Wallet en este documento.
