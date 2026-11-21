# Impl26: iteraciones 1592-1594 - errores de envio y persistencia

Base acumulativa: iter1591, aplicable sobre la base 1471. No aplicar aun: se mantienen hitos acumulados para entrega posterior.

## 1592: fallo del envio y fallo de Fail

En `worker.processBatch`, si `sender.Send` falla y `queue.Fail` tampoco puede persistir el resultado, el error retornado debe conservar las dos causas (`errors.Join`). El estado de la cola no se presume modificado. Test: `TestIter1592FailPersistencePreservesBothErrors`.

## 1593: cancelacion concurrente al fallo RPC

Un fallo RPC que coincide con `ctx.Err()` no acredita ausencia de broadcast. El claim sigue reservado para reconciliacion; se conservan el fallo RPC y la cancelacion. Test: `TestIter1593SendErrorPreservesConcurrentCancellation`.

## 1594: fallo Ack despues de envio y cancelacion

Un envio exitoso puede quedar sin Ack persistido. Si simultaneamente se cancela el contexto, conservar ambas causas sin reencolar el claim. Test: `TestIter1594AckFailurePreservesConcurrentCancellation`.

## Pruebas realizadas

- `go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/worker`: PASS
- `go test -count=1 -race -timeout=180s ./cmd/scavium-faucet/internal/worker`: PASS
- `go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/faucet`: PASS

No se ejecutaron en esta pasada las aceptaciones integrales normal, race, multiproceso, ni los testigos live de los 46 contratos PhaseX. El porcentaje historico 82% implementado / 18% pendiente no cambia por estos hitos.
