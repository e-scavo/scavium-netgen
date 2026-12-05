# HANDOFF - Impl26 Corte6488.20 - 2026-12-05

## Base y cronologia real
- Base aportada por el operador: `scavium-netgen-phaseX.impl26.iter6429-6488.19.implementado.zip`; 16 ejecutables compilaron PASS en DEV. Entregar ZIP delta SOLO para esa base, con integridad acumulativa verificada.
- Faucet testnet `https://faucet.testnet.scavium.network`, chain ID 1987374788; systemd `scavium-faucet.service`, DB `/var/lib/scavium-faucet/scavium-faucet.db`, env `/etc/scavium-faucet/scavium-faucet.env`, bin `/opt/scavium-faucet/bin/scavium-faucet`.
- Phase30 sobre 6488.19, release 20261205T211446Z-phase30, backup `/var/backups/scavium-faucet/scavium-faucet-backup-20261205T211446Z-phase30-pre.tar.gz`, smokes PASS.
- Watcher, UTC: 21:15:44 `busy_poll=1`; 21:15:59 `busy_poll=2`; 21:16:14 tercer `SQLITE_BUSY`, cierre fail-stop; 21:16:21 systemd restart y proceso posterior 611799. Es contencion persistente, NO transitoria.
- Service debe permanecer detenido hasta despliegue. NO asumir que esta detenido solo por el ultimo registro de reinicio: verificar `systemctl is-active`; si fallo `systemctl stop` y registrar salida.
- Tercer claim pagado `claim_e982cdf56e6c1377e70b66174e33d115`, tx `0x542a38850eba2c82058cb97d0bab18f06efc3982cb52d7491a81797293121497`, bloque 8980223, receiver `0xC59cb44013B6671fe4d11A4257053d944Caa5aBB`. On-chain success y 1 SCAV. SQLite sigue `sent` con block_number 0 (ultimo muestreo). NO reenvio, recola, DB manual, ni cuarentena del tercero.
- Dos cuarentenas de claims anteriores intactas en sqlite, `paused` y auditadas, count 2; no remover ni permitir replay.

## Analisis causal y cambio focal
- `sqlite/terminalObserved642` usaba `db.BeginTx` DEFERRED; lee `transactions`, conteos, cronologias, snapshot antes de primer UPDATE. Concurrente fence/heartbeat u otro escritor puede cambiar WAL snapshot durante ese intervalo, haciendo fracasar promocion a escritura con SQLITE_BUSY(_SNAPSHOT). El log original SQLITE_BUSY primary (5) no prueba subcodigo SNAPSHOT; hipotesis de carrera verificada por test determinista de contencion; ninguna presuncion sobre escritor concreto sin logs reales.
- Nueva ruta `sql.Conn` fija y `BEGIN IMMEDIATE` previo al primer SELECT en `terminalObserved642` solamente. Ninguna evidencia se consulta fuera de esa transaccion. `COMMIT` y rollback en misma conexion, fail-closed si rollback falla; helpers terminales utilizan interfaz comun de Query/Exec para poder trabajar con `sql.Conn` y `sql.Tx` legacy, conservan sent checks, identidad, cronologia, triggers, signed journal, receipt hash, postchecks y counters.
- `chain/watcher` 6488.19 conserva sus 2 aplazamientos con relectura canonica completa y tercer fail-stop; la capa 6488.20 corrige una posible fuente de contencion estructural, no desactiva fail-stop.
- Ninguna modificacion de SQL DDL/migrations, sender, BTC EVM, RPC, fence algorithm, go.mod/go.sum; no operaciones de produccion.

## Pruebas efectivas
- `TestTerminal6488_20...` x2 PASS: reproduccion DEFERRED->SQLITE_BUSY con escritor concurrente, escritor competidor no compromete snapshot despues del primer SELECT protegido, released writer procede, hash equivocado rollback, receipt reverted transicion atomica.
- Regresiones focales previas: `TestObservedTerminal*`, `TestTerminal*`, `TestWatcher624/639/642*`, `TestWatcher6488_19*`, receipt watcher confirm/pass, x1-2 PASS. `go vet` focal PASS; build Faucet PASS. No SQLite integral, `go test ./...`, ni race general.

## Aceptacion del operador
1. `systemctl stop scavium-faucet.service`; confirmar sin proceso vivo. Registrar/respaldar logs y SQLite, sin editar registros ni marcadores.
2. Aplicar delta 6488.20 a base aplicada 6488.19 DEV; compilar 16 ejecutables (`make clean && make build`), despues Phase30 con backup.
3. Sin nuevos claims; mirar el tercero convertirse `sent -> confirmed` y `transactions.block_number=8980223`, preservando el mismo tx hash; cuarentenas=2 y sin reinicios.
4. Si persiste BUSY, detener y conservar journal preciso con etapa `begin immediate` / `update observed terminal request` / `commit`; inspeccionar otros escritores, `lsof`, SQLite WAL y fences con lectura no destructiva, no incrementar timeout ni cambiar SQLite manualmente.
5. PX5.2/PX5.4 no cerrados hasta confirmar SQLite real. PX6.1 finality/reorg aun pendiente. Progreso global historico 82% sin recalc; PX X.5 sin dato auditado, no inventar.
