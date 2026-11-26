# Impl26 iter2619 - preflight de unicidad de hash de transaccion

Base: ZIP acumulativo 2618, desde 2404.

Cambio funcional: el preflight de `ReconcileConfirmedSignedTransactions` rechaza hashes de transaccion no vacios repetidos entre claims distintos en el mismo lote, antes de confirmar el primer claim. El hash cero se mantiene compatible con inspecciones no resueltas. No sustituye la unicidad durable entre procesos ni la certificacion integral RPC/journal/ACK.

Prueba: `TestReconciliation2619RejectsCrossClaimTransactionReuse` (tres escenarios). `go test ... -run 'TestReconciliation261(6|9)' -count=2` PASS. Regresion seleccionada con count=3 PASS. Intento de -race y vet conjunto excedio limite de herramienta, NO certificado.

Pendientes: version 0 historica, cierre multiproceso RPC/journal/ACK, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1, 46 contratos E2E, suites integrales diferidas. Estimacion historica 82%/18%, sin recalibracion.
