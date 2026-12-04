# SCAVIUM Faucet — Implementación 26 — HANDOFF Corte6488.5

**Última base aplicada en repositorio confirmada:** 6488.3. **VPS en versión previa** (binario directo; no confundir). Nuevo diferencial correctivo 6488.4–6488.5 únicamente sobre 6488.3; código Go de Faucet no cambia. Próximo 6489 tras aceptación. Mantener política de cierre funcional de hitos antes que hardening marginal.

## Inventario real informado por operador

- Dominio testing: `https://faucet.testnet.scavium.network`, chain ID `1987374788`.
- Servicio `scavium-faucet` activo; ExecStart confirmado con `/proc/$PID/exe` en `/opt/scavium-faucet/bin/scavium-faucet`.
- Env: `/etc/scavium-faucet/scavium-faucet.env`; DB: `/var/lib/scavium-faucet/scavium-faucet.db`; sqlite3 instalado; nginx -t correcto; 84 GB libres.
- Loopback `127.0.0.1:18080`, `MODE=active`, `DRY_RUN=false`, `WORKER_ENABLED=true`, `WATCHER_ENABLED=true`, `CAPTCHA_PROVIDER=disabled`. No exponer claves ni valores de ADMIN.
- Roles separados ADMIN_OPERATOR/VIEWER ausentes (validación PX5.1 pendiente); WALLET_PUBLIC_RPC_URL opcional ausente (alta automática wallet desactivada); APPROVER_PUBLIC_KEY opcional ausente (rotación extraordinaria pendiente).

## Bug y corrección

El migrador 6488.3 restaura solo si falla smoke; bajo `set -e` una falla temprana en `systemctl restart` o `is-active` dejaba el binario nuevo sin rollback. Corregido con trap EXIT armado tras backup transaccional verificado, restauración explícita de ejecutable/symlink + config si falla activación, y nueva sustitución atómica del binario directo. `APPLY_ENV_CANDIDATE=no` y `APPLY_NGINX_CANDIDATE=no` deben mantenerse para el primer despliegue. SQLite NO se restaura automáticamente: backup para decisión humana.

**Pruebas:** 5 escenarios sintéticos ejecutando el script remoto de producción con comandos fake para systemctl/nginx/curl/sqlite3-backup, dos pasadas PASS; preflight 9 PASS, shell syntax PASS. No pruebas VPS externas, no suites generales.

## Protocolo siguiente

Aplicar 6488.4–6488.5 en árbol 6488.3, ejecutar plan y actualización solo en testing con `MIGRATION_CONFIRM=yes`; comprobar backup verificable, servicio, endpoints y logs. Luego usar `bin/staging-acceptance` read-only con `--expect-chain-id 1987374788`; firmar reclamos con wallet descartable sólo tras autorización explícita y revisar fondos/captcha. Si falló el migrador, NO restaure SQLite en caliente por intuición. No retirar instalación funcional ni reconfigurar nginx/env automáticamente.

**Pendientes de hitos:** PX1 SQLite legacy, PX5.1 real TLS/firewall/roles/XFF, PX5.2 wallet/CAPTCHA/Flutter, PX5.3 custodios/hardware, PX5.4 EVM/worker, PX6.1 reorg/finality real, PX5.5 y transversal suites/carga diferidas. Hitos 100%: 0. Global histórico 82% y 18% pendiente; no ponderación por subhito.
