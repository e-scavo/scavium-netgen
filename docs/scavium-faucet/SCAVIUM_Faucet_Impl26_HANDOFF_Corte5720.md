# SCAVIUM Faucet - Implementacion 26 - HANDOFF corte 5720

**Ultima base aplicada 5580; ultimo corte generado 5720; acumulativo NO aplicado 5581-5720; proxima iteracion 5721. NO APLICAR TODAVIA.** Go 1.23.2 linux/amd64 offline, modulo Go compatible 1.23.2, deps v2.

## Ciclos 5706-5720

- 5706: RED prueba `TestIter5706DynamicCatalogSnapshotCannotBecomeStale` por drift de amount/symbol/decimals dinamicos (3 subcasos FAIL antes de corregir).
- 5707: GREEN con snapshot transaccional de payout en writer moderno, `invalid_token` y rollback.
- 5708: SQLite con dos conexiones, cambio de monto, denegacion, restauracion y replay historico PASS x3.
- 5709: Wallet challenge durable no consumido por rechazo y consumido una vez tras aceptacion PASS x3.
- 5710: regresiones + analisis; test historico Campaign1178 fallo por `token disable authority conflict`.
- 5711: prueba de control sobre ZIP 5705 intacto confirma identico FAIL preexistente; **no modificar revocacion ordinaria**.
- 5712: RED `TestIter5712PersistentEligibilityReflectsDurableAddressRateLimit`: estado elegible pese a cuota SQLite agotada.
- 5713: GREEN con `RateLimitExceededAt` (solo lectura) e integracion en `PersistentReadService.tokenStatusesAt5647`.
- 5714: contador inmutable tras 4 lecturas, rollover y evidencia negativa corrupta PASS x3.
- 5715: endpoints Wallet status/eligibility HTTP PASS x3.
- 5716: aislamiento multi-token y cambio runtime del limite persistente PASS x3.
- 5717: regresion Go focal -count=2 SQLite 36 principales/46 sub, Faucet 128 principales/12 sub, HTTP 10 principales/24 sub; total **174 principales y 82 subpruebas PASS, 0 FAIL**, no suites integrales.
- 5718: `go vet -tests=false` ocho paquetes productivos PASS; `go build ./cmd/scavium-faucet/...` PASS.
- 5719: docs API, auditoria append-only, tres documentos y log, no codigo.
- 5720: diferencial acumulativo completo vs 5580, CRC, SHA y continuidad, solo empaquetado.

## Archivos significativos

Nuevos productivos: `cmd/scavium-faucet/internal/store/sqlite/dynamic_snapshot_iter5707.go`, `rate_limit_snapshot_iter5713.go`. Modificados: `cmd/scavium-faucet/internal/store/sqlite/store.go`, `cmd/scavium-faucet/internal/faucet/persistent_service.go`. Pruebas: `dynamic_snapshot_iter5706_test.go`, `dynamic_snapshot_iter5708_test.go`, `rate_limit_snapshot_iter5714_test.go`, `eligibility_durable_rate_iter5712_test.go`, `eligibility_durable_rate_iter5716_test.go`, `wallet_durable_rate_iter5715_test.go`. API y auditoria append-only.

## Pendientes y limitaciones

Los escritores genericos legacy sin cooldown no se declaran protegidos por la nueva comprobacion economica de metadata; el escritor moderno usado por SQLite oficial esta cubierto. El snapshot de cuota publica solo evalua direccion, NO IP/fingerprint. PX1 snapshots/aceptacion; PX5.1 red proxy XFF; PX5.2 Flutter Wallet/captcha/riesgo/E2E; PX5.3 custodia/rotacion/aprobacion Ed25519; PX5.4/PX6.1 RPC EVM/reorg/finality; PX5.5 suites integrales/race/E2E del usuario diferidas. La migracion heredada 069 sigue pendiente de validacion local previa a aplicacion. No hubo cierre general adicional. Global 82%/18%, variacion 0 pp; X.5 e hitos individuales sin ponderacion historica verificable.

Siete hashes historicos del manifiesto 5580 no corresponden a sus ZIP tests. El fallo historico Campaign1178 se verifico sobre base 5705; no sustituir tests ni debilitar revocacion. Proximo ZIP `5581-N` relativo al aplicado 5580.
