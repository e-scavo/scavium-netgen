# SCAVIUM Faucet — PX5.4/PX6.1 — Evidencia de incidente y barrera de arranque (6457)

**Objetivo:** completar la unión local entre recuperación de operador y el control real de arranque/poll del worker, manteniendo **diagnóstico de solo lectura** separado de **reconciliación transaccional autorizada**. Las pruebas son locales con SQLite y RPC simulados: no prueban EVM/infraestructura productiva.

## Procedimiento

1. Detener de manera controlada las emisiones y conservar una copia SQLite **consistente** mediante SQLite backup/VACUUM INTO; no copiar `.db` ignorando WAL activo. Conservar evidencia de hash, nonce, chain ID, emisor y estado del worker. No borrar journal, reservations, markers ni fences.
2. Inspeccionar la copia y persistir un reporte NUEVO con permisos `0600`; el reporte no se sobrescribe y puede archivarse como constancia operativa:

   ```bash
   go run ./cmd/scavium-faucet/maintenance/recovery-inspect \
     --database /ruta/copia-consistente.db --chain-id 31337 \
     --rpc-url https://rpc-1.example --corroborate-rpc-url https://rpc-2.example \
     --min-confirmations 12 --report-file /ruta/incidente-001.json
   ```

3. **La salida no cero es intencional** si hay journal/barrera/reserva incierta: guardar `incidente-001.json`, no tratarla como falla de transporte ni como aprobación de pagar. La ausencia de marker y journal no implica que no haya una reserva `sending`: desde 6452 el inspector identifica `stranded_sending_without_journal`, reporta la clasificación y solicita revisión manual.
4. Para journales detached, revisar `rpc.status`, `operator.code` y los dos RPC. Un cambio de receipt (status/gas/index/bloque) o de header canónico durante la lectura da `rpc_unverified` y **nunca** `corroborated:true`. El resultado positivo con dos RPC tampoco equivale a finality universal ni otorga permisos.
5. En paralelo validar el arranque/poll normal del worker en entorno controlado: no continuar si está `sending` sin journal, hay signed attempt pendiente, marker, RPC inconsistentes, nonce ambiguo o pierde el fence. Un operador autorizado debe resolver de acuerdo con los mecanismos existentes y revalidar evidencia contra RPC real; el inspector **no llama** al reconciliador, no borra barreras y no rebroadcast.

## Evidencia local y aceptación pendiente

- `TestRecovery6452StrandedSendingReadOnlyAndManual`: read-only SQLite y revisión obligatoria ante sending sin journal.
- `TestRecovery6453ReportFileExclusiveAndIdentical`: reporte idéntico a stdout, 0600, `O_EXCL`, sin sobrescritura, también para retornos manuales.
- `TestLiveRecovery6454StrandedSendingCannotStartOrPoll`: startup enabled/disabled y poll bloqueados contra el mismo estado persistido, sin journal/marker nuevos.
- `TestDetached6455ReorgOrReceiptDriftNeverCorroborated`: fork a la misma altura, cambio de receipt y recibo faltante no se vuelven aceptación.

**PX5.4 no cerrado:** falta repetición con RPC EVM/worker real y reconciliación supervisada, permisos humanos y trazabilidad sin pagos duplicados. **PX6.1 no cerrado:** reorg/finality real pendiente. Mantener todos los cambios de emisión y SQL 001–101 intactos.
