# SCAVIUM Faucet — Implementación 26 / PhaseX — Contrato Wallet de conciliación por hash (corte DEV 6566)

**Base aplicada:** ZIP acumulativo `scavium-netgen-phaseX.impl26.iter6565.implementado.zip`. **Estado:** implementación DEV; TESTNET continúa 6565 hasta un despliegue Phase30 independiente. **Sin migraciones SQL y sin cambios en el POST 6564.**

## 1. Ruta autenticada nueva

`GET /api/v1/wallet/campaigns/{campaign_id}/funding/deposits/{tx_hash}`

**Alias idéntico:** `GET /api/v1/faucet/wallet/campaigns/{campaign_id}/funding/deposits/{tx_hash}`.

Todos los parámetros de consulta son obligatorios y de cardinalidad **exactamente uno**:

| Parámetro | Tipo | Regla |
| --- | --- | --- |
| `owner_address` | string | Dirección Ethereum de la cuenta propietaria; firma válida. |
| `wallet_challenge_id` | string | Challenge fresco de un solo uso creado con la API Wallet vigente. |
| `wallet_signature` | string | Firma válida del propietario sobre el mensaje de challenge vigente. |
| `asset` | enum string | **`erc20`** o **`scv`**, en minúscula. |
| `{campaign_id}` | path string | ID exacto de campaña, 1–128 caracteres `[A-Za-z0-9_.-]`. |
| `{tx_hash}` | path string | `0x` + exactamente 64 caracteres hexadecimales, no cero. Se normaliza a minúsculas. |

El GET utiliza `VerifyWalletProof` del backend (verifica **y consume** el challenge) y después autoriza al owner de esa campaña en SQLite. Usar un **challenge nuevo por cada GET**, nunca reutilizar el de otro GET o POST. La Wallet no recibe ni utiliza credenciales administrativas. El GET no necesita acceso RPC, ni privada del distribuidor y nunca firma/broadcast transacciones.

### Acreditado al contexto exacto — HTTP 200

```json
{
  "chain_id": "1987374788",
  "campaign_id": "sctest1-pilot-1",
  "token_id": "sctest1",
  "owner_address": "0x22D35D752A4204CC58E3FA93E944A8cceD35c310",
  "asset": "erc20",
  "tx_hash": "0x98280213961bda90705b8d9083940413265bb46e639770b6fd8faef7be984122",
  "status": "credited",
  "credited_amount_wei": "2000000000000000000"
}
```

### Ausencia global comprobada — HTTP 200

```json
{
  "chain_id": "1987374788",
  "campaign_id": "sctest1-pilot-1",
  "token_id": "sctest1",
  "owner_address": "0x22D35D752A4204CC58E3FA93E944A8cceD35c310",
  "asset": "erc20",
  "tx_hash": "0x98280213961bda90705b8d9083940413265bb46e639770b6fd8faef7be984122",
  "status": "not_credited",
  "credited_amount_wei": "0"
}
```

**Los valores del piloto son ejemplos, no constantes de código ni evidencia de un resultado ya observado contra TESTNET 6566.** `chain_id` y `credited_amount_wei` son **strings decimales exactos**. Los demás campos son strings. La respuesta siempre expresa el token, propietario y red de la campaña autorizada; los importes no se convierten a `double`.

## 2. Semántica, autoridad y concurrencia

- La lectura **no** pregunta a la cadena si existe la transferencia. Pregunta al **ledger SQLite autoritativo** si Faucet ya registró **ese hash**. Un receipt on-chain exitoso no implica que haya sido acreditado. Un snapshot RPC posterior caído no elimina el crédito durable.
- El almacenamiento realiza la verificación de owner/campaña/token y la búsqueda **global por hash** en **una sola transacción SQLite read-only**. Verifica que la tabla aún tenga `tx_hash TEXT PRIMARY KEY NOT NULL` como clave primaria global; hace una consulta case-insensitive que detecta variantes duplicadas. Ante inconsistencia o error: **503**, no `not_credited`.
- La fila encontrada sólo devuelve `credited` si coinciden campaña, token, asset, propietario y Chain ID. El importe debe ser entero positivo uint256 válido y la evidencia persistida debe tener estructura coherente. No exige que el distribuidor actual sea el mismo del crédito histórico, pues la rotación no borra un crédito durable ya aceptado.
- Hash registrado en **otra campaña, otro propietario, otro asset o otra cadena**: **409** genérico, sin revelar la identidad ajena. El owner debe poseer *su propia* campaña antes de buscar globalmente; campaña ajena/inexistente es siempre 404.
- `not_credited` significa *ausencia en esa instantánea SQLite concreta*, **no** reserva el hash, no constituye autorización para acreditar, no garantiza que otra petición no esté escribiendo después. El POST vigente mantiene atomicidad y unicidad global de forma independiente.
- El único efecto persistente de este GET puede ser **consumir el challenge**. No hay INSERT/UPDATE/DELETE en depósitos, reservas, claims ni campañas; no hay saldo agregado inferido.
- Para un `credited_chain_snapshot_pending` recibido previamente por POST, consultar este endpoint con un challenge nuevo: `credited` confirma la atribución durable aunque `GET funding` (con RPC) siga degradado. Evitar toda repetición ciega.
- El endpoint **no** revalida canonicalidad ni finality on-chain porque consulta sólo registros ya acreditados. Esas verificaciones siguen siendo obligatorias **en el POST**, bajo 6565, antes de todo INSERT.

## 3. Errores HTTP definitivos

| HTTP | Código backend | Interpretación / comportamiento Wallet |
| --- | --- | --- |
| 200 | `status=credited` | Coincide exactamente el ledger autorizado; conciliar journal con importe. |
| 200 | `status=not_credited` | No hay fila global para ese hash en esa lectura consistente; Wallet puede mantener `submittedUnknown` hasta autorización expresa de un nuevo POST normal. |
| 400 | `invalid_funding_reconciliation` | Hash, asset o ruta inválidos/ambiguos. |
| 400 | `invalid_wallet_proof_query` o `invalid_owner_address` | Consulta de identidad mal formada o parámetros faltantes/duplicados. |
| 401 | `invalid_wallet_proof` | Challenge/firma inválida, caducada o reutilizada. Crear challenge nuevo. |
| 404 | `campaign_not_found` | Campaña inexistente, fuera del contexto o no perteneciente a la cuenta firmante. No se expone metadata ajena. |
| 409 | `funding_deposit_attribution_conflict` | Hash registrado bajo otro contexto (incluido asset/cadena). No revelar el contexto de conflicto ni permitir reintento de crédito a ciegas. |
| 503 | `campaign_funding_unavailable` | SQLite no permite lectura autoritativa, estructura inconsistente, clave primaria ausente, adaptador no disponible u otra indisponibilidad. Estado **desconocido**, nunca ausencia. |
| 503 | `wallet_proof_unavailable` | Error de almacenamiento/procesamiento de proof (previo a la lectura financiera). |
| 405 | `method_not_allowed` | Sólo GET; cabecera `Allow: GET`. |

El servicio HTTP genera un `request_id`/`X-Request-ID`. Los diagnósticos internos `funding deposit reconciliation diagnostic 6566` sólo registran un ID validado, una clase cerrada de causa y duración; jamás firmas, challenges, URL completa, hash, direcciones, error bruto ni credenciales. Conservan los códigos de error previos de proof 6560. Privacidad por omisión en 404 y 409.

**Contrato POST conservado íntegro:** `POST /api/v1/wallet/campaigns/{id}/funding/deposits`, con `owner_address`, `wallet_challenge_id`, `wallet_signature`, `asset`, `tx_hash`, `policy_revision` y `policy_expires_at` según 6564. La firma y política para POST se renuevan. POST sigue validando canonicalidad Besu/QBFT, recibo, firma, propietario, contrato, destinatario activo, importe, confirmaciones y unicidad atómica. La consulta GET **no** crea permisos para POST ni automatiza acreditaciones.

## 4. Pruebas focalizadas / aceptación

El runner `scripts/check-impl26-functional-6566.sh` ejecuta dos pasadas predeterminadas (configurables por `FOCUSED_PASSES=1|2`, `GO_TEST_TIMEOUT=180s`) y valida:

- HTTP/SQLite real para ERC-20 y SCV: owner correcto, ausencia autoritativa, registro existente, monto exacto, challenge consumido, 401 firma mala/replay, 404 owner/campaña, 409 asset/cadena/otras campañas y otros propietarios, 400 hash/asset inválidos, alias, métodos.
- Fallo de almacenamiento => 503 sin falsos negativos; tabla sin clave primaria, hash duplicado por cambios de mayúsculas, fila inconsistente => fail-closed.
- Lecturas concurrentes con crédito atómico: estados coherentes en snapshot, crédito final único, ninguna escritura financiera del GET; rechazo al duplicar POST.
- Caso de `201 credited_chain_snapshot_pending` utilizando POST genuino de prueba y RPC sintético: el GET por hash recupera el crédito durable sin RPC.
- Regressiones 6565 de canonicalidad ERC-20/SCV y guardia, 6564 de contrato y política, 6562 de ledger, Python de SHA/historia/EXDEV y compilación Faucet. **No suite general**.

**El fixture de la transferencia de SCTEST1 usado en la documentación identifica evidencia observada; los tests de crédito ejecutan operaciones sintéticas/SQLite en DEV y no vuelven a transferir fondos TESTNET.** Los resultados de las ejecuciones concretas quedan en `SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6566.log`.

## 5. Primera aceptación TESTNET (después de autorización de despliegue separada)

1. Aplicar y validar 6566 en DEV. **No desplegar ni acreditar automáticamente.**
2. Mediante autorización independiente, desplegar el nuevo binario con Phase30, backup, rollback y smoke. Confirmar SHA del proceso activo y estado de SQLite; mantener campaña deshabilitada.
3. Desde Wallet impl21.3, con el owner real y **nuevo** challenge, ejecutar sólo el GET por hash original `0x98280213961bda90705b8d9083940413265bb46e639770b6fd8faef7be984122`, `asset=erc20`.
4. Resultado esperado **según última evidencia SQLite proporcionada (0 acreditaciones)**: HTTP 200 `not_credited`, importe `0`. Si hay 409/503, detenerse y correlacionar request ID; si hay 200 `credited`, conciliar sin repetir crédito.
5. Conservar journal confirmado/submittedUnknown y el recibo original; **NO** retransmitir 2 SCTEST1. Tras una **autorización posterior y expresa**, el POST normal podrá presentar el **mismo hash**, con política, proof y challenge nuevos. Nunca editar SQLite a mano.
6. Crédito SCV, activación y reclamos siguen **fuera** de esta aceptación y requieren autorizaciones separadas.

El `not_credited` de GET, aun siendo una prueba operacional útil, no equivale a aprobación para ejecutar POST.
