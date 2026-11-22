# PhaseX impl26 — iteraciones 1829–1830: reserva exclusiva y cronologia del journal

## Iter1829 — Revalidacion de cronologia historica en snapshot

`DequeueOneForPayout` ya ejecuta `inspectPayoutReservationBlockers` dentro de la transaccion de reserva. El inventario inspecciona todas las filas del journal, valida RFC3339Nano y rechaza resoluciones anteriores a su preparacion. El `UPDATE` repetia las comprobaciones temporales con `julianday()`, que redondea fracciones de segundo y puede discrepar con la validacion de Go. Se eliminaron exclusivamente esos dos predicados redundantes; se mantienen los predicados SQL de exclusividad, existencia, estado, identidad, nonce y hash. Si una conexion concurrente modifica el journal entre lectura y escritura, SQLite WAL impide promocionar el snapshot obsoleto a escritor y se reintenta toda la transaccion.

Prueba: `TestExclusivePayout1829HistoricalNanosecondInversionFailsClosed`: una resolucion un nanosegundo anterior bloquea la reserva y preserva el estado `queued`.

## Iter1830 — Historial resuelto con offsets equivalentes

Prueba: `TestExclusivePayout1830ResolvedOffsetHistoryAllowsReservation`: un registro historico resuelto con preparacion y resolucion equivalentes, expresadas con offsets distintos, permite reservar un claim nuevo sin saltarse las protecciones de journal pendiente.

## Evidencia offline

- Pruebas 1829–1830: PASS.
- Regresiones seleccionadas de reserva exclusiva, journal y reloj de dequeue: PASS.
- Race focalizado 1829–1830: PASS.
- Suite SQLite completa: INTERRUMPIDA por timeout; NO se considera PASS.
- EVM/Wallet/testnet reales: DIFERIDOS por acuerdo.

## Estado contractual

Sin nuevos testigos PX1.1/PX1.2/PX1.3/PX6.1 certificados ni cierre integral de X.1–X.7. Estimacion historica 82% implementado / 18% pendiente. No aplicar este WIP.
