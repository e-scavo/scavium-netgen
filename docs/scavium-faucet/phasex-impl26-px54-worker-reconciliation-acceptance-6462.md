# SCAVIUM Faucet — PX5.4/PX6.1 — Aceptación de reconciliación por worker (6462)

**Objetivo:** probar la conexión funcional entre inspección RPC de solo lectura y reconciliación real con fence, frente a la misma evidencia SQLite duradera. El inspector NO autoriza pagos, no modifica SQLite, no libera barreras y no rebroadcast. La transición de `sending` a `confirmed` solo ocurre por el reconciliador existente con recibo exitoso canónico, mínimo de confirmaciones y fence vigente.

## Contratos demostrados con pruebas focalizadas

- `TestDetached6458InspectionToFencedRecoveryAndRestart` (maintenance/recovery-inspect): crea un intento de transacción EIP-155 firmado genuinamente en SQLite de laboratorio y retira el marcador RPC (journal *detached*). Dos observadores RPC sintéticos concordantes emiten informe `detached_signed_receipt_manual_reconciliation`, con `payout_authorized=false` y `fence_release_authorized=false`. Sin tocar la DB, el reconciliador `ReconcileConfirmedSignedTransactionsOnce345` comprueba sucesivamente: confirmaciones insuficientes (sin ACK), fork canónico (sin ACK) y recibo canónico exitoso confirmado (un solo ACK). Cierra/reabre SQLite y reconcilia otra vez (cero ACK nuevos). El cliente de prueba no implementa envío: un rebroadcast provocaría fallo de la prueba.
- `TestLiveStartup6460DetachedJournalCanonicalRecovery` (app): misma secuencia funcional pasando por `liveStartupRecovery475` de producción, no solo el Store. Recibo ausente, fallido y no canónico bloquean arranque y preservan el journal. Recibo válido suficientemente confirmado genera un único registro y, tras reabrir SQLite, startup no genera un segundo. No se envían transacciones.
- `main.go` del inspector: para `stranded_sending_without_journal`, se agrega `sending_claim_id` y `sending_updated_at_utc` al informe read-only, sin direcciones ni claves. Ayuda a identificar el caso concreto para investigación humana sin consultas ad hoc de escritura.
- Regresiones existentes de reorg durante observación (6455) y barrera de arranque ante reserva huérfana (6454) permanecen PASS.

## Separación de autoridad

1. Congelar el worker y generar backup SQLite consistente (WAL incluido). Preservar journal, marker y registro de operador.
2. Ejecutar `maintenance/recovery-inspect` sobre **copia consistente**: registrar informe JSON privado (`--report-file`). Su exit no cero ante evidencia pendiente significa revisión humana obligatoria, no problema a eludir con un retry.
3. Verificar identidad EVM (chain ID y génesis), recibo y bloque canónicos y finality con fuentes independientes. Ante ambigüedad, fork, recibo fallido o ausente, **no reiniciar emisiones, no borrar reservas y no retransmitir**.
4. Únicamente mediante el procedimiento separado, aprobado y con fence persistente, el reconciliador del worker puede reconocer un pago exitoso canónico. Reinspeccionar la SQLite consistente y verificar el ACK singular tras reinicio. El inspector jamás ejecuta ese paso.

## Restricciones de prueba y criterios de cierre restantes

**Verificado localmente:** SQLite real de laboratorio, firmas EIP-155, receipt/fork/finality RPC simulados, fence de la librería y reapertura de DB, worker startup real, regresión y go vet/build. **No verificado:** EVM real, consenso/finality real, permisos operativos ni incidente real con worker/despliegue. PX5.4 y PX6.1 siguen ABIERTOS. Se mantienen diferidas por acuerdo las suites SQLite integral, general Go, race y E2E prolongados.
