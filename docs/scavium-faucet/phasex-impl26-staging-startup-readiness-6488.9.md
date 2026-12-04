# SCAVIUM Faucet — Testing Phase30: espera de arranque (6488.8–6488.9)

**Incidente observado el 2026-12-04:** una migración sobre `faucet.testnet.scavium.network` cambió el binario, reinició systemd y recibió 502 en todos los smoke tests a los pocos segundos. El journal del intento no muestra error ni mensaje de "listening" del binario nuevo, y el migrador restauró el ejecutable anterior. El error anterior de `HOME=/nonexistent` ya estaba corregido y la preflight de signer lock pasó. **No se ha demostrado por qué el binario no llegó a escuchar**; es posible que continúe en validación RPC/reconciliación previa al listener.

## Cambio acotado

- El migrador conserva `systemctl restart`, `is-active`, respaldo verificado y rollback de ejecutable/configuración. Tras el reinicio, comprueba el `/health` HTTP **local** antes de iniciar las verificaciones HTTPS públicas.
- `STARTUP_READY_TIMEOUT_SECONDS` permite un límite de 5 a 600 segundos (predeterminado: 90). Durante la espera, usa la dirección `SCAVIUM_FAUCET_BIND_ADDR` del env (predeterminado `127.0.0.1:18080`), evita proxies externos y solo admite destino de escucha local o `0.0.0.0` mediante localhost.
- Si el servicio sale del estado activo o vence el límite, el migrador no acepta el despliegue: registra información básica de systemd y journal, restaura el ejecutable anterior y **NO restaura SQLite automáticamente**.
- La espera por sí sola no certifica el estado funcional: una vez disponible `/health` local, siguen siendo obligatorios los smoke checks públicos `/health`, `/ready`, `/api/v1/status`, `/api/v1/tokens` y los administrativos cuando estén habilitados.
- No se cambia el binario Go, la ruta de pagos, las barreras de emisión, el bloqueo de firmante, las migraciones SQL ni la configuración de los servicios.

## Aplicación controlada en testing

1. Aplicar el diferencial `6488.8–6488.9` **sobre el repositorio completo 6488.7**; no ejecutar builds Go (no cambian). `bash -n scripts/migrate-scavium-faucet-phase30.sh`.
2. Comprobar que el servicio anterior sigue activo en la VPS, sin publicar tokens: `systemctl is-active scavium-faucet.service` y `curl -fsS http://127.0.0.1:18080/health`.
3. Repetir el comando histórico `scripts/migrate-scavium-faucet-phase30.sh --execute` con `MIGRATION_CONFIRM=yes`, `DEPLOY_HOST=faucet.testnet.scavium.network`, `DEPLOY_USER=usuario`, `APP_PATH=/opt/scavium-faucet`, `LOCAL_BINARY=bin/scavium-faucet`, `SMOKE_BASE_URL=https://faucet.testnet.scavium.network`, `APPLY_ENV_CANDIDATE=no`, `APPLY_NGINX_CANDIDATE=no`. Opcional: `STARTUP_READY_TIMEOUT_SECONDS=120` si se necesita margen adicional, pero no superar el límite por rutina.
4. **Si PASS:** recién entonces ejecutar `bin/staging-acceptance --base-url https://faucet.testnet.scavium.network --expect-host faucet.testnet.scavium.network --expect-chain-id 1987374788`, solo lectura.
5. **Si FAIL:** no repetir ciegamente; recopilar la salida completa desde `[migrate] startup:` y `[migrate] service journal ...`. Con acceso a la VPS, revisar `journalctl -u scavium-faucet.service --since '2026-12-04 22:45:00 UTC' --no-pager` (fecha de la ejecución antigua; para el próximo intento usar la nueva marca UTC). Verificar por separado RPC y SQLite sin publicar secretos. El rollback del ejecutable no revierte datos.

**Precauciones:** `DRY_RUN=false`, `MODE=active`, worker/watchers habilitados y `CAPTCHA_PROVIDER=disabled`. No enviar reclamos ni usar claves de prueba hasta superar aceptación de lectura y revisar el modo de ensayos. El despliegue de testing no constituye aceptación EVM ni cierre de hitos generales.
