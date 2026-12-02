# SCAVIUM Faucet - Implementacion 26 - HANDOFF corte 5730

**APLICADA: 5580. GENERADA: 5730. PENDIENTE DE APLICAR: 5581-5730. PROXIMA: 5731. NO APLICAR TODAVIA.** Go 1.23.2 linux/amd64 offline (deps v2).

## Cronologia verificable

- 5721 RED: `TestIter5721LegacyCatalogWritersRejectStalePayout` FAIL en rutas catalogo/campana y catalogo/diario cuando token.AmountWei cambió despues de preflight (`red5721.log`).
- 5722 GREEN: escritor campaña legacy recibe la verificacion dinamica ya usada por el writer moderno; escritor diario valida misma metadata en `BEGIN IMMEDIATE`, sin afectar idempotent replay. PASS -count=3.
- 5723: Wallet legacy sin cooldown recibe verificacion. Test de challenge no consumido, clave no reservada, recuperacion y replay PASS -count=3.
- 5724: prueba exploratoria de claves no canonicas no reprodujo bug; eliminada, sin contar como cambio productivo.
- 5725: regresion de dos pruebas `TestDynamicBudget*` detectada; cambio del orden de metadata respecto de presupuesto/cooldown corrige la prioridad historica del rechazo manteniendo validacion transaccional. `cross5725.log` FAIL inicial; `cross5725b.log` PASS corregido.
- 5726: dos conexiones SQLite, cambio de importe, recuperacion y replay despues de disable PASS -count=4.
- 5727: regresion focal SQLite 28 principales/14 sub, Faucet 30/8, HTTP 26/27 PASS (84/49 en total, con repeticiones).
- 5728: `go vet -tests=false` ocho paquetes PASS y `go build ./cmd/scavium-faucet/...` PASS.
- 5729: auditoria y documentos de continuidad. 5730: empaquetado y SHA, sin nuevo codigo.

## Archivos

`cmd/scavium-faucet/internal/store/sqlite/store.go` modificado; nuevas pruebas `dynamic_legacy_snapshot_iter5721_test.go`, `dynamic_legacy_wallet_iter5723_test.go`, `dynamic_legacy_crosshandle_iter5726_test.go`. Auditoria append-only; tres documentos Corte5730, log, manifiesto. El ZIP incluye ademas **todos** los cambios sin aplicar 5581-5720.

## Pendientes

PX1 snapshots originales/aceptacion; PX5.1 proxy/firewall/XFF real; PX5.2 Flutter Wallet/captcha/riesgo/E2E; PX5.3 custodia/rotacion/aprobacion Ed25519; PX5.4/PX6.1 EVM externo reorg/finality; PX5.5 SQLite integral/race/E2E historicos. Los escritores generic noncatalog no se declararon cubiertos: requieren estudio de consumidores y compatibilidad. Migracion 069 heredada requiere validacion con datos reales del usuario al aplicar. Falla historica Campaign1178 preexistente (comparada contra 5705), no modificar revocacion. Anomalia de siete hashes en manifiesto 5580 sin restauracion especulativa. Global 82%/18%, X.5 no ponderado.
