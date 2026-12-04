# SCAVIUM Faucet — Testing: corrección de HOME para lock exclusivo (6488.6–6488.7)

## Hallazgo real (VPS testing, 2026-12-04)

- La migración `--execute` alcanzó el backup SQLite transaccional verificado, activó temporalmente el binario nuevo y falló con `acquire exclusive signer identity: resolve signer lock home: lstat /nonexistent`.
- El aprovisionador crea intencionalmente un usuario **sin login** (`scavium-faucet`, passwd HOME `/nonexistent`). El lock de firmante de `app/live_signer_identity_lock_linux_iter588.go` usa `os.UserHomeDir()` y requiere una ruta real: error de contrato entre unit e implementación.
- HTTP 502 corresponde a upstream caído tras fallo de arranque. El rollback del migrador restauró el ejecutable anterior y el journal informó `scavium faucet listening` a 127.0.0.1:18080. No equivale a certificar funcionamiento posterior a la fecha del log.
- SQLite **NO** se restauró automáticamente, y no debe restaurarse por este error: el fallo es anterior a apertura del store nuevo. Conservar backup en `/var/backups/scavium-faucet` como evidencia confidencial.

## Corrección segura y mínima sobre la VPS existente (root)

```sh
install -d -m 0755 /etc/systemd/system/scavium-faucet.service.d
cat > /etc/systemd/system/scavium-faucet.service.d/10-signer-home.conf <<'EOF'
[Service]
Environment=HOME=/var/lib/scavium-faucet
EOF
systemctl daemon-reload
systemctl show scavium-faucet.service -p Environment
runuser -u scavium-faucet -- test -w /var/lib/scavium-faucet && echo 'HOME OK'
systemctl is-active scavium-faucet.service
curl -fsS http://127.0.0.1:18080/health
```

Esta acción NO reinicia el daemon; se efectiviza en el próximo restart. No ejecutar `chsh`, no abrir login, no permitir lock compartido con otros usuarios, no crear enlaces simbólicos al lock y no deshabilitar exclusividad. En particular `ProtectHome=true` **no** bloquea `/var/lib/scavium-faucet`, que existe mediante `StateDirectory=scavium-faucet` y `ReadWritePaths=/var/lib/scavium-faucet`.

## Corrección de repositorio

- 6488.6: unit template fija HOME al estado persistente; preflight estático exige la misma política y rechaza HOME omitido o `/nonexistent`.
- 6488.7: migrador comprueba en modo live (`SCAVIUM_FAUCET_DRY_RUN=false`) que el HOME efectivo del servicio existe y es escribible por su usuario, antes de hacer backup o cambiar binario. Ensayo focal con HOME inválido asegura rechazo sin backup/activación; se reejecutan escenarios de rollback, scripts Python y `bash -n`.
- No se cambia Go, rutas de pago, ACK/fences, migraciones SQL, go.mod/go.sum ni clave privada. El servicio instalado conserva su unit actual hasta que el operador aplique el drop-in.

## Después del drop-in y de aplicar 6488.6–6488.7 al repo de desarrollo

1. `bash -n scripts/migrate-scavium-faucet-phase30.sh` y, opcionalmente, `python3 -m unittest -q scripts.test_scavium_faucet_migration_6488_4 scripts.test_scavium_faucet_deployment_preflight`.
2. Repetir `--plan` en desarrollo y revisar que las variables no activen los candidatos env/nginx.
3. Reintentar `--execute` solamente en TESTING, con backup íntegro y servicios identificados. El preflight de lock ahora debe indicar `signer lock HOME verified` ANTES de activación.
4. Después de éxito, comprobar `systemctl is-active`, `/health`, `/ready`, `/api/v1/status`, y ejecutar `bin/staging-acceptance --base-url https://faucet.testnet.scavium.network --expect-host faucet.testnet.scavium.network --expect-chain-id 1987374788` únicamente en modo lectura.
5. No firmar reclamos ni transferir fondos de test hasta comprobar la actualización y revisar CAPTCHA deshabilitado, modo activo y las restricciones acordadas.

## Límites

Las pruebas ejecutadas son locales y aisladas. Aún no se ha repetido `--execute` ni se ha probado el servicio con RPC y TLS de VPS reales después del correctivo. Hitos generales al 100%: 0. Avance global histórico: 82% / pendiente 18%, sin recálculo ponderado. Suites integrales diferidas.
