# SCAVIUM Faucet Impl26 — PX5.2 — CAPTCHA y proof-IP en Web/HTTPAPI (6432)

## Contrato implementado localmente

- La Web embebida obtiene `captcha_provider` y `captcha_site_key` desde `/api/v1/config`; soporta `disabled`, `dev` (solo pruebas), hCaptcha, Turnstile y **reCAPTCHA v2 checkbox**. Para reCAPTCHA v2 carga el script oficial con renderizado explícito y envía el token por JSON en `captcha_token` a `POST /api/v1/claim` bajo la clave de idempotencia existente. El token se borra al vencer y se reinicia después de la respuesta del reclamo.
- HTTPAPI extrae `RemoteIP` exclusivamente del peer de la conexión, o del último salto `X-Forwarded-For` cuando el peer coincide **exactamente** con la IP del **único** proxy de confianza configurado; no confía en cabeceras enviadas directamente por el usuario. Ante cadena XFF inválida, se repliega al peer.
- El servicio persistente verifica token mediante el adaptador HTTP CAPTCHA seleccionado; `remoteip` transmitido al proveedor es la IP calculada **en el servidor**, nunca una IP propuesta en el JSON del navegador. La respuesta del proveedor no concede autorización de pago: siguen ejecutándose los controles de claim existentes.
- La CSP limita scripts/frames externos a los dominios de hCaptcha, Turnstile y reCAPTCHA, manteniendo el resto de cabeceras defensivas.

## Configuración y ensayo

En entorno real: HTTPS y dominios autorizados en la consola del proveedor, site key pública y secreto **solo en servidor**. Para reCAPTCHA usar claves compatibles con **v2 checkbox**, no Enterprise ni v3 (se requieren contratos distintos). `SCAVIUM_FAUCET_CAPTCHA_PROVIDER=recaptcha`, `SCAVIUM_FAUCET_CAPTCHA_SITE_KEY` y `SCAVIUM_FAUCET_CAPTCHA_SECRET` deben configurarse coherentemente; `SCAVIUM_FAUCET_CAPTCHA_VERIFY_URL` solo si hace falta sobrescribir el endpoint oficial. **Nunca** activar `dev`/`dev-bypass` en producción.

Ejecutar pruebas focales:

```sh
node scripts/impl26/test-public-captcha-recaptcha-6430.cjs
GOPROXY=off go test -count=1 -run '^TestClaimCaptchaTrustedProxyPipeline6431$' ./cmd/scavium-faucet/internal/httpapi
```

En despliegue controlar topología y configuración de `TrustedProxy`, reglas de firewall que impidan acceso directo a la interfaz de backend, y que nginx añada/normalice XFF desde un peer verificable. Si hay varias capas proxy, no configurarlas como una cadena confiable automáticamente: definir un único salto terminal conocido y verificar encabezados con pruebas reales. Validar expiración, rechazo, reintento idempotente y cookies/navegador según proveedor.

## Faltantes para cierre de PX5.2

Integración externa de Flutter Web/Android (fuentes no incluidas en `scavium-netgen`), wallet/navegador real, claves y API CAPTCHA reales, despliegue nginx/TLS y validación E2E real con cobertura de abuso/IPv4/IPv6. El contrato local es una capacidad **integrada y ensayada**, no evidencia de esos escenarios productivos.
