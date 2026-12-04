# Implementacion 26 - PX5.1: preflight de despliegue proxy / roles

**Estado:** preflight automatizado y prueba de endpoint opcional implementados. El firewall, TLS y el despliegue operativo siguen siendo responsabilidad de infraestructura.

## Verificacion sin cambios en el sistema

Ejecutar sobre el host de despliegue, desde el arbol del repositorio:

```sh
python3 scripts/scavium-faucet-deployment-preflight.py \
  --env /etc/scavium-faucet/scavium-faucet.env \
  --nginx /etc/nginx/sites-enabled/scavium-faucet.conf \
  --service /etc/systemd/system/scavium-faucet.service \
  --require-rollover
```

Lee solo los tres archivos y emite JSON con `PASS`/`FAIL`. No imprime valores de variables de entorno. Detecta bind no loopback, mismatch nginx/backend, XFF no anexado, confianza proxy demasiado amplia, roles indistinguibles, permisos systemd insuficientes, ausencia de HTTPS y falta de claves publicas para coexistencia PX5.3.

## Smoke opt-in despues del despliegue

Agregar `--probe-live` **solo** cuando el servicio, TLS y DNS ya estan desplegados. Hace `GET` sin credenciales hacia `/health` y `/ready` por HTTPS con validacion TLS estandar, sin aceptar redirecciones. Resultado HTTP `200` en ambos es condicion necesaria pero no suficiente.

La ejecucion estatica y la simulacion local de los probes no prueban conectividad real, configuracion firewall, permisos de archivos, estado de systemd, renovacion ACME, politica de roles en trafico productivo ni la ruta RPC. Completar despues con `nginx -t`, `systemd-analyze verify`, controles de firewall/rutas y E2E HTTP desde distintos origenes. Nunca aplicar cambios de firewall por este script.

## Alcance y seguridad

- El analizador usa un subconjunto deliberadamente estricto del formato EnvironmentFile y las directivas de los templates del proyecto; para configuraciones nginx expandidas con `include` u otras topologias, auditar manualmente y extender el contrato antes de declarar PASS.
- Todos los role tokens deben ser distintos y al menos de 16 caracteres (esto es un umbral de preflight, no garantia de entropia).
- `--require-rollover` exige solamente material PUBLICO; pruebas de firmas corresponden al CLI PX5.3 en equipo independiente.
- Evitar entregar JSON del preflight como sustituto de pruebas reales sobre seguridad de red.
