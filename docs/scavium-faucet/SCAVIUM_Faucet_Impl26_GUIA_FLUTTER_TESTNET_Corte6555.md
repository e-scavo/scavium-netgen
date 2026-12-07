# SCAVIUM Faucet Impl26 — Puente operativo para Wallet Flutter inicial (corte 6555)

**Objetivo acordado:** avanzar en Wallet Flutter EN PARALELO a los cierres Testnet del Faucet; no subordinar la wallet a la totalidad de PX1/PX5.4 ni a las aceptaciones futuras de Mainnet. Este ZIP `scavium-netgen` NO contiene un proyecto Flutter (`pubspec.yaml`/fuentes `.dart`): se entrega una prueba segura y reutilizable de interfaz pública, **no** cambios de Dart, compilación Flutter ni una wallet funcional nueva.

## Contrato público REAL del Faucet (fuentes del repositorio)

Fuente: `cmd/scavium-faucet/internal/httpapi/handler.go`, `cmd/scavium-faucet/internal/faucet/service.go`, `cmd/scavium-faucet/internal/frontend/web/static/`.

- `GET /health` → `status: ok`.
- `GET /ready` → `status: ok` cuando los checks declarados responden, sino HTTP 503; no reemplaza pruebas de pago.
- `GET /api/v1/config` → `network_name`, `chain_id`, `symbol`, `dry_run`, `tokens`, `captcha_provider`, `explorer_tx_url`, `wallet_public_rpc_url` **opcional**. Chain ID Testnet `1987374788` (`0x7674eec4`). No usar `RPCURL` de operación/firmado como RPC público de wallet.
- `GET /api/v1/status` → `status`, `network_name`, `symbol`, `dry_run`.
- `GET /api/v1/tokens` → `{ "tokens": [ {"id", "symbol", "type", "decimals", "amount_wei", ...} ] }`, cantidades en wei como cadenas. No convertir montos de 18 decimales a `double`.
- `GET /api/v1/address/{address}/status` y `GET /api/v1/address/{address}/history?limit=...&offset=...` → elegibilidad y consulta histórica. El historial es un recurso público de dirección, pero las direcciones personales **NO** se consultan en el preflight general.
- `GET /api/v1/claim/{id}` → seguimiento de un reclamo existente. No reutilizar IDs de otros usuarios ni automatizar pagos.
- `POST /api/v1/wallet/challenge`, `POST /api/v1/claim`: requieren diseño de firma/consentimiento, controles de origen, captcha si está habilitado e `Idempotency-Key` estable por intento lógico. **FUERA del preflight y de esta entrega:** no ejecutar solicitudes de pago, challenge, envío o firma como parte de pruebas de interoperabilidad inicial.

## Verificación pública, sin cambios de TESTNET

1. En DEV, después de aplicar el incremental y validar pruebas focales:

```bash
python3 scripts/impl26/check_flutter_testnet_public_6553.py --plan
```

2. Tras revisión y autorización operativa, se puede ejecutar solo lectura contra el host **fijo** `https://faucet.testnet.scavium.network`:

```bash
python3 scripts/impl26/check_flutter_testnet_public_6553.py \
  --execute --confirm READ_PUBLIC_TESTNET_FLUTTER_6553
```

La acción hace **exactamente cinco GET**: health, ready, config, status, tokens; TLS verificado, origen fijo, sin proxy, redirects, cookies, tokens, credenciales, env ni direcciones. Timeout y tamaño de respuesta limitados. No almacena los cuerpos. Su `PASS` **no prueba** una wallet Flutter, el historial específico de un usuario, firma, claim, RPC wallet ni mainnet. Si da FAIL, conservar el resultado sin secreto; investigar compatibilidad, NO ajustar producción ni cambiar payloads automáticamente.

## Primer alcance mínimo Flutter (siguiente trabajo CON el repositorio Flutter)

- Restaurar/crear wallet con almacenamiento seguro y consentimiento explícito; asegurar gestión de claves antes de cualquier envío.
- Seleccionar Testnet, detectar Chain ID y RPC público correcto, mostrar saldo SCAV y últimas transacciones mediante interfaces EVM existentes.
- Enviar y recibir SCAV con validación de destinatario, gas, nonce, confirmaciones, enlaces Explorer; pedir confirmación antes de firmar.
- Integrar Faucet de forma progresiva: visualización de tokens/estado/eligibilidad/historial, luego solicitud controlada con nonce/idempotencia/consentimiento/captcha; un pago ya aceptado en Testnet NO necesita repetirse para la nueva herramienta.
- Comprobar builds y compatibilidad real Android/iOS/Web según plataforma de la wallet; NO afirmar realizadas hasta recibir fuentes y correr sus pruebas.

## Límites / próxima entrada necesaria

Para realizar **cambios reales en Flutter** es necesario su proyecto actual (ZIP/git ref con `pubspec.yaml`, `lib/`, configuración y tests, sin keystores, seed phrases, archivos `.env` o secretos). Hasta disponer de ese código, el Faucet puede evolucionar por separado y este preflight evita bloquear la etapa inicial de Wallet por la segunda VPS Faucet o por una inexistente SQLite legacy.
