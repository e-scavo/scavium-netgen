# SCAVIUM Faucet Impl26 — handoff corte 2862

Base aplicada: 2822. Incremental acumulativo 2823–2862. **NO APLICAR** todavía.

## Producción
Iter2861: `DequeueBatch` valida `typeof(token_type)` y `typeof(token_address)` en toda la cola, incluso diferidos; rechaza BLOB, tipo desconocido y contrato ERC20 inválido/cero.
Iter2862: valida `typeof(reason/token_id/token_symbol/campaign_id/invitation_code/status)` como TEXT para todas las filas en cola. Todas las comprobaciones ocurren antes de reservar, dentro de la transacción.

## Evidencia
Pruebas focalizadas 2857–2862 PASS 3 repeticiones; `TestDequeueBatch|TestLegacy286|TestLegacy285` PASS 2 repeticiones; `go vet` SQLite PASS. Go 1.23.2, cache offline. No suite integral ni E2E externa.

## Pendientes
Reservas históricas v0 y finality/reorg transversal, PX1.1/PX1.2/PX1.3/PX6.1, RPC blockchain y ACK externo. E2E 0/46. 82% global histórico / 18% pendiente sin recalibración. SQLite 32/32 PASS histórico por lotes. Usuario ejecutará suite completa al aplicar un cierre funcional.
