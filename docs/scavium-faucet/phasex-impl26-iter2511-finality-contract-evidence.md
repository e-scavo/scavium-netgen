# Iter2511 — inventario verificable de finality/reorg (offline)

## Alcance ejecutado

Comando: `GOMODCACHE=<cache-offline> IMPL26_RACE=1 bash scripts/verify-impl26-iter2510-finality-offline.sh`.
El script ejecuta 3 repeticiones normales y 1 con race. La evidencia proviene de tests Go existentes, no de una blockchain real. `go vet` del paquete `chain` se ejecutó por separado.

| Área | Testigo de Go | Límite |
|---|---|---|
| Recibo revertido/profundidad | `TestWatcherRevertedReceiptRequiresConfirmationsIter105` | Cliente simulado |
| Metadatos inválidos | `TestWatcherRejectsInvalidReceiptBlocksIter106` | Cliente simulado |
| Reorg canónica | `TestWatcherRejectsNoncanonicalReceiptsIter107` | Cliente simulado |
| Reorg de autoridad ERC20 | `TestAuthority1102RejectsReorgAfterFinalGrant` | Autoridad simulada |
| Reorg después de final head | `TestInspect1456RejectsReorgAfterFinalHead` | Inspección simulada |
| Cabecera estable | `TestInspect1457AcceptsStableHeaderAfterFinalHead` | Inspección simulada |
| Finalidad pago persistido | `TestInspectPersistedPayoutFinality229` | Inspección simulada |
| Recheck canónico persistido | `TestPersistedPayoutCanonicalRecheck246` | Inspección simulada |
| Fence evidencia final | `TestPersisted570FinalEvidenceFence` | Inspección simulada |
| Altura final persistida | `TestPersisted571FinalHeightEvidence` | Inspección simulada |
| Profundidad recuperación | `TestRecovery702CanonicalPendingDepth` | Recuperación simulada |
| Requisito de cliente canónico | `TestSigned708RequiresCanonicalClientForTerminalEvidence` | Recuperación simulada |
| Receipt huérfano | `TestSignedAttemptRejectsOrphanReceipt87` | Recuperación simulada |

## Estado de certificación

**13 casos nominales ejecutados; 0/46 contratos PhaseX formalmente certificados.** No existe aquí una equivalencia comprobada entre los nombres de estos tests y cada uno de los 46 criterios de aceptación. Se necesita la matriz normativa de contratos y su evidencia E2E antes de asignar PASS contractual.

## Pendientes prioritarios

1. Identificar el texto normativo de cada contrato X.1-X.7 y sus 46 criterios, con fuentes exactas.
2. Cruzar criterios con tests existentes, señalar faltantes y ejecutar acceptance completo.
3. Verificar fallos reales de proceso dentro de SQLite Commit y fencing RPC/journal/ACK.
4. Suites SQLite/global completas y testigos PX1.1, PX1.2, PX1.3, PX6.1.
5. Pruebas reales de blockchain, Wallet y fondos solo tras cierre y autorización.
