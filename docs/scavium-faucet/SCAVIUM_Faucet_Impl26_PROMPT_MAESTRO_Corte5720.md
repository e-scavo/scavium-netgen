# SCAVIUM Faucet - Implementacion 26 - PROMPT MAESTRO corte 5720

**Ultima base APLICADA 5580. Ultima entrega generada 5720, acumulativo NO APLICADO 5581-5720. Siguiente iteracion 5721. NO APLICAR TODAVIA.** Mantener nombre `scavium-netgen-phaseX.impl26.iter5581-N.zip` y diferencia acumulada respecto de 5580. No reiniciar numeracion. Auditoria `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md` append-only (prefijo de 5705 identico).

Trabajar con Go 1.23.2 offline, dependencias v2, pruebas focales reales RED/GREEN y documentar sus resultados. No ejecutar SQLite integral concluyente, race general ni E2E extensos; los ejecuta el usuario cuando aplique. No modificar fallback, custodia/revocacion ordinaria verificada, proxy/XFF ni go.mod/go.sum sin necesidad. Continuar multiples ciclos de codigo, pruebas, revision y consolidacion antes de otro ZIP.

## Avance 5706-5720

1. Escritura dinamica: `validateDynamicPayoutSnapshot5707` comprueba metadata e importe actual del token habilitado bajo transaccion `BEGIN IMMEDIATE` en las rutas modernas de `CreateClaimWithCatalogBudgetAndCooldown` y `CreateClaimWithWalletChallengeAndCooldown`. RED original: tres mutaciones de amount/symbol/decimals aprobaban snapshot viejo; GREEN x3. Las pruebas cubren dos conexiones SQLite, idempotencia confirmada tras nuevo cambio y challenge Wallet que no se consume en denegacion. Las interfaces legacy sin writer moderno todavia requieren evaluacion especifica.
2. Elegibilidad SQLite Wallet: `RateLimitExceededAt` lectura sin escrituras de cuota por direccion y token en el bucket durable de `Allow`; respuestas publicas reflejan `rate_limited` y `next_eligible_time`, prioridad de cooldown/presupuesto y politica runtime. RED original `eligible=true` despues de agotar quota. GREEN focal, HTTP ambas rutas y aislamiento multi-token PASS.
3. Barrido focal final (Go -count=2): 174 ejecuciones principales y 82 subpruebas PASS (repeticiones). `go vet -tests=false` ocho paquetes PASS y `go build ./cmd/scavium-faucet/...` PASS. Falla historica `TestCampaign1178VerifiedActivationClaimAndRevocation` reproducida identicamente en codigo **5705 sin cambios**; registrar separadamente y no modificar revocacion para aprobarla.

## Pendientes

PX1 snapshots originales y aceptacion; PX5.1 proxy/firewall/XFF/roles reales; PX5.2 Flutter Wallet completo y aceptacion E2E; PX5.3 custodia/rotacion y aprobacion independiente Ed25519; PX5.4/PX6.1 EVM externo finality/reorg; PX5.5 SQLite integral/race/E2E historicos diferidos. La migracion 069 incluida desde 5705 requiere validacion local antes de aplicar. No declarar cierre general. Global historico 82%/18% (+0 pp), X.5 sin ponderacion historica verificable.

Manifiesto SHA256 final, ZIP CRC, SHA256 externo, tres documentos de continuidad del corte y log. Continuar desde 5721 acumulando respecto de 5580. No reescribir auditoria al inicio ni reemplazar los siete tests de manifiesto 5580 discrepantes sin evidencia.
