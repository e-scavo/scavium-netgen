# PX5.1 - Aceptacion segura de roles despues de desplegar 6519+

**Objetivo:** comprobar roles realmente cargados por el proceso systemd sin exponer claves ni modificar DB, claims, worker, chain, nginx o config.

## Precondiciones

1. Confirmacion del operador de que **6519 o posterior** fue aplicado DEV y desplegado TESTNET mediante Phase30 planificado con backup y rollback. NO ejecutar el script 6520 sobre binario 6518: `/api/v1/admin/whoami` aun no existe.
2. Servicio `scavium-faucet.service` active, backend en `127.0.0.1:18080` y permiso `sudo` para leer `/proc/$(systemctl show -p MainPID --value scavium-faucet.service)/environ` **sin mostrar ni copiar su contenido**.
3. Resolver primero el alcance: roles opcionales separados o administrador unico. **No se crean operator/viewer automaticamente.** Toda configuracion exige procedimiento de cambios y secretos independiente.

## Comando desde DEV, SOLO despues del despliegue aprobado

```bash
scp scripts/accept-impl26-px51-roles-readonly-6520.py usuario@faucet.testnet.scavium.network:/tmp/
ssh -tt usuario@faucet.testnet.scavium.network \
  'sudo python3 /tmp/accept-impl26-px51-roles-readonly-6520.py'
```

- `PASS` / codigo 0: tres identidades admin/operator/viewer autenticadas y con la identidad declarada.
- `PARTIAL` / codigo 2: admin autenticado pero uno o ambos roles opcionales ausentes. No es fallo de seguridad demostrado, ni prueba de separacion operativa completa.
- `FAIL` / codigo 1: ausencia admin, anonimo/token incorrecto aceptados, rol equivocado, endpoint no disponible o fallo de transporte.

El script **nunca** imprime tokens: solo estados y roles; procesa el entorno del proceso, no `systemctl cat`, un env de ejemplo ni otro archivo de secretos. No usa conexiones hacia Internet ni proxy externo. Todas las solicitudes HTTP son GET loopback a `/api/v1/admin/whoami`.

## Limites de la evidencia

- Valida identidad de autenticacion de cada rol, **NO autorizacion de escritura real**, pues tal demostracion exigiria mutaciones; las pruebas `TestAdmin5418RouteRoleDenialMatrix` y el contrato admin `RoleAllowsRequest` cubren las denegaciones sobre el router en memoria.
- No certifica XFF, TLS, firewall ni borde externo por si solo (aceptaciones separadas ya informadas por operador).
- No cambia el status de PX5.1 a cerrado hasta contrastar la matriz general y documentar la decision de alcance.
