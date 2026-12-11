# SCAVIUM Faucet — Implementación 26 / PhaseX — Contrato de admisión Wallet, corte 6567

Fecha: 2026-12-11. Base única: ZIP completo aplicado 6566, SHA256 `270cba01c40a83d2f2aaf54a4f74ea670580500da91d027d779320509767068d`. API financiera 6564/6565/6566 preservada.

## 1. Objetivo y límite de confianza

Permitir que Wallet Desktop y Android soliciten reclamos con firma de la **dirección receptora**, sin resolver CAPTCHA, cuando el operador habilite expresamente esa modalidad API. El propietario de la campaña y el reclamante pueden ser diferentes. La campaña, financiación y permisos mantienen sus controles existentes.

La firma EVM demuestra control de una dirección. No demuestra presencia humana, cliente oficial, plataforma ni identidad única por persona. No se autoriza por User-Agent, fingerprint, nombre de aplicación o encabezado de plataforma. No hay atestación nativa en este corte.

**Wallet Web y el frontend público siguen usando CAPTCHA.** El backend rechaza la modalidad firmada nueva cuando existe cualquier encabezado `Origin` (también vacío o `null`) o `Sec-Fetch-*`. Es un veto adicional, no una prueba positiva de cliente nativo. Su ausencia no basta: siempre hacen falta política explícita y prueba criptográfica válida. Un proxy/cliente puede eliminar estos indicios; por ello NO se garantiza una exclusión universal de navegadores mediante este filtro. No retirar esos encabezados del proxy Faucet para eludirlo. La garantía de plataforma requeriría una atestación independiente, expresamente diferida.

## 2. Configuración del operador

Nueva variable de entorno, leída al arrancar:

```dotenv
SCAVIUM_FAUCET_CLAIM_ADMISSION_POLICY=captcha
```

Valores exactos:

| Valor | Nuevos reclamos |
| --- | --- |
| Ausente / `captcha` | Flujo anterior: se aplica el proveedor CAPTCHA configurado; Wallet Proof sigue siendo opcional cuando ya lo era. No hay excepción automática por adjuntar firma. |
| `captcha_or_wallet_proof` | Conserva el flujo anterior y habilita la modalidad API `wallet_proof` explícita, con verificación criptográfica y escritor atómico. |
| Cualquier otro valor | Configuración inválida: el arranque validado falla. Un constructor interno no validado tampoco concede admisiones nuevas con esa política. |

Habilitación prevista para TESTNET, **sólo después de autorizar configuración/despliegue**:

```dotenv
SCAVIUM_FAUCET_CLAIM_ADMISSION_POLICY=captcha_or_wallet_proof
```

No cambia `SCAVIUM_FAUCET_CAPTCHA_PROVIDER`, site key, secret, política de riesgo ni cuotas. Conservar `turnstile` y sus credenciales operativas. No usar `CAPTCHA_PROVIDER=disabled` como solución. Los valores antiguos `disabled`/`dev` siguen existiendo para sus usos históricos; 6567 no los activa. El ejemplo distribuido mantiene la nueva variable en `captcha`.

La política no se cambia desde Wallet ni desde un encabezado. Se requiere reinicio supervisado para cargar un cambio de entorno. Este incremental no aplica la variable al VPS ni reinicia servicios.

## 3. Descubrimiento público de capacidades

`GET /api/v1/config`, alias `GET /api/v1/faucet/config`.

Se conservan todos los campos anteriores, incluido el tipo anterior de `chain_id`, `captcha_provider` y `captcha_site_key`. Se agrega `claim_admission`:

```json
{
  "captcha_provider": "turnstile",
  "captcha_site_key": "PUBLIC_SITE_KEY",
  "claim_admission": {
    "version": "6567",
    "policy": "captcha_or_wallet_proof",
    "default_mode": "captcha",
    "signed_api_enabled": true,
    "signed_api_mode": "wallet_proof",
    "signed_api_requires_wallet_proof": true,
    "web_captcha_required": true,
    "browser_requests_must_use_captcha": true,
    "platform_attested": false
  }
}
```

Es un fragmento ilustrativo. `signed_api_enabled` sólo es `true` si la política coincide y el servicio persistente expone tanto lectura de challenges como escritura atómica de proof+reclamo. El adaptador de desarrollo en memoria no anuncia ni concede esta modalidad; conserva su comportamiento anterior para los modos anteriores.

`web_captcha_required` refleja si el proveedor configurado exige CAPTCHA (`turnstile`, `hcaptcha`, `recaptcha` o `dev`), no el saldo ni la disponibilidad de la campaña. Una capacidad publicada no garantiza admisión: siguen existiendo estado operativo, caducidad de proof, campañas, cuotas y fondos. Una política puede haber cambiado entre descubrimiento y envío.

**Wallet debe fallar cerrado ante campos ausentes, tipos inesperados, versión/política/modo desconocidos, `signed_api_enabled=false` o error al obtener config.** No deducir una excepción de `captcha_provider`, de un 404/503 ni de una plataforma declarada. Puede mantener el flujo CAPTCHA soportado o informar que esa instancia todavía no admite el flujo nativo. No ocultar la indisponibilidad como permiso para enviar sin CAPTCHA.

## 4. Solicitud de reclamo

Endpoint preservado: `POST /api/v1/claim`, alias `POST /api/v1/faucet/claim`.

`Content-Type: application/json`. Mantener una `Idempotency-Key` por intención de reclamo; no regenerarla automáticamente después de una respuesta incierta. Los campos anteriores no cambian. Nuevo campo opcional:

| `admission_mode` | Significado |
| --- | --- |
| Omitido, cadena vacía o `captcha` | Recorrido anterior por CAPTCHA; no existe excepción implícita aunque haya firma. |
| `wallet_proof` | Solicita la modalidad API autenticada; exige habilitación del servidor, transporte permitido y proof válida. |
| Otro valor, mayúsculas o espacios añadidos | HTTP 400 `invalid_claim_admission_mode`. |

Ejemplo de estructura (los placeholders no son credenciales ejecutables):

```json
{
  "address": "RECIPIENT_ADDRESS",
  "token_id": "sctest1",
  "campaign_id": "sctest1-pilot-1",
  "admission_mode": "wallet_proof",
  "wallet_challenge_id": "FRESH_CHALLENGE_ID",
  "wallet_signature": "SIGNATURE_OF_EXACT_SERVER_MESSAGE",
  "fingerprint": "EXISTING_CLIENT_FINGERPRINT"
}
```

No es necesario enviar `captcha_token` en ese modo. La mera presencia de `admission_mode`, `User-Agent: SCAVIUM`, `X-Platform`, `X-Scavium-Wallet` o cualquier texto equivalente no concede acceso. Los campos JSON desconocidos siguen las validaciones anteriores.

Obtener el challenge con `POST /api/v1/wallet/challenge` (y su alias existente), indicando la dirección del **receptor del reclamo**. Firmar exactamente el mensaje retornado con el mecanismo personal-sign/EIP-191 ya utilizado por Wallet. No reconstruirlo ni modificarlo. No introducir llaves administrativas ni cambiar el formato del mensaje, vigencia o firmas existentes. Este corte no añade firma de payload ni atestación de chain/plataforma al mensaje histórico.

## 5. Garantías de admisión y atomicidad

1. Recuperación idempotente existente, validaciones de dirección/identidades, estado Faucet, token, blocklist y financiación/campaña conservadas.
2. En modo nuevo: comprobar política/capacidad/transporte y verificar firma, dirección, challenge vigente y no consumido antes de omitir CAPTCHA. Esa comprobación sólo lee.
3. Mantener evaluación de riesgo/honeypot, cooldown, cuotas de IP/address/fingerprint y todas las restricciones de negocio. La cuota de challenges no reemplaza estas cuotas.
4. Revalidar proof al final. El escritor SQLite revalida consumo único, expiración y controles financieros al crear el reclamo.
5. Consumo del challenge, inserción del reclamo y reservas se confirman juntos. Un fallo transaccional revierte todo. No se usa un `VerifyWalletProof` consumidor anticipado para conceder la excepción.
6. No existe fallback de firma inválida hacia una excepción ni una vía que acepte la ausencia de CAPTCHA como prueba.

**Idempotencia:** recuperar con la misma clave e identidad un reclamo ya durable no es una admisión nueva. Puede recuperar el mismo resultado con una proof ya consumida o después de deshabilitar la modalidad, conforme al contrato anterior. Una clave distinta con la misma proof no puede crear un segundo reclamo. La clave tampoco puede reutilizarse para otra dirección/token/campaña.

La creación y el encolado no son la transferencia on-chain. HTTP 202 no prueba un pago; conservar el seguimiento/reconciliación de reclamos ya existente.

## 6. Respuestas y manejo de errores

Se mantiene el envelope `code`, `message`, `details`, `request_id`. No se devuelve firma, challenge ni credencial.

| HTTP | `code` / detalle relevante | Wallet |
| --- | --- | --- |
| 202 | Respuesta de claim anterior, ID estable | Persistir/reconciliar journal; consultar estado de pago. |
| 400 | `invalid_claim_admission_mode` o validación anterior de JSON/address/key | Corregir contrato; nunca degradar automáticamente la política. |
| 403 | `claim_rejected`, `details.reason=wallet_proof_admission_disabled` | Actualizar config; la habilitación es del operador. |
| 403 | `claim_rejected`, `details.reason=captcha_required_for_browser` | Usar CAPTCHA en Web; no retirar encabezados para saltar el veto. |
| 403 | `claim_rejected`, razones existentes `wallet_proof_incomplete`, `invalid_wallet_signature`, `wallet_signature_mismatch`, `invalid_wallet_challenge` | No admitir; pedir challenge nuevo sólo tras resolver el contexto. Una proof mal formada no se consume. |
| 403 | `origin_not_allowed` | Mantener allowlist/origen configurado; no inferir ausencia de CAPTCHA. |
| 422 | `captcha_failed` | CAPTCHA anterior falló/faltó; se conserva su contrato. |
| 429 | `rate_limited`, `daily_budget_exceeded` | Respetar límites/espera; nunca cambiar de clave para evadir cuota. |
| 429 | `wallet_challenge_rate_limited` + `Retry-After` | Posponer emisión de challenge; no hacer bucles automáticos. |
| 503 | `faucet_unavailable`, razón `wallet_proof_admission_unavailable` o `invalid_claim_admission_policy` | Indisponibilidad/configuración; no es una exención ni un pago rechazado definitivamente. |
| 503 | `wallet_challenge_unavailable` / `claim_unavailable` por cancelación | Preservar journal y reconciliar incertidumbre. |
| 500 | `claim_unavailable` en fallos previos existentes del pipeline | Resultado puede ser incierto; conservar clave y recuperar antes de otra intención. |

Las pruebas de claims usan 403 para proof inválida, conforme al contrato anterior del endpoint de claims. No confundirlo con los 401 de APIs de propietario. Los rechazos financieros anteriores y sus motivos sanitizados no se amplían en 6567.

**Caso postcommit existente:** SQLite puede confirmar claim+challenge y fallar después al encolarlo con BUSY/LOCKED. Se conserva el error previo 500 y la recuperación por la misma clave. No interpretar todo 500 como ausencia de reclamo ni volver a enviar con una nueva clave. La concurrencia focal verifica exactamente un reclamo durable y su recuperación. Asimismo, el rechazo histórico por crédito de gas insuficiente conserva su respuesta previa; no se modifica el contrato financiero para este corte.

## 7. Protección del endpoint de challenges

Ambos alias comparten una guardia antes de asignar un challenge:

- 60 intentos POST por IP en una ventana de 60 segundos.
- 600 intentos admitidos por la guardia global por instancia HTTP y ventana de 60 segundos.
- Hasta 4096 entradas IP; mutex, limpieza de expirados y rechazo al agotarse capacidad, sin expulsar claves activas.
- IP del peer normalizada por `iputil.RealIP` y proxy explícitamente confiable; XFF de un peer no confiable no concede IPs nuevas. Identidades inválidas comparten un bucket.
- Los POST que pasan la guardia cuentan aunque falle después JSON/origen/backend. GET/OPTIONS no emiten challenges ni consumen esta cuota.
- HTTP 429 `wallet_challenge_rate_limited`, `Retry-After` en segundos enteros, mínimo 1.

Son ventanas fijas por proceso, no cuotas distribuidas. Pueden admitir ráfagas próximas al cambio de ventana; recrear el handler/reiniciar el proceso reinicia sus contadores. El despliegue actual tiene una VPS Faucet. Se conservan límites del proxy y controles de claims. No hay cuota previa por dirección porque una solicitud no autenticada podría bloquear a una víctima nombrando su address. La tasa de emisión no equivale a una política de retención SQLite: no se purgan históricos ni se añade migración.

## 8. Instrucciones al chat Wallet

Trabajar sobre la Wallet aceptada Phase10 impl21.3.1; fuente Faucet 6567 como contrato, repositorios separados.

- Desktop/Android: consultar config y usar el nuevo modo sólo con política/versiones conocidas y capacidad afirmativa. Conservar fingerprint, challenge nuevo, firma del receptor e idempotencia existente.
- Web: mantener CAPTCHA, omitir `admission_mode` o usar `captcha`. No usar el modo firmado nuevo aunque la capacidad API esté habilitada. No modificar la política mediante User-Agent, Origin ni cabeceras de plataforma.
- Preservar journals y el flujo financiero 6564/6565/6566. Financiación y activación del piloto ya fueron informadas como completadas; no recrearlas.
- Pruebas focales con servidor mock: default, opt-in, política desconocida, Web, challenge 429, proof rechazada, resultado incierto y recuperación por misma clave.

## 9. Aceptación operativa posterior

Este corte no despliega ni reclama. Tras autorización independiente: Phase30 habitual, backup, SHA real de `/proc/PID/exe`, health/ready y consulta de config. Con política por defecto, confirmar `signed_api_enabled=false` y CAPTCHA intacto; tras habilitación supervisada, confirmar `true` con `captcha_provider=turnstile` y `web_captcha_required=true`.

Sólo con autorización expresa para el primer reclamo real, Wallet Desktop/Android usa una cuenta reclamante distinta del propietario, campaña piloto existente y una clave de idempotencia persistente. Verificar claim, tx/receipt canónico, movimiento ERC-20 y consumos de token/gas mediante los mecanismos anteriores. No volver a transferir depósitos ya completados ni modificar SQLite manualmente. No se incluyen comandos que ejecuten ese reclamo en esta entrega.

## 10. Evidencia local y limitaciones

Tests nuevos de config, capacidad/adaptadores, HTTP firmado, ERC-20 financiado, defaults/Web, proof inválida/expirada/reutilizada, rollback, concurrencia, logs y emisión limitada. Regresiones focales de CAPTCHA/proxy, idempotencia, SQLite, contratos financieros y canonicalidad Besu/QBFT. Verificación SHA histórica y copias reales entre filesystems. Consultar el log incluido y el log de aplicación limpia externo para comandos y resultados efectivos. No se ejecutan suites integrales, servicios CAPTCHA reales, RPC remotos, sender ni operaciones en TESTNET/Mainnet.
