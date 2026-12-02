# SCAVIUM Faucet - Implementacion 26 - HANDOFF corte 5740

**Ultima base aplicada 5580, ultimo corte generado 5740, acumulativo pendiente 5581-5740, proxima iteracion 5741. NO APLICAR TODAVIA.** Go1.23.2 linux/amd64 offline, deps v2.

## Ejecucion 5721-5740

- 5721 RED x2: writers catalog-aware legacy de campaña y diario aprobaban metadata dinamica desactualizada. `red5721.log`.
- 5722 GREEN: validacion bajo BEGIN IMMEDIATE en los dos writers; `green5722.log` PASS x3.
- 5723 Wallet legacy sin cooldown: no consumir challenge ni idempotencia ante metadata obsoleta; replay historico tras restauracion PASS x3.
- 5724 analisis exploratorio de claves no canonicas sin defecto; test temporal descartado, no se contabiliza como cambio productivo.
- 5725 primera regresion detectada en `TestDynamicBudgetUsesCurrentCatalogValueInsideClaimTransaction` y `TestDynamicBudgetRejectsDisabledTokenInsideClaimTransaction`; corrige precedencia de budget/cooldown vs snapshot antes de invitacion/proof/INSERT. PASS en `cross5725b.log`.
- 5726 dos conexiones SQLite, edicion desde una, rechazo durable desde otra, restauracion, disable posterior y replay PASS x4.
- 5727 primer barrido 84 principales/49 subpruebas PASS; 5728 go vet 8 paquetes y build PASS; 5729-5730 documentacion y ZIP intermedio verificado.
- 5731 RED x2: cuota read-only SQLite acepta created_at o updated_at futuro dentro del bucket (`red5731.log`).
- 5732 GREEN inicial rechaza evidencia futura; 5733 prueba de evidencia contemporanea/ventana siguiente PASS x5.
- 5734 regresion heredada detectada por desfase subsegundo entre instante de status y commit de Allow. Faucet TestIter5712 FAIL x2, no se oculto.
- 5735 corrige tolerancia acotada de un segundo; prueba de desfase real y corrupcion x4 PASS.
- 5736 regresion final 92 ejecuciones principales + 53 subpruebas PASS (repeticiones -count=2, SQL 36/18, Faucet 30/8, HTTP 26/27); 5737 vet 8 paquetes y build PASS.
- 5738-5740 auditoria append-only, corte y empaquetado, sin nueva funcionalidad.

## Archivos significativos

`cmd/scavium-faucet/internal/store/sqlite/store.go`, `rate_limit_snapshot_iter5713.go` modificados. Nuevas pruebas `dynamic_legacy_snapshot_iter5721_test.go`, `dynamic_legacy_wallet_iter5723_test.go`, `dynamic_legacy_crosshandle_iter5726_test.go`, `rate_limit_future_iter5731_test.go`. Auditoria append-only, documentos de 5730 y 5740, log/manifiesto SHA. ZIP incluye acumulado previo 5581-5720 sin perder modificaciones.

## Pendientes

PX1 snapshots y aceptacion; PX5.1 proxy/firewall/XFF/roles reales; PX5.2 Flutter Wallet final/captcha/riesgo/proof-IP/campanas/E2E; PX5.3 custodia/rotacion/aprobacion Ed25519; PX5.4/PX6.1 RPC EVM y finality/reorg externos; PX5.5 SQLite integral, race general y E2E historicos diferidos. Generic noncatalog writers mantienen contrato y requieren revision separada. Migracion 069 heredada requiere validacion local del usuario. Campaign1178 FAIL preexistente en codigo 5705, autoridad de revocacion intacta. Siete discrepancias antiguas de hashes 5580 sin restauracion especulativa. Global 82%/18% sin cambio, X.5 no ponderado.
