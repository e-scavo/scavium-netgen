# PROMPT MAESTRO — SCAVIUM Faucet Impl26 PhaseX Corte6488.24

**Base realmente recibida y aplicada por el operador:** `scavium-netgen-phaseX.impl26.iter6429-6488.23.1.implementado.zip` (6488.23.1). **Entrega preparada:** `scavium-netgen-phaseX.impl26.iter6488.24.zip`, delta acumulativo exclusivamente sobre esa base. No asumir aplicado hasta confirmación.

## Prioridad obligatoria

Cierre efectivo de hitos generales (PX5.2 Web/API, PX5.4 recuperación/failover, PX6.1 canonicalidad/finalidad), manteniendo seguridad de fondos, journal firmado, cuarentenas, ownership y fences. Hardening no bloqueante después de cierres. Múltiples iteraciones internas reales: inspección, código, QA focal, revisión, consolidación. ZIP delta reproducible con manifiesto, diff, static audit append-only, PROMPT_MAESTRO/HANDOFF/PROXIMA_TAREA. No solicitar suites generales/race salvo acuerdo de cierre; usuario ejecuta localmente.

## Estado real 2026-12-05

E2E REAL: `claim_e982cdf56e6c1377e70b66174e33d115` y transacción `0x542a38850eba2c82058cb97d0bab18f06efc3982cb52d7491a81797293121497` **confirmed** SQLite y RPC, bloque 8980223, 1 SCAV recibido. Dos cuarentenas irreversibles `claim_2d8e9d6bf2ab8e82844cd85625349dff` y `claim_69294b98a7c5be57ddd06eae23e2011f` preservadas. No retransmitir ni reencolar, no reclamar de nuevo, no cuarentenar el tercero.

**PX5.4 reinicio operativo real PASS:** verificador SQLite+RPC PASS previo; backup SQLite integridad ok (`/root/scavium-faucet-acceptance/pre-restart-20261205T231824Z.db`); `systemctl restart` en VPS, PID nuevo 613777, 0 reinicios por fallo, verificaciones post PASS, 6487 confirmaciones RPC, nonce pending emisor `0x905` antes/después, 0 claims pendientes, 0 unresolved signed. Esto valida el subhito de reinicio operativo sin prueba absoluta de ausencia de todo broadcast. Failover operativo sigue pendiente. VPS ejecutaba último binario productivo 6488.20, NO 6488.24.

**Incidente PX5.2:** verificador Python con `--base-url` produjo `public tx hash mismatch`: `/api/v1/claim/{id}` no exponía `tx_hash` confirmado, aunque SQLite y RPC coinciden. Sin `--base-url`, verificador PASS. **Corrección 6488.24:** nueva lectura SQL de solo lectura y snapshot único de `requests` + fila de `transactions` para sent/confirmed, validando exactamente una transacción, hash canónico y estado; `PersistentReadService.GetClaim` la utiliza solo si el store expone esta capacidad. Se mantiene `Store.GetClaim` interno intacto; API HTTP existente ya soporta `tx_hash`. Rechaza inconsistencia con 500; no informa hash para queued/sending/paused/failed. Nuevo runner `scripts/check-impl26-px52-public-payment-6488.24.sh`; pruebas focales `-count=2`, go vet y build PASS. No probado aún en VPS.

## Pendientes

PX5.2: usuario aplica .24 en DEV, reproduce runner y build; despliegue Phase30 con backup SIN nuevos reclamos; verificar que el mismo claim público `confirmed` incluye el tx_hash y que verificador completo con `--base-url` ahora da PASS. PX5.4: consolidar aceptación de failover real independiente y criterios residuales de recuperación. PX6.1: segundo RPC genuinamente independiente/finality/reorg operativos. Transversales: restore/migración, roles, signer, suites integrales y race diferidas.

**Porcentaje global histórico: 82% / pendiente 18%.** No inventar % X.5 sin denominador de auditoría. Mantener el handoff actualizado en cada siguiente corte.
