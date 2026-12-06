# HANDOFF — Impl26 PhaseX Corte6504 (2026-12-06)

**Base efectiva aplicada por operador:** DEV **6500** (ZIP `scavium-netgen-phaseX.impl26.iter6496-6500.implementado.zip`) + 16 builds PASS + runner 6496–6500 PASS dos pasadas. **Nuevo delta no aplicado:** 6501–6504 SOBRE 6500. **TESTNET:** último binario confirmado 6488.24; aceptación real del pago histórico (claim `claim_e982cdf56e6c1377e70b66174e33d115`, hash `0x542a38850eba2c82058cb97d0bab18f06efc3982cb52d7491a81797293121497`, bloque 8980223) verificada SQLite/RPC/API, 2 cuarentenas, 0 signed unresolved, NRestarts=0. No volver a enviar fondos ni modificar las cuarentenas. Sin nuevo despliegue/operación VPS en 6501–6504.

## Implementación real 6501–6504

- 6501: fail-closed de configuración y estado público, sin POST en status desconocido, error HTTP o config malformada; orden de lecturas concurrentes y botonera consistente.
- 6502: verificación de identidad del reclamo al consultar, aislamiento de historial por destinatario y pausa sin polling infinito, conservando lectura explícita.
- 6503: regenerar CAPTCHA de un solo uso tras cualquier POST iniciado, manteniendo idempotency key ante ambigüedad; liberar singleflight incluso si falla el widget.
- 6504: si el operador pausa el Faucet durante una firma Wallet, no persistir ni enviar el reclamo una vez aprobada la firma anterior.

**Archivos productivos:** `cmd/scavium-faucet/internal/frontend/web/static/faucet.js`; contrato Go de la UI en `cmd/scavium-faucet/internal/frontend/frontend_test.go`. Los cambios NO tocan backend Go de pagos, firmas, watcher, nonces, journal, schema SQLite, redes o servicio systemd.

**QA:** runner `scripts/check-impl26-functional-6501-6504.sh` PASS x2; 4 nuevos casos Node por pasada más 14 regresiones Node por pasada, 20 pruebas Python por pasada (PX1/PX5.1/PX6.1); build Faucet Go PASS, go vet frontend PASS, go test focal frontend embed `-count=2` PASS. Primera corrida focal Go marcó FAIL por una aserción antigua `data.status || data.mode`; actualizada al contrato fail-closed y repetida PASS. Suite integral/race diferida.

**Pendientes reales:** PX1 SQLite histórica; PX5.1 firewall/XFF/proxy/roles red externa; PX5.2 navegador Wallet/CAPTCHA/historial e idempotencia en TESTNET; PX5.3 dos custodios/hardware; PX5.4 failover vivo; PX5.5 integrales/race; PX6.1 dos proveedores RPC realmente independientes/finalidad QBFT. **0 hitos generales nuevos cerrados.** Global 82% histórico, 18% pendiente; X.5 sin ponderación auditada. Numeración principal sigue **6505**. Protocolo en PROMPT_MAESTRO.

**Decisión:** aplicar delta 6501–6504 en DEV sobre 6500, ejecutar runner focal y `make clean && make build`. No pedir ZIP extra para ese paso. Antes de TESTNET plan Phase30, respaldo y aceptación de navegador sin nuevo pago; no inferir aceptación exterior desde pruebas sintéticas.
