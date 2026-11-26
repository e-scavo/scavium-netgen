# SCAVIUM Faucet Impl26 — handoff corte 2860

Base aplicada: 2822. ZIP diferencial acumulativo 2823–2860. **NO APLICAR** todavía.

## Producción 2859–2860
`DequeueBatch` (SQLite) inspecciona antes de reservar toda la cola, incluso reclamos diferidos. Iter2859 rechaza identificadores de tipo BLOB y con espacios de borde; iter2860 rechaza destinatarios EVM BLOB, cero o inválidos. Continúan las validaciones de importes (1681) y cronología (2857). Se mantiene la transacción y se evita reserva parcial.

## Pruebas ejecutadas
`TestLegacy2859QueuedIdentityStorageFailClosed`, `TestLegacy2860QueuedRecipientStorageFailClosed` y pruebas 2857/2858: PASS 3 repeticiones. `TestDequeueBatch|TestLegacy285|TestLegacy2860`: PASS 2 repeticiones. `go vet` SQLite: PASS. Go 1.23.2 y dependencias offline. No suite integral, no E2E real.

## Pendiente
Reservas históricas v0 y finality/reorg transversal, PX1.1/PX1.2/PX1.3/PX6.1, RPC blockchain y ACK externo. E2E 0/46. 82% global histórico / 18% pendiente, sin recalibración. SQLite 32/32 PASS histórico por lotes, no certificación integral nueva. Continuar producción y focalizadas; el usuario realizará suite full tras aplicar una entrega funcional cerrada.
