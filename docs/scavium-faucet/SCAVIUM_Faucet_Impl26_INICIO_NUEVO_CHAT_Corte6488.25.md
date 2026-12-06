# HANDOFF - SCAVIUM Faucet Impl26 PhaseX Corte6488.25 (2026-12-06)

**Base acumulativa aplicada por operador en DEV y VPS:** `scavium-netgen-phaseX.impl26.iter6429-6488.24.implementado.zip`. **Nuevo delta local preparado:** `scavium-netgen-phaseX.impl26.iter6488.25.zip`, sobre la base .24; NO asumir aplicado. Ultimo binario ejecutado en TESTNET: 6488.24, validado. No volver a migrar/reiniciar por cambios solo de scripts/docs.

## Aceptaciones reales confirmadas

- Reclamo pagado `claim_e982cdf56e6c1377e70b66174e33d115`, transaccion `0x542a38850eba2c82058cb97d0bab18f06efc3982cb52d7491a81797293121497`, bloque 8980223, importe 1 SCAV, recibo RPC status 1. SQLite `requests` 11 confirmed/10 failed/2 paused/0 pendientes, `transactions` del reclamo confirmed, 2 quarantines permanentes, 0 intentos firmados sin resolver.
- 2026-12-05: restart REAL systemd, verificador antes/despues PASS, backup SQLite integrity ok, PID 613777, NRestarts=0, nonce pending 0x905 invariable. Subhito reinicio PX5.4 PASS, **NO failover completo**.
- 2026-12-06: correctivo PX5.2 6488.24 desplegado con migrador Phase30 y backup `/var/backups/scavium-faucet/scavium-faucet-backup-20261206T124852Z-phase30-pre.tar.gz`. Seis smoke endpoints HTTP PASS, servicio active PID 621258 NRestarts=0, API GET publica `confirmed` incluye hash correcto. Verificador read-only SQLite+RPC+API con `--base-url` status PASS, 30946 confirmaciones/head 9011168, 2 lecturas canonicas y 2 quarantines. Subhitos hash publico y consistencia del pago **PASS**; segundo RPC `not_configured`.

## Que implementa 6488.25

`verify-scavium-faucet-confirmed-e2e.py` conserva su modo anterior y anade dos flags opcionales `--require-secondary-rpc` / `--require-public-api`. La comprobacion con segundo RPC ahora exige blockchain genesis y bloque de anclaje historico congruentes en ambos nodos, ademas de la transaccion/receipt/bloque canonicos y profundidad. Nuevo wrapper historico read-only `scripts/accept-impl26-px61-dual-rpc-6488.25.sh` fija IDs y limites del pago real y exige ambas URLs por entorno; nuevo runner `scripts/check-impl26-px61-readonly-6488.25.sh`. Estos cambios **NO** alteran binario Faucet, signing, journal, DDL, watcher, runtime RPC, nonce o pagos.

QA efectivamente ejecutada: Python unittest 22 casos x 2 PASS, wrapper fail-closed PASS, sintaxis shell PASS, pruebas Go de startup/fallback chain y app -count=2 PASS cargando dependencias offline. Fallo inicial Go por modulos offline no cargados fue reparado; suites generales/race no corridas. Faltan acceptance estricta en RPC independientes reales, finalidad QBFT y failover operativo; no afirmar cierre de PX6.1/PX5.4 por mocks.

## Siguiente accion

Aplicar .25 en DEV (scripts/docs) cuando convenga; no desplegar nuevo ejecutable al VPS. Cuando el operador tenga un segundo RPC **realmente independiente y de confianza**, copiar los 2 scripts de aceptacion al VPS, establecer `FAUCET_ACCEPTANCE_RPC_URL`, `FAUCET_ACCEPTANCE_SECONDARY_RPC_URL` solo en sesion protegida, y ejecutar wrapper sin crear nuevas transferencias. En red privada confiable HTTP debe opt-in explicito `FAUCET_ACCEPTANCE_TRUSTED_HTTP_RPC=yes`. No compartir secretos/URLs privadas en logs. Exigir `cross_rpc_anchors` y `secondary_rpc` PASS y `public_api=confirmed`, servicio activo sin fallos y dos quarantines. Si FAIL, no reenviar, no alterar SQLite; conservar evidencia redaccionada y diagnosticar. Despues continuar acceptance de failover real sobre ventana controlada, sin arriesgar fondos.

Mantener prioridad de cierre efectivo de hitos generales, seguridad critica, delta ZIP append-only, tres documentos de continuidad y auditoria estatica. Progreso historico 82/18, X.5 no inventar.
