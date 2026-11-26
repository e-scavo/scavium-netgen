# SCAVIUM Faucet Implementación 26 — iteraciones 2758–2759


## Corte 2759 — Iteraciones 2758–2759 (26 noviembre 2026)

Base de aplicación del usuario: 2611. Incremental acumulativo NO aplicado: delta2611-2759.

- 2758: InspectDurableAck2749 ahora valida que un marcador broadcast_inflight del mismo claim tenga tx_hash TEXT exactamente igual al hash consultado. Evidencia RPC contradictoria se rechaza. Prueba con reapertura y marcador equivocado, correcto y BLOB.
- 2759: regresión de barrera RPC que bloquea Ack, liberación simulada de la barrera, ausencia de ACK automático, ACK posterior durable tras reapertura y rechazo de ACK duplicado. La eliminación directa de la barrera en la prueba NO constituye una vía de recuperación operativa; producción requiere ReleaseVerifiedBroadcastBarrier2705 con evidencia de cadena.
- Validación: go test SQLite -run TestAck(2744|2745|2749|2751|2752|2753|2754|2755|2756|2757|2758|2759) -count=4 PASS; go vet SQLite worker PASS. No se ejecutaron suites globales ni E2E blockchain.
- Estimación histórica: 82% implementado, 18% pendiente, E2E 0/46. Sin incremento por estas dos iteraciones.
- Pendientes: flujo integral RPC real y recuperación worker tras SIGKILL, ACK externo e idempotencia de extremo a extremo, reservas v0, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1, 46 certificaciones E2E.
- Próximo trabajo: implementar y probar integración de recuperación del worker después de SIGKILL con prueba de RPC simulada multiproceso, sin rebroadcast y sin saltar verificación de cadena.
- No solicitar aplicación del incremental hasta cierre funcional amplio.
