# Iter2565-2566: frontera durable de ACK y evidencia de submission

Fecha: 2026-11-25. Base aplicada: 2404. Incremental acumulativo: 2566, sin aplicar.

## Hallazgo y correccion de produccion
`Store.Ack` verificaba limites de contadores y orden de timestamps pero admitia valores no nulos de `BlockNumber` o `GasUsed` en el instante de submission, asi como un solo timestamp. El worker ya rechazaba esos casos, pero otros callers de SQLite podian evitar esa barrera.

`cmd/scavium-faucet/internal/store/sqlite/store.go` ahora rechaza ambos casos antes de insertar transaccion y resolver journal. Se mantiene compatibilidad legacy con ambos timestamps ausentes y contadores cero.

## Evidencia ejecutada
- TestAck2565SubmissionEvidenceAtomicRollback: cuatro escenarios de rechazo y retry valido, PASS.
- TestAck1747RejectsUnrepresentableChainCountersAtomically: PASS.
- Regresiones focalizadas Ack2565/2423/2424/2425/2441/1747/2195/2196/2197, count=2: PASS.
- Regresiones Ack2565/2423/2424 con -race: PASS.
- go vet SQLite: PASS.
- No se ejecuto suite SQLite integral, ni blockchain/Wallet/fondos reales.

## Limites y pendientes
No demuestra por si solo el cierre end-to-end RPC -> journal -> ACK. Faltan SIGKILL en puntos internos de Commit, recovery/finality/reorg, PX1.1/1.2/1.3/6.1 y certificacion 46 contratos. Estimacion historica 82% implementado / 18% pendiente, 0/46 formalmente certificados.
