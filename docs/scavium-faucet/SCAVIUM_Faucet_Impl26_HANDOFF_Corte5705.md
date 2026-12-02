# SCAVIUM Faucet - Implementacion 26 - HANDOFF corte 5705

**Base aplicada 5580, ultimo generado 5705, acumulativo NO aplicado 5581-5705, proxima 5706, NO APLICAR TODAVIA.** Go 1.23.2 offline con dependencias v2.

## Ciclos reales del corte 5694-5705

- 5694: RED SQLite por direccion lowercase invisible para checksum EIP-55; GREEN en LastCooldownApprovalAt, LastClaimByAddress, LastClaimByAddressAndToken, ListClaimsByAddressPage y writer atomico.
- 5695: revision de contrato de direccion canónica por token e idempotencia, sin extender XFF/proxy.
- 5696: RED por `EXPLAIN QUERY PLAN` de lectura NOCASE sin busqueda indexada; GREEN con migracion nueva `069_claim_address_nocase_index.sql` e indice `idx_requests_address_nocase_5696`.
- 5697: test SQLite cerrado/reabierto con fila historical recaseada, historial, ambos endpoints HTTP Wallet y rechazo de nuevo claim con cooldown; PASS x3.
- 5698: upgrade a 069 desde estado anterior simulado, preserva claim e idempotencia del migrador; PASS x4.
- 5699: RED dos adaptadores elegibles para ERC20 Decimals=256 creado sin Config.Validate; helper `validClaimTokenMetadata5699` compartido en estados Wallet y admision; GREEN x3.
- 5700: ERC20 Decimals=255 sigue admitido y elegible memoria/SQLite; PASS x3.
- 5701: ambas rutas de Wallet devuelven invalid_token para metadata no representable en memoria/SQLite; PASS x3.
- 5702: barrido cruzado -count=2 tres paquetes: SQLite 22 principales PASS, Faucet 34 principales/20 subpruebas PASS, HTTP 10 principales/28 subpruebas PASS. Total 66 + 48 PASS, 0 FAIL.
- 5703: migraciones focales adicionales PASS; vet -tests=false 8 paquetes y build completo Faucet PASS.
- 5704: auditoria append-only, documentacion API, continuidad y log. Solo documental.
- 5705: ZIP completo diferencial vs base 5580, CRC, manifiesto, SHA y tres documentos. Solo consolidacion.

## Archivos significativos

Productivos: `cmd/scavium-faucet/internal/store/sqlite/store.go`, `cooldown_approval_iter5633.go`, `cmd/scavium-faucet/internal/faucet/service.go`, `persistent_service.go`, migracion `cmd/scavium-faucet/migrations/069_claim_address_nocase_index.sql`.
Pruebas nuevas: `store/sqlite/claim_address_case_iter5694_test.go`, `claim_address_case_index_iter5696_test.go`, `claim_address_case_upgrade_iter5698_test.go`, `httpapi/wallet_legacy_case_iter5697_test.go`, `faucet/claim_invalid_token_metadata_iter5699_test.go`, `httpapi/wallet_invalid_token_iter5701_test.go`. API y auditoria append-only.

## Estado y advertencias

Dos bloques internos cerrados; ningun hito general nuevo cerrado. PX1, PX5.1, PX5.2 Flutter y aceptacion, PX5.3 Ed25519, PX5.4/PX6.1 EVM externo y PX5.5 suites integrales continuan pendientes. 82%/18% global (+0 pp), X.5 sin ponderacion. Suite SQLite integral, race y E2E largos DIFERIDOS para el usuario. El indice NOCASE se valido por EXPLAIN y upgrade temporal, NO benchmark masivo ni instalacion productiva.

Anomalia previa manifiesto 5580 (7 hashes) sigue documentada. No alterar auditoria arriba ni reemplazar tests historicos sin evidencia. Siguiente ZIP 5581-N acumulado respecto de 5580, no 5706-N aislado.
