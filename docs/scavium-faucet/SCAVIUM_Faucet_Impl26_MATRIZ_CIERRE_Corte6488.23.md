# Matriz de cierre funcional — Impl26 PhaseX Corte6488.23

## Resultado acreditado (no extrapolar)

**Aceptación nominal real en TESTNET con binario 6488.20**, reportada por el operador el 2026-12-05:
`claim_e982cdf56e6c1377e70b66174e33d115` y tx
`0x542a38850eba2c82058cb97d0bab18f06efc3982cb52d7491a81797293121497`
confirmados, bloque `8980223`, 1 SCAV recibido, y dos cuarentenas originales preservadas. PID 612140
activo y NRestarts=0 **solo en ese muestreo**. Esta afirmación no autoriza nuevos pagos ni
presupone estado posterior del servicio. Testing sigue con binario 6488.20 hasta nuevo aviso;
.21/.22/.23 no cambian producción.

## PX5.4 — recuperar sin repago

| Criterio | Evidencia actual | Estado |
| --- | --- | --- |
| Pago web/worker/RPC confirmado y persistido | SQLite y watcher de TESTNET 6488.20 | **PASS real, nominal** |
| Cuarentenas previas conservadas | `operator_quarantines=2` en observación operador | **PASS real, nominal** |
| Tres reaperturas de SQLite con 1 confirmed + 2 paused | `TestLiveRestart6488_22ConfirmedPayoutWithTwoQuarantines` | **PASS offline** |
| SIGKILL real de proceso local, tres sucesores; cero envío | `TestPX54Process6488_23ActualSIGKILLSuccessorsNoReplay` usando `panicSender6488_22` | **PASS offline**, no servidor real |
| Nueva reserva `sending` desconocida bloquea successor | Child 6488.23; test 6488.22 | **PASS offline** |
| Pérdida de respuesta ACK, lease fencing, journal/reorg | Test2301, 2951, 3215, 2915, 3002, 816 | **PASS focal offline** |
| Restart controlado con binario real de testing, después confirmar estabilidad SIN retransmisión | Repetir verificador read-only, registrar `systemctl`, comparación histórica | **PENDIENTE operativo** |
| Failover de nodo RPC durante recuperación con identidad canónica estable | Pruebas existentes + aceptación de proveedor real | **PENDIENTE operativo** |

**Importante:** en el test SIGKILL, si el dueño murió dejando un fence vigente,
la sucesión debe esperar su expiración; el test simula el paso del tiempo **solo en
SQLite temporal** y diferencia `owner=''` con expiry-sentinel (no lo modifica).
No borrar manualmente fences, bloqueos ni journals en testing.

## PX6.1 — canonicalidad, finalidad y failover

| Criterio | Evidencia actual | Estado |
| --- | --- | --- |
| Hash Besu del recibo coincide con hash RPC canónico | Consulta RPC real de 6488.18 / confirmación 6488.20 | **PASS real nominal** |
| Segunda lectura y rechazo de reorg/recibo revertido | Regresiones watcher/SQLite; matriz .22/.23 | **PASS offline** |
| Comparación de cadena, transacción, recibo, bloque leído dos veces y profundidad desde DOS RPC configurados | Verificador read-only .23, 17 pruebas Python | **PASS simulado; ejecución en dos proveedores reales PENDIENTE** |
| Independencia real de proveedores/validators, políticas de finalidad y reorg real | No probadas en esta intervención | **PENDIENTE** |

El verificador **no firma, no envía transacciones, no modifica SQLite**. Con
`FAUCET_ACCEPTANCE_SECONDARY_RPC_URL` consulta también el segundo RPC: `eth_chainId`,
`eth_getTransactionByHash`, `eth_getTransactionReceipt`, dos lecturas de
`eth_getBlockByNumber` y `eth_blockNumber`; exige mismo hash canónico y profundidad
mínima. Rechaza la misma URL normalizada como *segundo* endpoint. Dos URLs distintas
no garantizan operadores, nodos ni independencia de consenso; no afirmar finalidad.

## PX5.2 y pendientes transversales

- PX5.2: pago web/CAPTCHA/worker/EVM/watch real nominal PASS. **Falta evidencia pública
  formal** del claim `confirmed`, estado/address/cooldown y matriz de roles/orígenes,
  sin nuevos pagos. `verify-scavium-faucet-confirmed-e2e.py --base-url ...` ayuda con
  paridad básica, no sustituye toda la matriz de UX/API.
- PX1: restore/migraciones SQLite y ejercicios de recuperación integral pendientes.
- PX5.1: TLS/proxy/roles de despliegue bajo matriz formal pendiente.
- PX5.3: signer rollover/hardware pendientes.
- PX5.5: pruebas integrales/race general diferidas por acuerdo; el operador las ejecuta localmente.
- X.5: denominador ponderado no auditado; **no inventar porcentaje**.

## Procedimiento read-only para evidencia TESTING (sin reiniciar ni emitir fondos)

Copiar `scripts/verify-scavium-faucet-confirmed-e2e.py` a la VPS y ejecutar la
comprobación descrita en `SCAVIUM_Faucet_Impl26_ACCEPTANCE_RESTART_Corte6488.22.md`
con los dos `--expected-quarantine` originales. Si existe un **segundo** RPC de
confianza, añadir en el entorno (no en historial de comandos):

```bash
export FAUCET_ACCEPTANCE_SECONDARY_RPC_URL="${FAUCET_ACCEPTANCE_SECONDARY_RPC_URL:?configure_second_trusted_rpc_first}"
```

La variable solo se utiliza si ya estaba configurada con un endpoint real; no
inventar un valor de ejemplo ni exponer URLs con tokens en logs o chat. Para
nodos HTTP privados añadir `--allow-http-rpc`. Las respuestas de aceptación no
incluyen URLs del proveedor. Guardar JSON de ambas ejecuciones (antes y después
de un restart **autorizado y supervisado por el operador**, si decide realizarlo),
con fecha UTC, PID, NRestarts, hash/altura, cuarentenas y ausencia de nueva emisión.
No se automatiza el restart: es una acción operativa independiente y requiere
verificar que no existan reclamos activos no resueltos.

**Decisión del corte:** ampliar cobertura y preparar evidencia, no declarar
PX5.4/PX6.1 cerrados todavía. Base aplicada efectiva: .22; delta .23.
