# PROXIMA TAREA - Corte6488.20

**Seguridad inmediata**: la VPS estaba en reinicio systemd luego de 3 SQLITE_BUSY de 6488.19. `systemctl stop scavium-faucet.service`, `systemctl is-active` debe indicar `inactive`/`failed`; no emitir SCAV ni crear nuevas wallets para reclamos. No requeue ni quarantine del reclamo ya pagado.

1. Aplicar incremental 6488.20 solamente sobre ZIP 6488.19 efectivamente aplicado en DEV; `make clean && make build`; no suites integrales/race general.
2. Desplegar `bin/scavium-faucet` con `scripts/migrate-scavium-faucet-phase30.sh --execute`, con `MIGRATION_CONFIRM=yes`, `DEPLOY_HOST=faucet.testnet.scavium.network`, `DEPLOY_USER=usuario`, `APP_PATH=/opt/scavium-faucet`, `SMOKE_BASE_URL=https://faucet.testnet.scavium.network`, `APPLY_ENV_CANDIDATE=no`, `APPLY_NGINX_CANDIDATE=no`. Backup Phase30 obligatorio.
3. Verificar `systemctl show` y SQL read-only para `claim_e982cdf56e6c1377e70b66174e33d115`: status confirmed, transaccion misma `0x542a38850eba2c82058cb97d0bab18f06efc3982cb52d7491a81797293121497`, `block_number=8980223`, 2 cuarentenas.
4. Si vuelve SQLite_BUSY, detener de inmediato, preservar logs con etapa exacta y examinar escritores concurrentes; no alargar indefinidamente reintentos, no forzar SQL y no crear cuarto pago. El fix no garantiza un escritor externo persistente.
5. Cierre prioritario PX5.2/PX5.4 requiere evidencia de confirmacion real en SQLite con servicio estable. PX6.1 reorg/finality y otros hitos siguen pendientes. Global 82% historico, 18% pendiente, no modificar sin revision formal.
