# SCAVIUM Faucet — continuidad iter2998


## Corte 2998 — reconciliación HTTP JSON-RPC (iteraciones 2993–2998)

- Base aplicada por el usuario: **2822**. Incremental acumulativo pendiente: **2823–2998**. No aplicar hasta indicación de cierre.
- 2993: `InspectSignedAttempt` sobre `ethclient` HTTP: finality con dos confirmaciones y observación pendiente con una.
- 2994: reorg canónico simulado por cambio de encabezado, rechazo de finality y recuperación.
- 2995: caída HTTP del recibo, `null` (NotFound) y recuperación sin certificar el pago indebidamente.
- 2996: `InspectPersistedPayout` integral por HTTP valida hash, firma, nonce, chainID y profundidad.
- 2997: interrupción RPC y ausencia temporal de recibo no autorizan resolución; recuperación verificada.
- 2998: reorg tardío durante la segunda fase de validación del pago persistido se rechaza; recuperación verificada.
- Archivo de pruebas: `cmd/scavium-faucet/internal/chain/signed_reconciliation_http_iter2993_test.go`.
- Evidencia real: `go test -count=3 -run 'Test(SignedRecovery299[345]|PersistedRecovery299[678])' ./cmd/scavium-faucet/internal/chain` PASS.
- Suites completas `chain` y `worker` PASS; `go vet` en ambos PASS.
- **No se modificó producción en esta ronda.** Pruebas HTTP sobre servidor controlado, no nodo EVM real.
- Estimación histórica no recalculada: 82% implementado / 18% pendiente; 0/46 contratos E2E certificados formalmente.
- Próximo trabajo: integración de reconciliación del watcher con el journal SQLite y ACK de worker, nodo EVM controlado, PX1.3, PX6.1 y suite SQLite completa.
