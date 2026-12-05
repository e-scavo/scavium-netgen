# PROXIMA TAREA - Corte6488.19

1. Aplicar delta 6488.19 SOLO sobre base del operador 6488.18 en DEV. `make clean && make build` focal en DEV, no pruebas integrales/race ahora.
2. VPS: primero `systemctl stop scavium-faucet.service` y verificar `inactive` (el ultimo estado informado fue `activating` tras un restart); backup SQLite y logs del incidente. NO nueva transferencia; la tercera wallet YA RECIBIO 1 SCAV.
3. Desplegar 6488.19 con `scripts/migrate-scavium-faucet-phase30.sh --execute` y backup, sin env/nginx candidates. Verificar watcher sobre el MISMO tx/claim; si hay SQLITE_BUSY transitorio debe advertir y esperar un nuevo ciclo de comprobacion canonica. Si supera dos BUSY consecutivos, fail-stop deliberadamente.
4. SQL read-only de `requests` y `transactions` de `claim_e982cdf56e6c1377e70b66174e33d115` y `SELECT COUNT(*) FROM operator_sending_quarantine_6488_16`. Meta: `confirmed`+mismo `0x542a...1497`+bloque 8980223+cuarentenas 2+servicio sin reinicios. No editar SQL, no reenvio, no quarantine de tercero.
5. Si persiste BUSY investigar otros escritores y transacciones de SQLite, no asegurar que el parche elimino contencion origen. Solo cerrar hitos cuando haya evidencia real. 82% global historico; porcentaje transversal X.5 no inventar.
