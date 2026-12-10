# Implementación 26 — Corte 6565 — Auditoría transversal de canonicalidad

Fecha: 2026-12-10. Base: ZIP completo aplicado 6564.1.

## Alcance y evidencia

Se revisaron los fuentes productivos Go del repositorio, las interfaces y adaptadores de lectura RPC, los caminos de observación/recuperación/conciliación y los scripts operativos que consultan identidad de bloques. Las búsquedas incluyeron selectores `.Hash`, `HeaderByNumber`, `BlockByNumber`, `BlockHash`, las funciones `PublishedCanonicalHeaderHash6488_18`/`MatchCanonicalHeader6488_18`, lectura JSON de `eth_getBlockByNumber`, RLP y Keccak. Los históricos archivados y los fixtures `_test.go` se distinguieron de código ejecutable productivo.

La evidencia real suministrada por el operador muestra que, para el bloque 9195186, ambos RPC publicaron `0x7ed73135eadaa2208048b9f46ffd299d377ebf98ef0ed1551c6dd57f515adac8`, igual al `receipt.blockHash`. El `Header.Hash()` genérico produjo `0xe668d258dca4431e882716cd74b0bdf8864880bf8a6c4ae7de77e1aa973c468e`. Esa divergencia legítima explica el rechazo financiero anterior. La evidencia no contiene la cabecera JSON completa ni los bytes firmados de la transacción: no se inventan ni se presentan fixtures sintéticos como una reproducción criptográfica completa de la operación real.

## Hallazgos corregidos en 6565

| Camino | Uso anterior | Corrección / criterio |
| --- | --- | --- |
| `internal/funding/verify.go`, depósitos ERC-20 y SCV | Comparación de `Header.Hash()` contra `receipt.BlockHash`. Rechazaba inclusiones QBFT correctas. | Identidad RPC publicada mediante `internal/canonicalrpc`, con cabecera y hash de la misma respuesta y comprobación de igualdad de campos. Se conservan verificaciones de red, firma, emisor, contrato, receptor, cantidad, eventos, profundidad y unicidad. |
| `internal/chain/canonical_rpc_hash_6488_18.go` | Fallback genérico para lectores que no implementaban capacidad de hash publicado. | Las APIs históricas delegan al módulo compartido. Capacidad ausente, respuesta inexistente o inconsistente bloquean la validación. |
| `internal/chain/watcher_read_failover_6388.go` | El wrapper podía fabricar un bloque publicado con `header.Hash()` si el primario carecía de capacidad. | Capacidad publicada obligatoria en el camino de canonicalidad. El failover de lectura conserva los pins de identidad y no autoriza envíos. |
| `internal/app/broadcast_startup_iter2770.go` | Wrapper que conservaba `ChainClient`/`CanonicalHeaderClient`, pero ocultaba la capacidad publicada del cliente real. Activaba indirectamente el fallback. | Delegación explícita de `CanonicalRPCBlockByNumber6488_18`. No se cambia la semántica de fencing ni la autorización de recuperación. |
| `maintenance/recovery-inspect/detached_journal_6444.go` | Comparación genérica tanto en observación inicial como en relectura final del receipt; hash genérico para genesis. | Comprobación canónica compartida para ambas lecturas y hash publicado para genesis. Error o reorg deja evidencia sin corroborar. |
| `maintenance/recovery-inspect/rpc_corroboration_6419.go` | Comparación indirecta `one.Hash() != two.Hash()` entre cabeceras genesis. | Comparación de las identidades publicadas corroboradas contra los campos de cada cabecera. Se mantienen dos observaciones independientes y resultado siempre manual. |
| `recover/main.go` | `genesis.Hash()` contra el pin explícito del operador. | Hash publicado del genesis, altura exacta cero y campos coherentes antes de abrir el almacén para escritura. |
| `internal/chain/watcher.go`, diagnósticos | Dos `Header.Hash()` usados únicamente para texto diagnóstico, sin decidir aceptación. | Se elimina esa representación genérica de los diagnósticos para no confundirla con identidad de bloque. Las decisiones ya usaban la API canónica. |

Los inspectores de recuperación siguen siendo de solo lectura y continúan devolviendo revisión manual aun con canonicalidad positiva. El comando `recover` conserva su autorización independiente, sus comprobaciones previas de base de datos y su conciliación con fencing. Ninguno se ejecutó contra TESTNET como parte de esta entrega.

## Caminos existentes revisados y reutilizados

| Área / archivo | Resultado de la revisión |
| --- | --- |
| `internal/chain/watcher.go` | Las decisiones de inclusión inicial y final usan `MatchCanonicalHeader6488_18`; las comprobaciones de receipt, evento ERC-20 y cadena no se sustituyen. |
| `internal/chain/signed_reconciliation_iter80.go` | Todas las comprobaciones inicial/final/estable de cabeceras llaman a `canonicalMatched6488_18`. El helper ahora exige hash publicado. Las comparaciones `tx.Hash()` identifican la transacción firmada y son legítimas. |
| `internal/chain/persisted_payout_reconciliation_iter227.go` | Comprobaciones repetidas por helper canónico; mantiene evidencia durable, receipt y journals. |
| `internal/chain/token_authority.go` | `authorityBlockHash` y las revalidaciones de autoridad llaman a `PublishedCanonicalHeaderHash6488_18`. Los Keccak de bytecode, selectores ABI y slots de proxy no son identidad de cabecera. |
| `internal/store/sqlite/broadcast_chain_evidence_iter2703.go` | Verificación inicial/final de inclusión por `MatchCanonicalHeader6488_18`. |
| `internal/store/sqlite/broadcast_recovery_release_iter2705.go` | Verificación previa y final antes de liberar barrera por el mismo helper; no se relajan invariantes de propietario/journal. |
| `internal/store/sqlite/confirmed_canonical_audit_iter2937.go` | La auditoría distingue error RPC de receipt huérfano usando el helper. No reabre pagos ni autoriza retransmisiones. |
| `internal/app/app.go`, watcher y auditoría de worker | Las conversiones de interfaz conservan el tipo dinámico real. El wrapper concreto de startup es la excepción corregida arriba. |
| `internal/chain/watcher_read_failover_6388.go`, pins | Genesis y anchor usan identidad publicada; se revisaron ambas ramas primaria/secundaria y la capacidad que expone el wrapper. |
| `maintenance/recovery-inspect/rpc_observation_6417.go` | Delega la evidencia de barrera a los caminos SQLite canónicos. Conserva estado de diagnóstico y ausencia de autorización de pago. |
| `maintenance/rpc-rehearsal/{main.go,receipt.go,timeline.go,failover_drill.go}` | Lee el campo `hash` publicado por JSON-RPC, valida altura y compara anchors/receipts; no calcula un hash Ethereum genérico. |
| `scripts/accept-impl26-px61-qbft-6500.py` | `canonical_block` obtiene hash y número publicados; pins y lecturas repetidas permanecen intactos. |
| `scripts/impl26/capture_px61_qbft_header_6549.py`, `inspect_px61_qbft_seals_6547.py`, `accept_px61_qbftproof_6557.py` | Captura/verifica evidencia QBFT y el campo RPC publicado; no introduce `Header.Hash()` genérico. |
| `scripts/verify-scavium-faucet-confirmed-e2e.py` | Compara receipt con hashes RPC en dos lecturas, y genesis/anchor entre endpoints cuando se configura segunda fuente. |
| `scripts/scavium-faucet-deployment-preflight.py` | Comprueba identidad genesis mediante campo `hash` de RPC. |
| `cmd/scavium-net-inspect/main.go` / `internal/ethutil/interfaces.go` | Lee timestamps de cabeceras para tiempo medio de bloque; no decide canonicalidad ni acredita activos. |

## Usos legítimos de hashing

1. **Identidad de transacción Ethereum.** `types.Transaction.Hash()` se conserva en sender, journals, almacenamiento de intentos firmados, conciliación, verificador financiero y comandos `tx-send`, `faucet-send`, `scavium-stress-test` y `scavium-faucet-v0`. Esa función no es el hash genérico de una cabecera QBFT.
2. **Algoritmo QBFT explícito.** `scripts/impl26/qbftproof/verify.go:hashFiltered` copia la cabecera y reemplaza `extraData`: elimina committed seals y, cuando corresponde, el round. Distingue hash para firma de commit y hash de bloque según el formato QBFT. Es la única excepción productiva permitida para `Header.Hash()`; su cuerpo exacto está fijado por SHA256 en la guardia. No se usa como fallback cuando falta un hash publicado.
3. **Fixtures de pruebas.** Cabeceras Ethereum sintéticas pueden calcular su hash en `_test.go` y exponerlo expresamente como dato publicado del mock. Estos adaptadores no se compilan en el binario productivo. Los fixtures nuevos específicos de QBFT fuerzan un hash publicado distinto del genérico para no ocultar la regresión.
4. **Digests ajenos a cabeceras.** SHA256 de entregas, revisiones de política, Keccak de firmas/eventos/ABI y hashes de transacciones no constituyen evidencia de canonicalidad de bloque.

## Control arquitectónico permanente

Se agrega `scripts/impl26/canonicalguard`. Usa únicamente biblioteca estándar Go: AST, `go/types` y exportaciones del grafo real del módulo obtenidas por `go list -export -deps`. No ejecuta servicios, envíos, pruebas generales ni operaciones remotas de Faucet.

La guardia inspecciona el receptor **real** de cada selector método `Hash`, incluyendo selección sin llamada inmediata. Por eso detecta aliases de variables y tipos, interfaces que ocultan la cabecera, funciones capturadas (`hash := header.Hash`), expresiones de método (`(*types.Header).Hash`), wrappers por embedding y `types.Block.Hash`. No depende del nombre `header` ni busca solamente una línea de comparación.

Solo permite el método real `go-ethereum/core/types.Transaction.Hash` y la excepción QBFT de cuerpo inmutable. Los campos JSON/estructuras denominados `Hash` son datos y no se confunden con métodos. Un nuevo método `Hash` productivo exige revisión explícita. Si falla la carga o resolución de tipos, el control falla; no se acepta una inspección incompleta.

Los fuentes productivos excluidos por build constraints se revisan adicionalmente: un selector `Hash` allí detiene el control hasta revisar el target correspondiente. Se excluyen únicamente tests, fixtures `testdata`, directorios internos de herramientas/versionado y dependencias vendorizadas. El control protege el código del repositorio; no pretende verificar por análisis estático implementaciones RPC externas ni probar finalidad QBFT de la red en vivo.

```bash
go test -count=1 -timeout=180s ./scripts/impl26/canonicalguard
go run ./scripts/impl26/canonicalguard --root . --timeout 180s
```

El control queda integrado como `make check-canonicality GO_TEST_TIMEOUT=180s`,
prerrequisito de `make test` y por tanto de los releases que dependen de ese target.
La regla de uso en incrementales futuros queda añadida a `.agent/rules.md`.
No se ejecuta `make test` como parte de esta corrección: las suites integrales
continúan bajo control del operador.

Regresiones incluidas en la guardia: comparación directa, hash intermedio, alias de variable, alias de tipo, método capturado, expresión de método, cabecera embebida, `Block.Hash`, interfaz `Hash`, tipo propio llamado `Transaction`, identidad legítima de transacción y campos de respuesta RPC. Otra prueba impide extender la excepción QBFT por reutilizar solamente su nombre.

## Verificación focalizada de mantenimiento

Se agregan pruebas sintéticas explícitas para inspección de journal detached, corroboración de barrera pendiente y el entrypoint real de recuperación con HTTP JSON-RPC local. Cubren aceptación de identidad publicada distinta, hash incorrecto/ausente/cero, error RPC, altura contradictoria, reorg en segunda lectura, comparación de genesis publicado y pérdida de capacidad en wrapper.

Las pruebas preservan `ErrManualReview6410`, la imposibilidad de autorizar payout/liberar barrera desde una observación y la identidad durable del journal. El caso positivo del entrypoint `recover` utiliza un journal local vacío; no tiene acceso a la transacción real.

## Resultados efectivos de preparación

El operador aportó el SDK Go 1.23.2; las pruebas siguientes se ejecutaron con ese SDK y las dependencias offline originales. Los logs completos se entregan con 6565.

- `audit-cycle1.log`: tests de la guardia PASS; pruebas focalizadas de `maintenance/recovery-inspect` PASS; pruebas focalizadas de `recover` PASS. El primer escaneo del módulo se detuvo porque Go intentó obtener metadatos VCS en la extracción del ZIP. Se corrigió la invocación de análisis a `go list -buildvcs=false`: los metadatos de Git no son necesarios para resolver tipos ni para esta validación.
- `audit-cycle2.log`: `make check-canonicality GO_TEST_TIMEOUT=180s` PASS. **272 archivos productivos y 47 paquetes comprobados**, 44 selectores legítimos de hash de transacción, una excepción QBFT de cuerpo exacto y **cero violaciones**.
- Las pruebas de mantenimiento ejecutadas incluyen los casos 6565 y regresiones detached/reorg/restart 6445/6446/6448/6449/6455/6458, observación/corroboración 6417/6418/6419 y entrypoint de recuperación 5270/5274/5275/5282. No se ejecutaron suites integrales.

La validación posterior de entrega limpia figura en el log final de 6565. Ninguno de estos resultados acredita fondos ni declara aceptación TESTNET: la transacción original requiere el flujo normal de Wallet y la autorización operativa indicada en el handoff.
