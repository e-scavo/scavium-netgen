# HANDOFF — Impl26 PhaseX Corte6488.23.1

**Base realmente aplicada y recibida:** `scavium-netgen-phaseX.impl26.iter6429-6488.23.implementado.zip`. **Entrega actual:** incremental exclusivamente sobre .23, archivo `scavium-netgen-phaseX.impl26.iter6488.23.1.zip`. No asumir que está aplicado hasta que lo confirme el operador.

## Motivo inmediato del corte

La matriz focal .23 falló en el host del usuario: `TestBroadcast2915SIGKILLRetainsDurableBarrierAcrossProcesses` no vio readiness del proceso hijo en 10.07s. La ejecución local aislada (`-count=20`) y una matriz focal completa pasaron, por lo que NO se afirmó bug productivo. .23.1 mejora el test de integración Linux: espera acotada a 30s, `Wait` único, salida stderr visible y fallo temprano clasificado explícitamente. Agrega test de salida temprana y runner `scripts/check-impl26-px54-px61-6488.23.1.sh`.

**QA:** SIGKILL 30 repeticiones PASS; histórica seleccionada `-count=8` PASS; matriz .23 1 pasada completa PASS; segunda pasada incompleta por presupuesto de entorno (NO PASS); 17 Python solos PASS; go vet focal PASS. No suites integrales ni race. No código Go de producción modificado.

## Evidencia operativa fija — no repetir pagos

- TESTNET `https://faucet.testnet.scavium.network`, chain ID `1987374788`; servicio `scavium-faucet.service`, DB `/var/lib/scavium-faucet/scavium-faucet.db`.
- E2E real 1 SCAV `claim_e982cdf56e6c1377e70b66174e33d115` y tx `0x542a38850eba2c82058cb97d0bab18f06efc3982cb52d7491a81797293121497`: `confirmed` en SQLite, bloque 8980223, tras desplegar binario 6488.20; dos cuarentenas previas conservadas. Sin nuevo broadcast.
- Cuarentenas irrevocables: `claim_2d8e9d6bf2ab8e82844cd85625349dff` y `claim_69294b98a7c5be57ddd06eae23e2011f`. Jamás reencolar, retransmitir ni borrar marcadores. El último estado systemd fue `active` PID 612140 con NRestarts=0 AL MOMENTO de aceptación, no se verificó estado actual en esta intervención.

## Priorización de hitos generales

PX5.2 nominal E2E real PASS, matriz Web/API pendiente. PX5.4 reinicio/SIGKILL de procesos sintéticos y cuarentenas PASS, todavía falta aceptación operativa systemd sin nuevos fondos. PX6.1 Besu canonicalidad real PASS, reorg simulado PASS, falta segundo RPC realmente independiente y finality. PX1 restauración/migración, PX5.1 TLS/proxy/roles, PX5.3 signer rollover y PX5.5 integrales/race diferidos. Histórico global 82%/18%, X.5 sin denominador recalculado.

**Siguiente paso:** el operador aplica .23.1, ejecuta runner focal; si pasa, retomar cierres operativos sin fabricar nuevos incidentes ni añadir hardening lateral. Mantener ZIP incremental acumulativo desde la base aplicada, múltiples ciclos reales y auditoría estática append-only.

**Validación final adicional:** runner `.23.1` completo EXIT=0 PASS; no sustituye resultado inicial del operador y se requiere reproducción en su host.
