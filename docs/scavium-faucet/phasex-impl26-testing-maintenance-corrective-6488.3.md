# SCAVIUM Faucet — Correctivo de herramientas previo al testing — Corte 6488.3

**Base confirmada en el repositorio del usuario: 6488.** Subiteraciones reales: 6488.1, 6488.2 y 6488.3. El estado de la instalación remota de testing debe inspeccionarse; la compilación local del usuario no demuestra que la VPS esté actualizada.

## Defecto encontrado y corregido

En el ZIP 6488, `scripts/scavium-faucet-deployment-preflight.py` contenía una versión anterior. La versión con los controles de CSP, RPC público/cadena/génesis, listeners y fases de rotación había quedado en el archivo duplicado `scripts/scavium-faucet-deployment-preflight copy.py`. Esto deshabilitaba flags anunciados desde 6478 y provocaba 9 errores en `scripts/test_scavium_faucet_cutover_6471.py`. Se sustituyó **solamente el archivo canónico** con el contenido ampliado y se restituyeron los tests focales en el nombre canónico. Los archivos duplicados históricos permanecen sin cambios (su limpieza queda diferida para no alterar de más este corte).

## Makefile

`make build` ahora compila los nueve programas principales **y** los seis comandos de mantenimiento: `abuse-ip-normalize`, `approver-rollover`, `recovery-inspect`, `rpc-rehearsal`, `sqlite-upgrade-rehearsal` y `staging-acceptance` en `bin/`. `make release` también los incluye. No se ejecutó `make release` porque dispara `go mod tidy` y `go test ./...`, que permanecen diferidos. El asistente dispone de Go 1.23.2 y el módulo exige Go 1.24; por eso sólo se verificaron los planes Makefile (el usuario ya compiló el binario principal con su toolchain).

## Respaldo seguro al actualizar la VPS

`scripts/migrate-scavium-faucet-phase30.sh` exige ahora la herramienta `sqlite3` para tomar **un respaldo consistente mediante `.backup`**, antes de reemplazar o activar el ejecutable. Se eliminó el fallback inseguro de `cp` directo de archivos SQLite/WAL mientras el servicio puede estar escribiendo. Si falta `sqlite3` o falla la copia, aborta sin activar el nuevo binario. El script conserva `--plan` por defecto, backup de configuración, y mecanismos de rollback de binario. **El rollback del ejecutable NO implica revertir migraciones ya aplicadas a SQLite**: no confiar en él como rollback de datos; usar una copia consistente y una ventana de cambios controlada.

## Procedimiento de testing

1. Inspeccionar desde la VPS activa `systemctl`, symlink/binario actual, ruta SQLite, archivo de entorno, `nginx -t`, presencia de `sqlite3` y las claves de configuración **sin mostrar valores secretos**.
2. Determinar `DEPLOY_HOST`, `DEPLOY_USER`, `APP_PATH`, `REMOTE_DB_PATH`, `REMOTE_ENV_FILE`, `SERVICE_NAME`, `REMOTE_SUDO` y `SMOKE_BASE_URL` reales. En la documentación histórica figura `faucet.testnet.scavium.network`; verificar el host actual antes de usarlo.
3. Ejecutar el migrador en modo `--plan` con el binario `bin/scavium-faucet` recién compilado. No usar `--execute` hasta revisar plan, backups, servicios y cambios de entorno necesarios. Mantener `APPLY_ENV_CANDIDATE=no` y `APPLY_NGINX_CANDIDATE=no` en primera pasada, revisando candidatos posteriormente sin compartir secretos.
4. Después del despliegue en testing, ejecutar primero `bin/staging-acceptance` en modo lectura HTTPS/host/chain ID. Sólo con aprobación del operador y wallet descartable local 0600 ensayar reclamo firmado y verificar recibos EVM/recovery/finality. No enviar claves ni tokens por chat.

**Pruebas realizadas:** `scripts.test_scavium_faucet_cutover_6471` y `scripts.test_scavium_faucet_deployment_preflight` 20 pruebas PASS; `bash -n` de ambos scripts de deploy PASS; `migrate --plan` sin cambios remotos PASS; `make -n build` confirma 15 comandos y `make -n release` confirma ambas listas. No se ejecutó Go integral, race, SQLite integral, E2E prolongado, pruebas sobre la VPS ni activación real.

**Decisión:** APLICAR correctivo 6488.1–6488.3 al árbol local 6488. **NO actualizar todavía la VPS sin inventario y sin revisar configuración real.** Avance histórico 82% global, 18% pendiente, sin nuevo recálculo; ningún hito funcional general 100% cerrado. Luego de desplegar/validar en testing, iniciar trabajo funcional 6489.
