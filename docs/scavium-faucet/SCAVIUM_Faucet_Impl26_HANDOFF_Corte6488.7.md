# SCAVIUM Faucet — Implementación 26 — HANDOFF Corte6488.7

**Repo última base aplicada confirmada:** 6488.5. **VPS testing actual:** tras migración fallida, binario anterior restaurado y `listening` reportado; no confirmar actualización remota. **Nuevo delta:** 6488.6–6488.7, para aplicar exclusivamente sobre el ZIP aplicado 6488.5. Siguiente funcional 6489 tras aceptación.

## Evidencia del usuario

`--execute` desde dev a `usuario@faucet.testnet.scavium.network`, SQLite backup consistente verificado en `/var/backups/scavium-faucet/scavium-faucet-backup-20261204T222513Z-phase30-pre.tar.gz`. Primer restart falla: `acquire exclusive signer identity: resolve signer lock home: lstat /nonexistent`; smoke HTTPS devuelve 502, segundo restart falla, rollback restaura previo ejecutable y servicio informó activo. A las 22:26:44 UTC log de binario previo `scavium faucet listening` en `127.0.0.1:18080`. No restaurar SQLite; no repetir migración antes de corregir HOME.

## Correcciones del repo

- 6488.6: `scavium-faucet.service.template` agrega `Environment=HOME=/var/lib/scavium-faucet` al unit con `StateDirectory` y `ProtectHome`; preflight Python exige el contrato y focal rechaza ausencia/`/nonexistent`.
- 6488.7: el migrador remoto valida HOME efectivo en modo live antes del backup/activación, con acceso por usuario del servicio; prueba de rechazo antes del backup, cinco escenarios previos de éxito y rollback revalidados.
- Sin cambios Go, SQL, dependencias o lógica de pagos; documentación/auditoría append-only.

## Procedimiento pendiente

En VPS **root** crear drop-in systemd (ver `phasex-impl26-staging-signer-lock-home-6488.7.md`), ejecutar `systemctl daemon-reload` sin reiniciar aún, verificar HOME y servicio activo. En dev aplicar delta, luego reejecutar migrador con `APPLY_ENV_CANDIDATE=no` y `APPLY_NGINX_CANDIDATE=no`. Revisión de resultados y aceptación read-only, NO firma ni envío de fondos aún. Dominio: `faucet.testnet.scavium.network`; chain 1987374788. Repo 6488.5 no equivale a VPS actualizada.

Hitos: PX1 SQLite legada/rollback real; PX5.1 TLS/firewall/XFF/roles real; PX5.2 navegador/wallet/CAPTCHA/Flutter real; PX5.3 custodios/hardware; PX5.4 EVM/worker supervisado; PX6.1 reorg/finality real; PX5.5 integrales diferidas; transversal carga/hardening posterior. **Cerrados 100%: 0; histórico 82%/18%**.
