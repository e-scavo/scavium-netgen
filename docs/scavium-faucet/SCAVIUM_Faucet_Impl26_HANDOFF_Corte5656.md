# SCAVIUM Faucet - Implementacion 26 - HANDOFF corte 5656

**Ultima base efectivamente aplicada: 5580. Ultimo corte generado: 5656. Proxima iteracion 5657.** El ZIP `scavium-netgen-phaseX.impl26.iter5581-5656.zip` es acumulativo frente a 5580 y preserva los cortes no aplicados 5591, 5605, 5620, 5630 y 5645. **NO APLICAR TODAVIA.**

## Ciclos reales del corte 5646-5656

1. RED verificable: `TestIter5646InMemoryWalletEligibilityUsesOneAccountingDay` y `TestIter5647PersistentWalletEligibilityUsesOneAccountingDay` fallaron con cinco y tres muestras de reloj. Con clock cruzando 23:59:59 UTC, la cuota global y los estados de tokens podian pertenecer a dias distintos.
2. GREEN: servicio de memoria calcula un `statusNow` por consulta; servicio persistente comparte uno con presupuesto global, tokenStatuses y cooldown por token. Sin cambios en payload HTTP, migraciones o writer economico.
3. Regresion: `TestPersistentReadServiceDailyBudgetSurvivesRecreation` fallo por usar un reloj ficticio una hora posterior al tiempo real; SQLite lo rechazo como `invalid_claim_timestamp` antes del rechazo economico. Solo se reparo el timestamp del test, sin alterar writer.
4. Integracion: test `TestIter5649WalletBothHTTPRoutesShareOneUTCDay`, con claims nativos y secundarios previos a medianoche, ejercita ambas rutas HTTP; PASS x3.
5. Correccion de compatibilidad: el preflight standalone de cooldown no debe leer reloj cuando no hay cooldown ni claim previo. Se preservo con centinela de tiempo cero y prueba `TestIter5650StandaloneCooldownSkipsClockWhenNoDecisionNeedsIt`, PASS x3.
6. Escenario mixto: `TestIter5651PersistentWalletCooldownAndBudgetShareClock` prueba cooldown residual + dos cuotas con un unico reloj, PASS x3.
7. Focal final: 114 principales + 68 subpruebas PASS, 0 FAIL, 5 paquetes. Vet sin tests 8 paquetes PASS; compilacion total Faucet PASS.
8. Consolidacion: auditoria y 3 documentos corte 5656, manifiesto, ZIP reconstruido contra 5580, comparacion 5645, CRC y SHA256.

**Archivos productivos modificados:** `internal/faucet/service.go`, `persistent_service.go`; nuevas pruebas en `faucet/eligibility_clock_snapshot_iter5646_test.go` y `httpapi/wallet_snapshot_clock_iter5649_test.go`. Modificacion de test heredado `persistent_service_test.go` para no simular futuro no valido. `docs/scavium-faucet/api.md` aclara semantica sin garantizar snapshot transaccional.

## Hitos y porcentaje

- PX1: faltan snapshots historicos originales y aceptacion externa.
- PX5.1: falta despliegue y verificacion de proxy, firewall, XFF restringido y roles reales.
- PX5.2: mejor coherencia de elegibilidad Wallet entre cuotas/cooldown y endpoints; faltan Flutter Wallet final, captcha/risk/campanas/proof/IP y aceptacion E2E completa.
- PX5.3: faltan custodia, rotacion Ed25519 y aprobacion independiente reales.
- PX5.4 y PX6.1: falta RPC EVM externo y E2E de finality/reorg.
- PX5.5: SQLite integral concluyente, race general y E2E historicos diferidos para el usuario.

**Porcentaje historico global: 82% implementado / 18% pendiente (+0 pp respecto a 5645).** No hay formula historica verificable del X.5, por hito ni del % funcional independiente: no inventar porcentajes. **Hitos generales nuevos cerrados: ninguno.**

**Validaciones:** 114 pruebas principales PASS + 68 subpruebas PASS en 5 resultados de paquete, -count=2, go vet -tests=false 8 paquetes PASS, go build Faucet PASS. SQLite integral, race general y E2E largos diferidos por acuerdo. Go 1.23.2 offline. No declarar validado Flutter, RPC EVM, proxy/firewall ni custodia Ed25519.

**Integridad heredada 5580:** siete hashes de tests discordantes con manifiesto original, log 5580 recuperado en 5591. No alterar esos tests sin evidencia. Manifiestos 5591-5645 son historicos; usar MANIFEST_Corte5656 para estado final. Mantener el audit append-only y tres documentos CorteN dentro del ZIP, mas log, manifiesto SHA256, CRC y SHA256 externo. No modificar fallback, XFF, revocacion ordinaria de tokens verificados, go.mod/go.sum o migraciones SQLite sin necesidad.

**Recomendacion NO APLICAR TODAVIA:** sin hitos generales cerrados; continuar progresando sobre claims/reconciliacion y contratos backend, sin solicitar suites integrales hasta tener un conjunto mas general.
