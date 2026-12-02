# SCAVIUM Faucet - Implementacion 26 - HANDOFF corte 5755

**Base aplicada 5580; ultimo corte generado 5755 (NO aplicado); acumulativo pendiente 5581-5755; proxima iteracion 5756. NO APLICAR TODAVIA.** Entregar `5581-N` relativo a la base 5580, incorporando todas las etapas 5581-5755. Go1.23.2 offline y deps v2.

## Ciclos reales del corte 5741-5755

- 5741 RED: `Allow` aceptaba cuota existente con `created_at` anterior al bucket; prueba `TestIter5741RateLimitWriterRejectsOutOfBucketEvidence` FAIL. 5742-5743 GREEN x2, escritor valida `created_at`/`updated_at` dentro de bucket, rollback intacto y controles RateLimiter1783/5735 PASS.
- 5744-5746 RED: `GetWalletChallenge` aceptaba una direccion EVM historica lowercase pero writer atomico de claim y registro la rechazaban por comparacion EIP-55 estricta (`TestIter5745...`/`TestIter5746...` FAIL). 5747-5748 GREEN x2, seis consultas SELECT/UPDATE/commit usan `COLLATE NOCASE` sobre la direccion, ID exacto y consume-unico preservados; test con otra direccion rechazado.
- 5749 RED x2: `RateLimitExceededAt` aceptaba campos de timestamps SQLite BLOB de bytes parseables RFC3339. 5750 GREEN x3 agregando `typeof(created_at)` y `typeof(updated_at)` y preservando tolerancia temporal de 1s.
- 5751 prueba entre dos handles SQLite distintos, replay idempotente y consumo unico, cinco repeticiones PASS.
- 5752 barrido focal tres paquetes, 76 ejecuciones principales y 102 subpruebas PASS, cero FAIL (incluye `-count=2`). 5753 `go vet -tests=false` ocho paquetes PASS y `go build` Faucet PASS. 5754-5755 auditoria append-only, continuidad y ZIP; no nuevas funcionalidades en estas etapas.

## Archivos significativos intervenidos

`cmd/scavium-faucet/internal/store/sqlite/store.go`, `rate_limit_snapshot_iter5713.go`; nuevos tests `rate_limit_writer_chronology_iter5741_test.go`, `wallet_legacy_address_iter5745_test.go`, `rate_limit_snapshot_types_iter5749_test.go`, `wallet_legacy_crosshandle_iter5751_test.go`; auditoria y documentos del corte. Sin eliminaciones ni renombramientos. No se modificaron go.mod, go.sum o migraciones SQLite.

## Pendientes, limites y acuerdos

Ningun hito general cerrado adicional; tres bloques internos focales cerrados. Global historico 82%/18% sin cambio; X.5 y porcentajes individuales no ponderados. PX1 snapshots/aceptacion, PX5.1 proxy/firewall/XFF/roles operativos, PX5.2 integracion Flutter Wallet/captcha/riesgo/proof-IP/campanas/E2E, PX5.3 Ed25519 custodia/rotacion/aprobacion independiente, PX5.4/PX6.1 EVM externo finality/reorg, PX5.5 SQLite integral/race/E2E del usuario diferidos. Migracion 069 incluida desde 5705 necesita upgrade de datos reales. Campaign1178 preexistente en 5705 permanece sin modificar; siete discrepancias historicas de hash de 5580 sin arreglo especulativo. No tocar revocacion ordinaria verificada, fallback ni confianza proxy. Tests focales no certifican infraestructura desplegada ni integracion Flutter completa.
