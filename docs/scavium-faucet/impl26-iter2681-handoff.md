# SCAVIUM Faucet — impl26 corte 2681

Base aplicada por usuario: **2611**. Corte anterior no aplicado: **2680**.

## Hito 2681

Se agregó `cmd/scavium-faucet/internal/store/sqlite/sender_same_claim_iter2681_test.go`.
Dos instancias de `EthSender` con conexiones SQLite independientes compiten por **el mismo** reclamo reservado. Se comprueba exactamente una llamada a RPC simulado, una preparación firmada durable, ausencia de ACK implícito y rechazo seguro del segundo emisor. Complementa la competencia de reclamos distintos de iter2679.

Pruebas focalizadas: `go test ... -run 'TestSender(2681|2679)' -count=3` PASS; `go test -race ... -run 'TestSender(2681|2679)' -count=2` PASS; `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS, con Go 1.23.2 y caché offline. No se ejecutaron suites generales.

## Límites y siguiente tarea

No se introdujeron cambios de producción ni se certificó un nodo RPC real. Falta cerrar el protocolo durable de fencing entre reconciliación concurrente y RPC en curso; luego completar recuperación RPC-journal-ACK, versión 0, finality/reorg, PX1.1/1.2/1.3/6.1 y los 46 contratos E2E. Estimación histórica 82%/18%, sin recalibrar. No aplicar todavía.

La entrega debe ser un **delta respecto de la base 2611**, no un repositorio completo, manteniendo todos los cambios 2612–2681.
