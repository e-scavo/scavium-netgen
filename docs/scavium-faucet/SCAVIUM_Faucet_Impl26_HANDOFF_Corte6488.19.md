# HANDOFF - Impl26 Corte6488.19 - 2026-12-05

## Base y incidente
- Base real del operador: `scavium-netgen-phaseX.impl26.iter6429-6488.18.implementado.zip`, build 16 ejecutables PASS por el operador. Delta de este corte se aplica SOLO sobre esa base.
- Faucet testnet: `https://faucet.testnet.scavium.network`, chain ID 1987374788; systemd `scavium-faucet.service`, DB `/var/lib/scavium-faucet/scavium-faucet.db`, env `/etc/scavium-faucet/scavium-faucet.env`, bin `/opt/scavium-faucet/bin/scavium-faucet`. Nunca mostrar secretos.
- 6488.18 desplegado 2026-12-05T20:27:31Z Phase30: health/ready/status/tokens/admin smoke PASS, backup PASS, despues watcher: `confirm transaction ... database is locked (5) (SQLITE_BUSY)` 20:28:45 UTC, `background component failed`, worker `context canceled` y restart systemd. Usuario observo posteriormente `MainPID=0/ActiveState=activating`; NO inferir estabilidad ni parada final sin nueva evidencia. Debe mantenerse detenido durante correccion.
- Claim pagado real `claim_e982cdf56e6c1377e70b66174e33d115`; tx `0x542a38850eba2c82058cb97d0bab18f06efc3982cb52d7491a81797293121497`, bloque 8980223; Explorer 1 SCAV receptor `0xC59cb44013B6671fe4d11A4257053d944Caa5aBB`, receipt status 1. SQLite `requests=sent`, `transactions=sent` con `block_number=0` tras el error. NO reenviar ni crear un nuevo claim, NO cuarentena del tercero.
- Dos cuarentenas administrativas previas: `claim_2d8e9d6bf2ab8e82844cd85625349dff` y `claim_69294b98a7c5be57ddd06eae23e2011f`, ambas paused; contador 2 en SQLite. Preservarlas.

## Cambio implementado
- A nivel `chain/watcher.go` y `watcher_terminal_busy_iter6488_19.go`: tolerar MAXIMO DOS contenciones SQLite terminales sucesivas, volver a ejecutar el watcher completo en el siguiente intervalo de poll (15s por defecto), sin reciclar evidencia de una comprobacion canonica vieja. El tercer BUSY consecutivo conserva fail-stop y el error original. Errores SQL no-BUSY, identidad, ownership y cancelacion continunan fatales. Reset al completar una terminal o cuando no queden pendientes.
- Se aplica tanto a la confirmacion como a la reversion basada en recibo, preservando el mismo contrato `ReceiptBoundWatcherStore642`. No cambia Store/SQL, firma, reenvios, nonce, fences, receipt finality, canonical RPC hashes, ni migraciones.
- Es un mecanismo de tolerancia limitada, no una reparacion confirmada del origen de la contencion; si falla persistentemente, hay que observar escritores SQLite (incluidos fences) sin debilitar autoridad.

## Validacion
- Tests nuevos: dos lecturas del recibo por ciclo, BUSY 5/517, dos aplazamientos seguidos y tercer error fatal, lease revocado, cancelacion, error semantico, reorg entre intentos (NO confirma), exito posterior exactamente una vez, `count=2` PASS.
- Seleccion de regresiones chain (watcher ownership/finality/canonical) `count=2` PASS; SQLite observacion terminal focal PASS; go vet chain/sqlite/app PASS; go build Faucet PASS. Primera pasada del test nuevo fallo por contar solo una lectura RPC, corregido. Suites integrales y race diferidas.

## Proxima aceptacion
1. Aplicar solo sobre 6488.18 en DEV y compilar. Comprobar VPS detenida (puede estar en restart loop), respaldar DB y logs sin tocarlos.
2. Desplegar con Phase30, sin actualizar env/nginx y sin reclamos nuevos. Observar el MISMO claim y mismo hash pasar a confirmed; confirmar tabla `transactions.block_number=8980223`, cuarentenas=2, `NRestarts` sin incremento y watcher sin BUSY repetido.
3. Si no confirma o tercer BUSY persistente, detener el servicio, respaldar evidencia y estudiar contencion SQLite en lugar de aumentar timeouts indiscriminadamente. Nunca marcar manualmente confirmed/failed/requeue ni enviar un cuarto pago.
4. PX5.2/PX5.4 siguen sin cierre de extremo a extremo confirmado por SQLite. PX6.1 reorg/finality, PX1 legacy SQLite, PX5.1 roles/infra, PX5.3 custodia, PX5.5 suites diferidas y transversales pendientes. Global 82% historico/18% pendiente.
