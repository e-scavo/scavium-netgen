# AUDITORÍA — Impl26 PhaseX Corte6488.22

**Fuente reproducida:** paquete realmente aplicado por operador 6488.20 más delta publicado 6488.21 (no confirmado como aplicado). La entrega .22 es **cumulativa .21+.22** sobre el ZIP aplicado .20. Conservar archivo full base y el delta para reproducir sin dependencia del estado de este chat.

**Ciclo 1 implementación:** test Go nuevo con SQLite migrada real: `confirmed` y dos cuarentenas legitimadas a través del API transaccional, 3 reinicios simulados, arranque enabled/disabled, poll, no requeue, no apertura de destinatarios, hash y bloque preservados. Primera prueba PASS.

**Ciclo 2 ampliación:** caso de reserva `sending` desconocida añadida después de reinicios: bloquea startup y worker poll y preserva claim confirmado/quarantines. Segunda ronda `-count=2` PASS, sin relajar protecciones.

**Ciclo 3 aceptación read-only:** auditado el script .21; un recuento `2` no identifica necesariamente las dos mismas cuarentenas. Se añaden `--expected-quarantine CLAIM_ID:ADDRESS` y validación de decisión, chain, address y hashes SHA256, con casos negativos de sustitución, dato contradictorio y evidencia inválida. Python 14 tests PASS.

**Ciclo 4 loop real de worker:** se extendió el fixture para ejecutar `worker.Run` con emisor `panic` si intenta cualquier payout. El primer intento del test **falló** porque el timeout sintético de 60 ms cancelaba una operación SQLite a mitad de preflight; se corrigió el harness para cancelar solamente después de completar un ciclo válido. Reejecución `-count=2` PASS, cero sends.

**Ciclo 5 consolidación y QA:** runner reproducible de Go focal `-count=2` en `app`, `worker`, `maintenance/sending-quarantine`, `chain`, `store/sqlite` + Python 14 PASS; `go vet` PASS en los cinco paquetes, `py_compile` PASS. Log: `SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6488.22.log`. No suites generales/race, no full E2E nuevo y no intervención en VPS.

**Límites y seguridad:** los dos claim IDs de cuarentena y el pago real confirmado están documentados; el test usa SQLite temporal y datos sintéticos, no reinicia servicio remoto, no firma ni emite dinero. No cambian Go de producción, migraciones, `go.mod`/`go.sum`, Tx/ACK/signing/fences/worker/watcher ni configuración. Una prueba local de tres reinicios no certifica por sí sola el comportamiento operativo bajo SIGKILL/failover o reorg real.

**Criterios pendientes**: PX5.2 matriz Web/API formal, PX5.4 aceptación operacional de restart/recovery/no-rebroadcast y otros fallos, PX6.1 finality/reorg/failover y pendientes PX1/PX5.1/PX5.3/PX5.5/transversales. Cierre **parcial**: combinación de estado persistido después de tres reinicios simulados PASS; no declarar PX5.4 global cerrado. Global histórico 82%/18%, X.5 no recalculado.

**Decisión:** entregar incremental acumulativo .22 sobre última base aplicada .20; aplicar en DEV para obtener herramientas/regresiones, no desplegar nuevo Faucet en VPS por falta de cambios Go productivos. Próximo paso: aceptación read-only de datos ya confirmados y matriz de cierre.
