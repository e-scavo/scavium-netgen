# SCAVIUM Faucet - Implementacion 26 - HANDOFF corte 5780

**APLICADA: 5580. GENERADA: 5780 NO aplicada. Proxima: 5781. Diferencial acumulativo 5581-5780. NO APLICAR TODAVIA.** Continuar sobre el contenido generado 5780, mantener siempre diferencial acumulativo contra 5580 mientras usuario no indique nueva base aplicada.

## Ciclos verificados 5769-5780

- 5769 RED: tipos SQLite BLOB con contenido textual valido se aceptaban por Get, Consume y writers Wallet de claim/registro. Tras corregir escenario RED, se observan fallas reales en cinco campos (en writers cuatro, porque address BLOB ya fallaba).
- 5770 GREEN: `typeof(...)=text` en dos lecturas, dos SELECT de writers y dos verificaciones precommit. GREEN x3.
- 5771 RED: `created_at`, `expires_at`, `consumed_at` malformados devolvian errores Go de parseo en vez de ErrWalletChallengeInvalid en Get y Consume. 5772 GREEN: normalizacion de seis retornos, PASS x3.
- 5773 integracion durable: BLOB rechazado sin consumir challenge ni reservar idempotencia; reparacion -> confirmacion -> replay -> segundo claim denegado. PASS x4.
- 5774 cross: SQLite, Faucet y HTTP 110 principales +104 subpruebas PASS, incluidas repeticiones; 5775 `go vet` ocho paquetes y `go build` PASS.
- 5776 RED y GREEN: `CreateWalletChallenge` aceptaba ID con espacios que Get/Consume prohibian; se rechaza en Create sin persistir, y la ID canonica funciona, PASS x3.
- 5777 final: SQLite/Faucet/HTTP 112 principales +104 subpruebas PASS, cero FAIL; `go vet -tests=false` ocho paquetes PASS; `go build ./cmd/scavium-faucet/...` PASS. Todas focales, no SQLite integral ni race.
- 5778 revision de cambios; 5779-5780 auditoria append-only, documentos, log, manifiesto, CRC, SHA256 y diferencia contra base aplicada 5580. No contarlas como nuevas implementaciones funcionales.

Archivos intervenidos directamente en esta sesion: `cmd/scavium-faucet/internal/store/sqlite/store.go`, cuatro nuevos tests (`wallet_storage_types_iter5769_test.go`, `wallet_malformed_dates_iter5771_test.go`, `wallet_storage_repair_iter5773_test.go`, `wallet_id_roundtrip_iter5776_test.go`), `docs/scavium-faucet/api.md`, auditoria y documentos de continuidad.

## Pendientes

PX1: snapshots y aceptacion; PX5.1: proxy, XFF, firewall, roles reales; PX5.2: Flutter Wallet/captcha/riesgo/proof-IP/campanas/E2E; PX5.3: Ed25519 rotacion, custodia, aprobacion independiente; PX5.4/PX6.1: RPC externo finality/reorg; PX5.5: SQLite integral/race/E2E historicos diferidos. Migracion 069 debe probarse con DB real al aplicar. Campaign1178 falla PREEXISTENTE en 5705, no tocar revocacion. Anomalia 7 hashes base 5580 sin restauracion ficticia. **82% global/18% pendiente +0 pp, X.5 sin ponderacion, cero hitos generales nuevos cerrados; NO APLICAR TODAVIA.**
