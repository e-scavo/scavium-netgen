# SCAVIUM Faucet - Implementación 26 - PROMPT MAESTRO corte 5968

**BASE EFECTIVAMENTE APLICADA POR EL USUARIO: 5956. ÚLTIMO INCREMENTAL GENERADO: 5957-5968. PRÓXIMA ITERACIÓN: 5969.**

La base de esta intervención fue el ZIP íntegro `scavium-netgen-phaseX.impl26.iter5823-5956(1).zip`, que el usuario confirma aplicado hasta 5956. Las menciones a base 5822 en los documentos de corte anteriores son históricas, **no** describen la base vigente. El siguiente diferencial debe partir del estado 5968 cuando el usuario confirme su aplicación; de lo contrario seguirá siendo acumulativo respecto de 5956.

## Hallazgo crítico verificado

El producto `claim_control_key_iter4245.go` dentro del ZIP aplicado 5956 carecía de las salvaguardas que su documentación 5945-5956 atribuía a ese archivo. Esto explica los errores del log integral aportado por el usuario: replays inseguros 5919/5945/5947/5950, ausencia de SHA256 en recibos nuevos de 5953. **Se corrigió el archivo real, no se reescribió la historia para ocultar el defecto.**

## Intervención 5957-5968

Siete ciclos de modificación/pruebas 5958-5964; 5957 fue contraste de fuentes y RED, no se computa como ciclo de implementación: análisis RED; recuperación de controles de claim (auditoría única, historia de payout, digest de 19 campos, versiones estrictamente crecientes); corrección de fixtures Wallet/SQLite, proxy one-hop e idempotencia; preservación causal de error RPC ChainID; adecuación de pruebas de autoridad a revocación extraordinaria firmada; test adicional de versión inválida con rollback; retry acotado y con nueva transacción de campañas/invitaciones ante SQLITE_BUSY; test de busy, cancelación y errores permanentes. 5965-5968 son regresión focal, verificación estática y consolidación, no nuevos ciclos funcionales.

**Pruebas realizadas:** focal claims x2 PASS; RPC inspector x3 PASS; race invitaciones x8 PASS; retry helper x3 PASS; regresión cruzada 5 paquetes, 216 resultados principales/subpruebas PASS en dos repeticiones; `go vet` 6 paquetes, `go build ./cmd/scavium-faucet/...`, `gofmt` PASS con Go 1.23.2 y dependencias offline. Regresión RED preliminar de invitaciones tuvo SQLITE_BUSY, posteriormente GREEN con retry. No ejecutar suites integrales, SQLite integral concluyente, race general ni E2E largos: diferidos por acuerdo al usuario.

**Estado:** global 82% implementado / 18% pendiente (+0 pp, criterio histórico). X.5 no tiene ponderación cuantitativa histórica verificable; no inventar porcentaje. PX1, PX5.1, PX5.2, PX5.3, PX5.4, PX5.5, PX6.1 continúan sin cierre general externo. Cierre **focal** reforzado de replay de claims, propagación RPC y contención de invitaciones.

Próximos pendientes autónomos: revisar otros receipts keyed de claims y administración; presión multiproceso y busy bajo carga; proof-IP adaptadores; reorg/finality con mocks. Externos: aceptación Flutter Wallet, red/proxy, independiente Ed25519, RPC real, migraciones 069-072 en datos reales, SQLite integral/race/E2E prolongados locales. No declarar validaciones externas como PASS. No tocar confianza de XFF ni desactivar verificación de autoridad para hacer pasar pruebas obsoletas.

**Recomendación de este corte: APLICAR** como correctivo de seguridad frente a la base 5956 ya aplicada, validando focalmente en el entorno del usuario; no confundirlo con aceptación global o integración completa.
