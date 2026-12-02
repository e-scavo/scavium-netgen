# SCAVIUM Faucet - Implementacion 26 - PROMPT MAESTRO corte 5740

**Base APLICADA 5580. Ultima entrega GENERADA 5740, acumulativo NO aplicado 5581-5740. Proxima iteracion 5741. NO APLICAR TODAVIA.** Nombre exacto del proximo ZIP `scavium-netgen-phaseX.impl26.iter5581-N.zip` con diferencia acumulada respecto a 5580. Auditoria estatica append-only; preservar prefijo de 5740 byte por byte. Mantener tres documentos de continuidad con nombres historicos, log, manifiesto y SHA final.

## Trabajo efectivo desde 5720

- 5721-5730: dos escritores legacy SQLite catalog-aware aceptaban payout obsoleto tras una edicion dinamica (RED x2); corregido `CreateClaimWithCatalogBudget`, `CreateClaimWithDailyCatalogBudget` y `CreateClaimWithWalletChallenge` para comprobar importe/metadata bajo BEGIN IMMEDIATE. Compatibilidad de errores budget/disabled recuperada tras encontrar regresiones existentes. Tests SQLite entre dos conexiones, prueba Wallet un solo uso, idempotencia y replay PASS.
- 5731-5740: `RateLimitExceededAt` aceptaba evidencia SQLite de cuota con timestamps futuros dentro del bucket (RED x2). Se rechaza evidencia posterior al snapshot con tolerancia acotada de 1s por desfase legitimo entre lectura status y writer Allow. Primer check demasiado estricto causo FAIL en test de Faucet previo; corregido, barrido final 92 principales/53 subpruebas PASS. `go vet -tests=false` 8 paquetes PASS, `go build ./cmd/scavium-faucet/...` PASS. Excluir tests integrales diferidos.
- No se altero go.mod/go.sum, migraciones ni autoridad de revocacion. La falla historica Campaign1178 fue reproducida en 5705 y no se resolvio cambiando reglas de seguridad. Las 7 discrepancias hash del manifiesto 5580 siguen documentadas sin reparacion especulativa.

## Reglas y pendientes

No cambiar fallback, proxy XFF/roles, revocacion ordinaria verificada, custodias Ed25519 ni direct writers noncatalog sin analisis de compatibilidad. Go 1.23.2 offline, deps v2, pruebas RED/GREEN focales reales; SQLite integral, `-race` general y E2E prolongados diferidos al usuario.

PX1 snapshots originales/aceptacion; PX5.1 infraestructura real; PX5.2 Flutter Wallet final/captcha/riesgo/campanas/proof-IP/E2E; PX5.3 custodia/rotacion/aprobacion independiente Ed25519; PX5.4/PX6.1 EVM externo/finality/reorg; PX5.5 suites integrales/race/E2E pendientes. Migracion 069 incluida desde 5705 requiere validacion local antes de aplicar. Global historico 82%/18% (+0 pp), X.5 sin ponderacion verificable. No se cerraron hitos generales, si dos bloques focales internos.
