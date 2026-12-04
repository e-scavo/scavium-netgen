# SCAVIUM Faucet — PX5.1/PX5.2 — Ensayos completos de proxy TLS local — corte 6451

## Dos recorridos independientes ejecutados

1. Go `TestPublicHTTPSProxyCaptchaClaimAndResume6443`: levanta HTTPAPI con SQLite temporal, fake CAPTCHA HTTP verificable y servidor público TLS `httptest`. El `ReverseProxy` **simula** el contrato nginx de reenvío XFF/`X-Real-IP` y observa configuración Web, asset `faucet.js`, rechazo de CAPTCHA incorrecto, registro de claim, idempotencia/resume y consulta de estado. Un XFF falso antepuesto NO reemplaza el IP real que se envía al validador. No usa proveedor CAPTCHA real ni browser.
2. Python `scripts/impl26/test-nginx-proxy-live-6447.py`: levanta el ejecutable **nginx auténtico** con la plantilla de producción del repositorio, cambiando temporalmente sólo puertos/bind, certificados auto-firmados locales y upstream falso. Prueba `nginx -t`, handshake TLS local, `proxy_set_header` efectivo, CSP público único, ocultación de CSP del upstream y fuentes Web de hCaptcha, Turnstile y reCAPTCHA. Los servicios se detienen al finalizar y no se modifica nginx/systemd/firewall instalado. Si faltan binarios nginx/openssl, devuelve SKIP explícito; en este corte **PASS**, no SKIP.

Una primera ejecución del segundo test falló porque el *fixture* Python buscaba `X-Real-Ip` en vez del `X-Real-IP` recibido. Se corrigió el verificador y se repitió: **PASS**, sin cambio en la plantilla productiva.

## Aceptación aún necesaria

- En la infraestructura de destino: preflight `scavium-faucet-deployment-preflight.py`, nginx `-t`, TLS/CA reales, firewall anfitrión/cloud, roles, puertos y confianza XFF en conexiones externas. La prueba local sólo usa loopback.
- Con navegador y wallet reales: EIP-1193/EIP-6963, proof wallet, CAPTCHA configurado con claves válidas y una petición firmada sin bypass; verificar IP cliente real y rate-limits a través del proxy real.
- Flutter Web y Android son componentes externos a este repositorio: confirmar integración contractual y E2E allí.

**PX5.1 y PX5.2 avanzaron en integración local, pero no están cerrados al 100%.** No sustituir pruebas operativas reales por estas fixtures.
