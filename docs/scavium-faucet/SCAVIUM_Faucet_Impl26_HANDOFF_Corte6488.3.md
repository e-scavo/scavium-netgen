# SCAVIUM Faucet — Implementación 26 — HANDOFF Corte6488.3

**Confirmación del usuario:** aplicó 6488 al árbol de desarrollo y compiló Faucet (`make build`). Existe una VPS de testing funcional con versión previa, aún sin inventario ni despliegue 6488 confirmado. Correctivo incremental sobre 6488: `6488.1–6488.3`; próximo funcional 6489 después de aceptación en testing. El nuevo paquete NO incluye ZIP antiguo 6429–6488 porque ya está aplicado.

**6488.1:** el archivo `scripts/scavium-faucet-deployment-preflight.py` era antiguo: los flags desde 6478 sólo estaban en `... copy.py`. 9 pruebas de `test_scavium_faucet_cutover_6471.py` fallaban. Se reemplazó el canónico y también se actualizó el test de nombre canónico. 20 pruebas PASS.

**6488.2:** Makefile ahora compila 9 programas principales más 6 herramientas (`staging-acceptance`, `recovery-inspect`, `sqlite-upgrade-rehearsal`, `approver-rollover`, `rpc-rehearsal`, `abuse-ip-normalize`) en `bin/`; se actualizaron builds de release. `make -n` PASS.

**6488.3:** migrador requiere `sqlite3 .backup` consistente previo a activación; elimina fallback por copias separadas mientras SQLite puede estar abierta. `bash -n` y plan PASS. Rollback de binario no equivale a rollback de esquema/base.

**Trabajo pendiente inmediato:** inventariar VPS (systemd, symlink o binario directo, DB/env/nginx, SQLite CLI, URLs, variables con secretos redactados); confirmar el host público indicado por la documentación histórica (`faucet.testnet.scavium.network`) en la instalación actual. Después ejecutar `--plan` con paths reales y `--execute` solamente con respaldo/cambio de configuración revisados. Cliente de aceptación real en testing sin claves primero; luego wallet de prueba protegida sólo con aprobación expresa. No pruebas integrales generales todavía.

**Hitos:** PX1 SQLite histórica real; PX5.1 red/TLS/proxy/roles reales; PX5.2 wallet/browser/CAPTCHA/Flutter real; PX5.3 custodios/hardware; PX5.4 EVM/worker; PX5.5 integrales diferidas; PX6.1 reorg/finality real; transversal contención sostenida. Ninguno cerrado al 100%. Histórico 82%/18%, PX5 sin ponderación separada. No alterar rutas de pago, ACK/fences, migraciones SQL ni deps.
