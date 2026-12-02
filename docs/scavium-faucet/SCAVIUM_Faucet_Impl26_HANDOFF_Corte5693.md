# SCAVIUM Faucet - Implementacion 26 - HANDOFF corte 5693

**Base APLICADA 5580. Ultima GENERADA 5693. PENDIENTE acumulativo 5581-5693. Proxima 5694. NO APLICAR TODAVIA.** Todos los cortes 5581-5683 tambien permanecen sin aplicar. Go 1.23.2 offline, dependencias zip v2.

## Cronologia verificable del corte 5684-5693

- **5684 RED:** `TestIter5684CooldownRejectsOlderSQLiteParseableNonRFC3339Evidence` falla con lector original: `approved_at` antiguo `2026-11-29 09:00:00` era legible por `unixepoch()` SQLite pero invalido para Go RFC3339Nano y quedaba oculto por `LIMIT 1`.
- **5684 GREEN:** el lector del cooldown valida todas las fechas del mismo alcance (address/token) con `parseTime` y elige maximo exacto en Go; error en cualquier evidencia corrupta => fail-closed. Test y regresiones 5631/5635/5636/5639 PASS x2.
- **5685:** writer SQLite en `BEGIN IMMEDIATE` niega un claim ante evidencia anterior corrupta y no reserva idempotencia. Tests 5684/5685 PASS x3.
- **5686:** revision transversal de fallback de `approved_at`/`accounting_at_3675`/`created_at`, nanosegundos y offsets: regresiones 5631, 5635, 5636, 5639 verdes. No se modifica la cronologia historica.
- **5687 RED:** challenges Wallet in-memory vencidos permanecen en el mapa (96 despues de 64 emitidos y 32 nuevos). GREEN: recolector amortizado cada 32 emisiones confirmadas, dentro del mutex, conserva pruebas activas. PASS x3.
- **5688:** con reloj retrocedido, GC no elimina challenges con `ExpiresAt` futuro; PASS x3.
- **5689:** firma Ethereum real valida que challenge activo sobrevive al barrido, se consume una sola vez; una repeticion sin idempotencia se rechaza y replay con la clave anterior conserva el claim. PASS x3.
- **5690:** regresion focal JSON tres paquetes store/sqlite, faucet, httpapi, -count=2: 156 ejecuciones principales, 8 subpruebas PASS, 0 FAIL. No suite integral.
- **5691:** go vet -tests=false de 8 paquetes productivos PASS; build ./cmd/scavium-faucet/... PASS.
- **5692:** actualizacion documental append-only, API y 3 documentos de continuidad, log y manifiesto.
- **5693:** ZIP diferencial acumulativo frente al arbol realmente aplicado 5580, CRC y SHA256, control de preservacion del 5683, sin migraciones ni go.mod/go.sum.

## Archivos intervenidos en el nuevo tramo

- Productivos: `cmd/scavium-faucet/internal/store/sqlite/cooldown_approval_iter5633.go`, `cmd/scavium-faucet/internal/faucet/service.go`.
- Nuevas pruebas: `cmd/scavium-faucet/internal/store/sqlite/cooldown_provenance_iter5684_test.go`, `cmd/scavium-faucet/internal/faucet/wallet_challenge_gc_iter5687_test.go`.
- Documentacion viva: `docs/scavium-faucet/api.md`, auditoria estatica historica, y documentos de corte 5693.

## Hitos y limites

**Dos cierres internos focales; ningun hito general nuevo cerrado.** PX1 snapshots historicos reales; PX5.1 proxy/firewall/XFF/roles desplegados; PX5.2 integracion Flutter Wallet/captcha/riesgo/proof/IP/campanas/E2E; PX5.3 custodia/rotacion/aprobacion independiente Ed25519; PX5.4/PX6.1 nodo EVM externo y finality/reorg; PX5.5 SQLite integral, race general y E2E historicos (diferidos por acuerdo). Sin aceptacion productiva ni externa.

Global historico 82% implementado/18% pendiente, sin cambio formal (+0pp). X.5/porcentajes individuales/% funcional independiente sin ponderacion comprobable. No prometer validacion de historia SQLite masiva ni benchmark: la lectura ahora recorre las aprobaciones de la direccion/token, optimizacion futura si se verifica volumen alto.

## Integridad y continuidad

Conservar absolutamente todos los archivos 5581-5693 aun no aplicados y todo el prefijo historico de auditoria. Documentar la anomalia heredada de 7 hashes incompatibles en manifiesto 5580 y log externo recuperado. Continuar con 5694, producir 5581-N hasta nueva confirmacion de aplicacion. No alterar fallback ni revocacion ordinaria verificada. El log de validacion focal 5693 y SHA externos acompanan la entrega.
