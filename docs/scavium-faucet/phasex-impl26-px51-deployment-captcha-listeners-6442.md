# SCAVIUM Faucet Impl26 — PX5.1/PX5.2 — CAPTCHA HTTPS y puertos de servicio (6435–6439)

## Bloque funcional ahora integrado localmente

La plantilla `deployment/scavium-faucet.nginx.conf.template` pasa a permitir los recursos HTTPS necesarios de hCaptcha, Turnstile y reCAPTCHA v2 en `script-src`, `frame-src` y `connect-src`. Esto importa porque **nginx oculta el CSP de Go y coloca otro encabezado**: hasta 6434 el widget reCAPTCHA Web podía funcionar contra Go en loopback y fallar en HTTPS público. La plantilla queda sincronizada con `internal/httpapi/security_headers.go` y una prueba focal coteja las dos cadenas.

`scripts/scavium-faucet-deployment-preflight.py` verifica ahora que el CSP público del proveedor CAPTCHA seleccionado tenga las fuentes mínimas y que exista exactamente una asignación canónica de CSP. En caso de falta de script/iframe/conexión, informa `FAIL`; no permite `disabled` ni `dev` en despliegue público. Con `--probe-listeners` (estrictamente opt-in) lee `ss -H -ltn` para comprobar escucha del backend sólo en loopback, RPC configurado en loopback cuando corresponde, ausencia de listeners públicos en puertos RPC/WS/métricas propios (18545/18546/19545) y presencia de HTTPS 443 no-loopback. Falla cerrado ante registros malformados. No escribe servicios ni firewall.

## Comandos para el operador (NO ejecutados aquí sobre el host real)

```sh
python3 scripts/scavium-faucet-deployment-preflight.py \
  --env /etc/scavium-faucet/scavium-faucet.env \
  --nginx /etc/nginx/sites-enabled/scavium-faucet.conf \
  --service /etc/systemd/system/scavium-faucet.service \
  --require-rollover --probe-listeners
# Sólo cuando HTTPS/DNS estén operativos, añadir --probe-live.
sudo nginx -t
sudo systemctl status scavium-faucet --no-pager
sudo ss -H -ltn
sudo ufw status verbose  # o inventario nftables/provider según el entorno
```

Las pruebas focales usan capturas `ss` simuladas y no prueban conectividad desde Internet. El control de firewall **externo**, reglas en el proveedor cloud, IPv4/IPv6, permisos, renovación TLS y certificados reales siguen siendo aceptación del usuario. Si el proxy TLS está en otro host, el contrato de un único nginx local deja de ser aplicable: adaptar arquitectura y verificación antes de declarar PASS.

## Relevancia para PX5.2

Una respuesta HTTPS sin errores CSP, widget funcional y challenge completado en navegador real se deberán validar con claves/proveedores reales. El script no verifica la reputación ni decisión de CAPTCHA; la aceptación de reclamos continúa en el servidor con el adaptador HTTP y validación de IP confiable. Flutter Web/Android no está en este repositorio.
