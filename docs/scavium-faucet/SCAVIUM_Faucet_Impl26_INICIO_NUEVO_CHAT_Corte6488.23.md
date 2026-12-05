# INICIO DE NUEVO CHAT — SCAVIUM Faucet Impl26 Corte6488.23

Se continuará **Implementación 26, PhaseX**, repo `scavium-netgen`, con prioridad
**cerrar hitos funcionales**, dejando hardening periférico para después. Leer
dentro del ZIP los cuatro documentos actuales de Corte6488.23 y
`phasex-impl26-static-implementation-audit.md`.

**Base aplicada**: ZIP completo 6429–6488.22, aportado por el operador; la
matriz `check-impl26-px54-restart-6488.22.sh` fue ejecutada en DEV y PASS.
**Delta entregado no confirmado aplicado**: 6488.23 (aplicar SOLO sobre .22);
no modifica Go productivo ni requiere desplegar binario. Mantener numeración
6488.N, deltas acumulativos desde el último aplicado real, QA focal x varias
iteraciones, informe de integridad, static audit append-only, handoff.

**Aceptación E2E real fija en TESTNET con binario 6488.20**: tercer claim
`claim_e982cdf56e6c1377e70b66174e33d115`, tx
`0x542a38850eba2c82058cb97d0bab18f06efc3982cb52d7491a81797293121497`,
1 SCAV receptor `0xC59cb44013B6671fe4d11A4257053d944Caa5aBB`, bloque
8980223, claim + transacción `confirmed`; watcher INFO confirmed; service
active PID 612140 y NRestarts=0 **solo en muestreo 2026-12-05 21:33 UTC**.
Dos cuarentenas previas `paused` de claims
`claim_2d8e9d6bf2ab8e82844cd85625349dff` y
`claim_69294b98a7c5be57ddd06eae23e2011f`, sus destinatarios bloqueados.
**NUNCA** reemitir, cuarentenar el tercero, limpiar fences, reabrir original.

**6488.23 implementado**: test Go real SIGKILL de 3 sucesores en SQLite temporal
con worker.Run y sender que panic si envía; se comprueba no requeue ni repago,
se preservan las cuarentenas y nueva reserva ambigua falla cerrada. Extensión
optativa de verificador read-only con `FAUCET_ACCEPTANCE_SECONDARY_RPC_URL`:
compara chain/tx/receipt/2 bloques/depth entre RPC distintos; 17 pruebas Python.
Runner `scripts/check-impl26-px54-px61-6488.23.sh` y go vet PASS.
No restart real de VPS ni finality independiente demostrada; no producción
modificada. Incidentes de fixtures corregidos y auditados.

**Pendientes críticos concretos**: PX5.4 aceptación operativa con restart
controlado y no-rebroadcast; PX6.1 comparación independiente real/finalidad
reorg; PX5.2 matriz Web/API/roles; luego PX1 restore/migrations, PX5.1 TLS,
PX5.3 signer rollover, PX5.5 suites diferidas, X.5. Global histórico 82%/
18% sin recalcular; X.5 porcentaje no auditado.

Para retomar: adjuntar **último ZIP completo realmente aplicado**, revisar
`HANDOFF`, `PROXIMA_TAREA`, `MATRIZ_CIERRE`, `AUDITORIA` y PROMPT MAESTRO .23;
no asumir que .23 se aplicó si no consta confirmación. Ejecutar varias rondas
reales por entrega, informar qué faltan por hito y cuándo conviene aplicar.

Nota de QA: se corrigió una flake del test histórico 3002 (un único poll de
90ms insuficiente bajo agrupación): ahora hasta ocho polls con requisito
inalterado de confirmación exacta y un solo envío. Test -count=10 y runner
completo PASS con salida QA_EXIT=0. No modifica producción.
