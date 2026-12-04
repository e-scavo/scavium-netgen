# SCAVIUM Faucet — Migración controlada testing 6488.5

## Hallazgo reproducido

`migrate-scavium-faucet-phase30.sh` 6488.3 usaba `set -e` y solo revertía al fallar el smoke. Falla de `systemctl restart`, `is-active` o recarga nginx podía abortar sin restauración. Se corrigió.

## Comportamiento corregido

- Después de verificar el backup SQLite transaccional se arma un trap `EXIT` ante error.
- Si falla activación o smoke, restaura anterior ejecutable (directo/symlink), los candidatos config aplicados, reinicia el servicio y muestra el estado.
- Sustitución del binario directo mediante copia temporal adyacente y `mv` atómico; conserva el backup del binario viejo en tar.
- La restauración automática NO incluye la base SQLite. No ejecutarla sobre DB activa: requiere investigación/autorización para evitar pérdida de reclamos.
- Por defecto no aplicar candidatos de env/nginx. El paquete de backup contiene secretos; tratarlo como material confidencial.

## Verificaciones y límites

`python3 -m unittest -q scripts.test_scavium_faucet_migration_6488_4` ejecuta el script remoto con mocks de servicio/HTTP/SQLite y comprueba backup y restauración en 5 escenarios. `bash -n` y preflight también se validaron. Este test **no** equivale a recuperación real en systemd ni prueba EVM; será verificado durante testing.
