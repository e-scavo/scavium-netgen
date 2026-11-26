# SCAVIUM Faucet Impl26 - Corte 2755


## Continuidad 2754-2755 (26/11/2026)
Base aplicada: 2611. Incremental acumulativo NO aplicado: 2755.
2754: InspectDurableAck2749 rechaza resolved_at no nulo con storage class distinto de TEXT, tanto en sending como en sent; regresion TestAck2754RejectsNonTextResolution.
2755: la consulta de ACK verifica propiedad global del hash incluso cuando el reclamo sigue sending; regresion TestAck2755PendingClaimRejectsForeignHashOwnership con fila historica contradictoria.
Evidencia: go test ./cmd/scavium-faucet/internal/store/sqlite -run 'TestAck(2749|2751|2752|2753|2754|2755)' -count=3 PASS; go vet ./cmd/scavium-faucet/internal/store/sqlite ./cmd/scavium-faucet/internal/worker PASS.
No se corrieron suites generales, race ni blockchain real. No se certifico ACK externo ni E2E. Estimacion historica 82% implementado / 18% pendiente; certificaciones 0/46.
Proximo bloque: recuperar worker real tras perdida de respuesta y reinicio, con prueba de no retransmision; luego reservas v0, finality/reorg y PX1.1/PX1.2/PX1.3/PX6.1. No solicitar aplicar hasta cierre funcional amplio.
