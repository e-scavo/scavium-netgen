# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3603

Base aplicada 3427; incremental acumulativo 3428–3603, NO aplicar todavía. Iter3601: corrección productiva de lectura de campaña con filtro vacío, inspección de estado/importe persistido antes de devolver cero. Iter3602: corrección productiva de lectura de propietario de campaña no vacío e inválido; vacío legacy permitido. Regresiones focalizadas PASS x3; selección cruzada campañas/claims/PX6.1 PASS x2; go vet SQLite PASS. Suites completas y race integral quedan para ejecución por el usuario al aplicar, según contrato. Global 82% histórico / 18% pendiente sin recalibrar; X.5 sin medición independiente; 0/46 E2E externos. Pendientes: PX1.3 aceptación integral, PX6.1 EVM externo RPC/journal/ACK/reinicio/finality/reorg, PX1.1/PX1.2 semántica, X.5, 46 E2E y suites integrales. Próxima iteración 3604: continuar con cierres productivos transversales; evitar cortes de solo regresiones.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3600

Base aplicada 3427; incremental acumulativo 3428–3600 NO aplicar todavía. Iter3597/3598: regresiones para operadores once y renewing, inventario vacío y cancelación previa, sin lease residual; PASS x3. Iter3599: selección cruzada PX6.1/PX1.3 PASS x3 y go vet SQLite PASS. Sin modificaciones productivas ni cierre estructural en este corte. Pendientes: PX1.3 aceptación integral; PX6.1 EVM externo RPC/journal/ACK/reinicio y finality/reorg; PX1.1/PX1.2 evidencia; X.5; 46 E2E; suites SQLite integral y race. 82% global histórico / 18% pendiente, X.5 no medido. Próxima iteración 3601: investigar defectos productivos concretos de reconciliación y ejecutar aceptación integrada de punta a punta; evitar cortes basados solo en pruebas.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3596

Base aplicada 3427; incremental acumulativo 3428–3596 NO aplicar todavía. Iter3594: prueba integrada escritor legacy → reinicio SQLite → escritor políticas con rechazo por presupuesto, sin registros/snapshots parciales, y creación histórica preservada; PASS x3. Iter3595: selección ampliada Claim/Campaign/Approval/Budget/Worker3268/Fence1141/Fence1080/FencedRecovery818/Broadcast3253 PASS (21.8 s), go vet SQLite PASS. Sin cambios productivos en este corte; no se certificaron suite integral/race ni EVM externo. Pendientes: PX1.3 aceptación integral, PX6.1 EVM externo y escenarios finales, PX1.1/PX1.2, X.5, 46 E2E, suites SQLite integral y race. 82% global histórico / 18% pendiente; X.5 no medido. Próxima iteración 3597: identificar defectos productivos concretos de reconciliación PX6.1 y ampliar matriz de aceptación sin duplicar pruebas.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3593

Base aplicada 3427; incremental acumulativo 3428–3593 NO aplicar todavía. Iter3591: regresión de frontera exacta nanosegundo con snapshot real e inmutable, reinicio SQLite y offsets horarios, PASS x5. Iter3592: creación histórica preservada sin cargar presupuesto de fecha de creación, PASS x5. Iter3593: selección ampliada Claim/Campaign/Approval/Budget/WorkerRPC PASS (~21s), go vet SQLite PASS. Sin cambio productivo; no hay certificación de suite integral/race ni EVM externo. Pendientes: PX1.3 aceptación integral, PX6.1 EVM externo y escenarios finales, PX1.1/PX1.2, X.5, 46 E2E, suites SQLite integral y race. 82% global histórico / 18% pendiente; X.5 no medido. Próxima iteración 3594: integración PX6.1 y matriz completa de aceptación.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3590

Base aplicada 3427; incremental acumulativo 3428–3590 NO aplicar todavía. Iter3588: selección amplia Claim/Campaign/Approval/Budget/Worker/Renewing/Reconciliation PASS 24.85s; se detectó protección SQLite `approval snapshot immutable` al intentar alterar approved_at en un fixture, se reformuló prueba para certificar inmutabilidad sin vulnerar restricciones. Iter3589: regresión de aislamiento por token, PASS x3 ambas pruebas. No hay cambio productivo ni certificación de frontera UTC exacta. Pendientes: PX1.3 aceptación integral, PX6.1 EVM externo, PX1.1/PX1.2, X.5, 46 E2E, suites SQLite integral y race. 82% global histórico / 18% pendiente, X.5 no medido. Próxima iteración 3591: cierre funcional PX6.1 y frontera temporal exacta con reloj inyectable o fixture transaccional válido.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3587

Base aplicada 3427; incremental acumulativo 3428–3587 NO aplicar todavía. Iter3585: nueva regresión cruzada PX1.3 para dos escritores, CreatedAt histórico, rechazo presupuestario sin persistencia; PASS x3. Iter3586: selección integrada PX1.3/PX6.1 PASS x3, 14.1s. No hay modificación productiva ni cierre PX6.1 en este corte. Pendientes: PX1.3 aceptación integral, PX6.1 EVM externo, PX1.1/PX1.2, X.5, 46 E2E, suites SQLite integral y race. 82% global histórico / 18% pendiente, X.5 no medido. Próxima iteración 3588: escenarios de falla persistida PX6.1 y contrato completo PX1.3, priorizando defectos productivos verificables.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3584

Base aplicada 3427. Incremental acumulativo 3428–3584 NO aplicar todavía. Iter3582: aserción de estado durable antes de ACK en escenario RPC ambiguo; se corrigió una consulta de prueba que refería columna inexistente. Iter3583: selección integrada Worker3268/3215, Fence1080, Broadcast3253/3256/3264, Campaign1183/1189, Claim3575/3576 PASS x3. Sin cambio productivo ni suite integral/race/EVM externo. Pendientes PX1.3 aceptación integral, PX6.1 externo, PX1.1/PX1.2, X.5, 46 E2E. Avance histórico 82%/18%, X.5 no medido. Próxima iteración 3585: cerrar escenarios de falla persistida y ampliar aceptación PX6.1, sin atribuir certificación externa.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3581

Base aplicada 3427. Incremental acumulativo 3428–3581 NO aplicar todavía. Iter3579 añade comprobación de inventario terminal (1 transacción, 1 journal, 0 barreras) tras RPC ambiguo/reinicio/operadores once+renewing; PASS x3. Iter3580 pruebas cruzadas Worker3268/3215, Renewing3442, Claim3575/3576 PASS x3; vet SQLite PASS. Sin modificación productiva ni suite integral/race/EVM externo. Pendientes PX1.3 aceptación integral, PX6.1 externo, PX1.1/PX1.2, X.5, 46 E2E. Avance histórico 82%/18%, X.5 no medido. Próxima iteración 3582: integración PX6.1 con escenarios de falla persistida y auditoría de contratos.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3578

Base aplicada 3427; incremental acumulativo 3428–3578 NO aplicar todavía. Iter3575 integración entre escritor legacy y escritor de políticas tras reinicio; Iter3576 integración inversa, aislamiento token, replay idempotente. Regresiones focalizadas x3 PASS, selección amplia Claim/Campaign/Approval/Budget/Idempotency PASS 22.894s, vet SQLite PASS. Sin suite integral/race/EVM externo. Pendientes: aceptación PX1.3, PX6.1, PX1.1/PX1.2, X.5, 46 E2E. Avance histórico 82%/18%; X.5 sin medición. Próxima iteración 3579, priorizar integración PX6.1.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3574

Base aplicada 3427; incremental acumulativo 3428–3574 NO aplicar todavía. Iter3572 auditoría de tres inserciones productivas de requests: directo sin presupuesto, campañas y legacy diario. Escritor directo valida estado antes de transacción; regresión SQLite nueva. Iter3573 focalizadas x3 PASS, selección amplia Claim/Campaign/Approval/Budget/Idempotency PASS 22.698s, vet SQLite PASS. No suite integral/race/EVM externo. Pendientes: aceptación PX1.3, PX6.1, PX1.1/PX1.2, X.5, 46 E2E. Avance histórico 82%/18%; X.5 sin medición. Próxima iteración 3575.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3571

Base aplicada 3427; incremental acumulativo 3428–3571 NO aplicar todavía. Iter3568: escritor legacy diario registra snapshot mínimo `approved_at` transaccional, conservando CreatedAt y compatibilidad histórica. Iter3569: rollback si falla snapshot. Iter3570: fallback histórico e idempotencia sin doble conteo. Regresiones x5 PASS, selección amplia Claim/Campaign/Approval/Budget/Idempotency PASS 22.66s, vet SQLite PASS. No suite integral/race/EVM externo. Pendientes: auditoría de rutas adicionales de inserción y aceptación PX1.3, PX6.1, PX1.1/PX1.2, X.5, 46 E2E. Avance histórico 82%/18%, X.5 sin medición. Próxima iteración 3572.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3567

Base aplicada 3427; incremental acumulativo 3428–3567 NO aplicar todavía. Iter3565: contrato temporal PX1.3 mejorado en acumulador diario: usa approved_at de snapshot cuando existe, CreatedAt como fallback legacy; regresión demuestra límite 10 con aprobación 7 y posterior 4 rechazada, aun con CreatedAt de 48h antes. PASS x3. Iter3566: selección amplia Claim/Campaign/Approval/Budget/Idempotency PASS (22s), regresión x10 PASS, vet SQLite PASS. Pendiente importante: escritores legacy sin snapshot, contrato temporal integral, PX6.1 RPC/journal/ACK/reinicio/finality/reorg EVM externo, PX1.1/PX1.2, 46 E2E, suites generales y race. Global histórico 82%/18%, X.5 no medido. Próxima iteración 3568.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3564

Base aplicada 3427; incremental acumulativo 3428–3564 pendiente, NO aplicar todavía. Iter3559-3560: reproducidos y resueltos los dos fallos previos: fixture de challenge expirado 1020 corregido para llegar a la expiración real; preflight de destinatario corrupto devuelve error específico sin reserva. PASS x3. Iter3561-3562: selección amplia detectó y corrigió fixtures de ordenamiento 1802 y 1810 con updated_at anterior a created_at; selección Claim/Campaign/Invitation/WalletChallenge/ConsumeWalletChallenge PASS. Iter3563: suite SQLite integral intentada, sin resultado por timeout de ejecución; no se declara PASS ni race. Pendientes estructurales: contrato fecha contable independiente CreatedAt, PX1.3 integral, PX6.1 RPC/journal/ACK/reinicio/finality/reorg EVM externo, PX1.1/PX1.2, 46 E2E, suites generales y race. Global histórico 82%/18%, X.5 no medido. Próxima iteración 3565.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3558

Base aplicada 3427; incremental acumulativo 3428–3558 pendiente, NO aplicar todavía. Iter3556: lectura de invitaciones rechaza created_at/updated_at cero; regresión SQLite PASS x3, go vet SQLite PASS. Iter3557: ampliación análoga a scanClaim REVERTIDA por incompatibilidad con fixtures de cronología; selección amplia registró también fallos en challenge expirado y recipient integrity, pendientes de diagnóstico, sin certificación integral. Iter3558: empaquetado. Pendientes: contrato fecha contable independiente CreatedAt, PX1.3 integral, PX6.1 RPC/journal/ACK/reinicio/finality/reorg EVM externo, PX1.1/PX1.2, 46 E2E, suites generales y race. Global histórico 82%/18%, X.5 no medido. Próxima iteración 3559.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3555

Base aplicada 3427; incremental acumulativo 3428–3555 pendiente, NO aplicar todavía. Iter3552: validación de calendario de campaña habilitada en scanCampaign, scope defensivo; regresión SQLite. Iter3553: selección ampliada encontró incompatibilidad con campaña deshabilitada reparable. Iter3554: contrato corregido: deshabilitada legada puede leerse para reparación, habilitada con calendario invertido rechazada; selección Campaign/Budget/Approval/Idempotenc PASS, focalizadas x3 y go vet SQLite PASS. Iter3555: paquete acumulativo. Pendientes: contrato fecha contable independiente CreatedAt, PX1.3 integral, PX6.1 RPC/journal/ACK/reinicio/finality/reorg EVM externo, PX1.1/PX1.2, 46 E2E, suites generales y race. Global histórico 82%/18%, X.5 no medido. Próxima iteración 3556.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3551

Base aplicada 3427; incremental acumulativo 3428–3551 pendiente, NO aplicar todavía. Iter3549: scanClaim rechaza updated_at anterior a created_at; regresión SQLite corrupción/restauración PASS x3. Iter3550: intento de ampliar validación de estados diarios revertido al detectar incompatibilidad con aislamiento histórico; selección Claim/Campaign/Approval/Budget PASS y go vet SQLite PASS. Iter3551: paquete acumulativo. Pendientes: contrato fecha contable independiente CreatedAt, PX1.3 integral, PX6.1 RPC/journal/ACK/reinicio/finality/reorg EVM externo, PX1.1/PX1.2, 46 E2E, suites generales y race. Global histórico 82%/18%, X.5 no medido. Próxima iteración 3552.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3548

Base aplicada 3427; incremental acumulativo 3428–3548 pendiente, NO aplicar todavía. Iter3545: validar importes de filas de campaña con estados válidos excluidos antes de filtrar; iter3546: regresión SQLite de negativos/no canónicos/BLOB/invalid, PASS x3; iter3547: selección Campaign/Budget/Approval/Idempotenc PASS y go vet SQLite PASS. Iter3548: paquete acumulativo. Pendientes: contrato fecha contable independiente CreatedAt, PX1.3 integral, PX6.1 RPC/journal/ACK/reinicio/finality/reorg EVM externo, PX1.1/PX1.2, 46 E2E, suites generales y race. Global histórico 82%/18%, X.5 no medido. Próxima iteración 3549.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3544

Base aplicada 3427. Incremental acumulativo pendiente 3428–3544; NO solicitar aplicación. Iter3541–3542: unificación del acumulador de campaña con validación de estados históricos persistidos previa al filtrado; regresiones de corrupción y estados excluidos. Primera compilación falló int/int64 y se corrigió. Iter3543: focalizadas PASS x3, selección ampliada Campaign/Budget/Approval/Idempotenc PASS, go vet SQLite PASS. Pendientes: fecha contable separada de CreatedAt, PX1.3 integral, PX6.1 externa RPC/journal/ACK/reinicio/finality/reorg, PX1.1/PX1.2, 46 E2E, suites generales y race. Global histórico 82%/18%; X.5 no medido. Próxima iteración 3545.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3540

Base aplicada 3427. Incremental acumulativo pendiente 3428–3540; NO solicitar aplicación. Iter3538: se corrigió precedencia AND/OR de unixepoch(created_at) NULL en acumulador diario, impidiendo contaminación por otros tokens/estados. Regresión SQLite PASS x2. Iter3539: selección ampliada Budget/Campaign/Approval/Idempotenc PASS x1 y go vet SQLite PASS. Pendientes: fecha contable separada de CreatedAt, PX1.3 integral, PX6.1 externa RPC/journal/ACK/reinicio/finality/reorg, PX1.1/PX1.2, 46 E2E, suites generales y race. Global histórico 82%/18%; X.5 no medido. Próxima iteración 3541.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3537

Base aplicada 3427. Incremental acumulativo pendiente 3428–3537; NO solicitar aplicación. Iter3535: acumulador diario rechaza created_at BLOB aunque sea RFC3339 parseable. Iter3536: regresión corregida, focal PASS x3 y go vet PASS. Iter3537: selección ampliada Budget/Campaign/Approval/Idempotenc PASS x1. Pendientes: fecha contable separada de CreatedAt, PX1.3 integral, PX6.1 externa RPC/journal/ACK/reinicio/finality/reorg, PX1.1/PX1.2, 46 E2E, suites generales y race. Global histórico 82%/18%; X.5 no medido. Próxima iteración 3538.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3534

Base aplicada 3427. Incremental acumulativo pendiente 3428–3534; NO solicitar aplicación. Iter3531–3534: scanClaim rechaza importes corruptos y estados inválidos; scanCampaign rechaza presupuestos negativos/no canónicos. Regresiones SQLite PASS x3, selección cruzada PASS, go vet PASS. Pendientes: contrato fecha contable separado de CreatedAt y PX1.3 integral, PX6.1 externa RPC/journal/ACK/reinicio/finality/reorg, PX1.1/PX1.2, 46 E2E, suites generales. Global histórico 82%/18%; X.5 no medido. Próxima iteración 3535.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3530

Base aplicada 3427. Incremental acumulativo pendiente 3428–3530; NO solicitar aplicación. Iter3528–3530: validación productiva de estados contables desconocidos y duplicados en tres rutas de consulta; regresiones PASS x3, selección ampliada Approval/Budget/Campaign PASS, go vet PASS. Pendientes: contrato fecha contable separado de CreatedAt y PX1.3 integral, PX6.1 externa RPC/journal/ACK/reinicio/finality/reorg, PX1.1/PX1.2, 46 E2E, suites generales. Global histórico 82%/18%; X.5 no medido. Próxima iteración 3531.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3527

Base aplicada 3427. Incremental acumulativo pendiente 3428–3527; NO solicitar aplicación. Iter3525–3527: verificación de aislamiento temporal SQL; rechazo productivo de ventanas de consumo inválidas; regresiones PASS x3 y selección ampliada Budget/Campaign/Approval/Idempotenc PASS. Pendientes: contrato fecha contable separado de CreatedAt y PX1.3 integral, PX6.1 externa RPC/journal/ACK/reinicio/finality/reorg, PX1.1/PX1.2, 46 E2E, suites generales. Global histórico 82%/18%; X.5 no medido. Próxima iteración 3528.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3524

Base aplicada 3427. Incremental acumulativo pendiente 3428–3524; NO solicitar aplicación. Iter3522–3524: se detectó omisión silenciosa de fechas corruptas por unixepoch NULL; corrección de sumatoria, regresiones de corrupción/restauración y aislamiento por token/estado PASS x3, go vet SQLite PASS. Pendientes: contrato fecha contable separado de CreatedAt y PX1.3 integral, PX6.1 externa RPC/journal/ACK/reinicio/finality/reorg, PX1.1/PX1.2, 46 E2E, suites generales. Global histórico 82%/18%; X.5 no medido. Próxima iteración 3525.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3521

Base aplicada 3427. Incremental acumulativo pendiente 3428–3521; NO solicitar aplicación. Iter3519–3521: corrección de sumas diarias por instante RFC3339Nano y offset, pruebas precisión x3 PASS, selección ampliada Budget/Campaign/Approval/Idempotenc x1 PASS, go vet SQLite PASS. Pendientes: contrato temporal histórico PX1.3, aceptación PX6.1 externa RPC/journal/ACK/reinicio/finality/reorg, PX1.1/PX1.2 semántica, 46 E2E, suites generales. Global histórico 82%/18%; X.5 no medido. Próxima iteración 3522: separación fecha contable y fecha histórica con migración compatible y PX6.1.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3518

Base aplicada 3427. Incremental acumulativo pendiente 3428–3518; NO solicitar aplicación. Iter3516–3518: sumas históricas diarias y campañas y CampaignUsage exigen importes canónicos TEXT; regresión 009/+9/BLOB x3 PASS, selección cruzada PX6.1/cronología/importes x2 PASS, go vet SQLite PASS. Pendientes: contrato temporal histórico PX1.3, aceptación PX6.1 externa RPC/journal/ACK/reinicio/finality/reorg, PX1.1/PX1.2 semántica, 46 E2E, suites generales. Global histórico 82%/18%; X.5 no medido. Próxima iteración 3519: PX1.3 contable y PX6.1.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3515

Base aplicada 3427. Incremental acumulativo pendiente 3428–3515; NO solicitar aplicación. Iter3511–3512: rechazar updated_at anterior a created_at en escritores moderno y heredado; iter3514: rechazar updated_at futuro. Regresiones focalizadas x3 PASS, selección ampliada x1 PASS antes de iter3514, selección ampliada posterior x2 TIMEOUT, vet pendiente. Pendientes: contrato temporal histórico PX1.3, aceptación PX6.1 externa RPC/journal/ACK/reinicio/finality/reorg, PX1.1/PX1.2 semántica, 46 E2E, suites generales. Global histórico 82%/18%; X.5 no medido. Próxima iteración 3516: contrato contable y PX6.1.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3510

Base aplicada 3427. Incremental acumulativo pendiente 3428–3510; NO solicitar aplicación. Iter3508/3509: estado desconocido de nuevas aprobaciones rechazado en rutas moderna y heredada incluso sin límite positivo; replays idempotentes intactos. Iter3510: regresión SQLite, focalizadas x3 PASS, vet SQLite PASS. Pendientes: contrato temporal histórico PX1.3, aceptación PX6.1 externa RPC/journal/ACK/reinicio/finality/reorg, PX1.1/PX1.2 semántica, 46 E2E, suites generales. Global histórico 82%/18%; X.5 no medido. Próxima iteración 3511: abordar solución estructural fecha contable y aceptación PX6.1.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3505

Base aplicada 3427. Incremental acumulativo pendiente 3428–3505; NO solicitar aplicación. Iter3503: ruta heredada asigna CreatedAt ausente al instante de aprobación validado. Iter3504: pruebas SQLite cruzadas entre rutas modernas y heredadas. Iter3505: focalizadas x3 PASS; selección amplia excedió timeout, no validada. Pendientes: contrato temporal histórico PX1.3, aceptación PX6.1 externa RPC/journal/ACK/reinicio/finality/reorg, PX1.1/PX1.2 semántica, 46 E2E, suites generales. Global histórico 82%/18%; X.5 no medido. Próxima iteración 3506: ampliar cierre funcional y ejecutar pruebas cruzadas acotadas.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3502

Base aplicada 3427. Incremental acumulativo pendiente 3428–3502; NO solicitar aplicación. Iter3500–3501: seis archivos de tests ajustados para preservar contratos actuales y ventanas temporales vigentes; ninguna modificación productiva. Iter3502: selección ampliada Budget/Campaign/Approval/Idempotenc x2 PASS, go vet SQLite PASS. Pendientes: PX1.3 integral, PX6.1 RPC externo y finality/reorg, PX1.1/PX1.2 semántica, 46 E2E externos, suites generales. Global histórico 82%/18%; X.5 no medido. Próxima iteración 3503: ampliar cobertura de PX6.1 y contrato temporal contable.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3499

Base aplicada 3427. Incremental acumulativo pendiente 3428–3499. NO solicitar aplicación. Iter3497–3498: controles de pertenencia del estado insertado a estados contables con límite positivo en rutas moderna y heredada. Iter3499: regresión SQLite x3 PASS y go vet PASS. La selección ampliada de tests Budget/Campaign/Approval/Idempotenc FALLÓ por expectativas históricas y ventanas incompatibles; NO declarar suite general PASS. Reconciliar semántica y fixtures antes de cierre. PX1.3 y PX6.1 pendientes. Global histórico 82%/18%; X.5 no medido; E2E externos 0/46. Próxima iteración 3500.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3496

Base aplicada 3427. Incremental acumulativo pendiente 3428–3496. NO solicitar aplicación todavía. Iter3492: compatibilidad temporal pendiente sin cambio. Iter3493–3495: cerrar bypass por filtros de estados vacíos con límite diario positivo (campaña y legacy) o límite de campaña positivo. Regresiones focalizadas SQLite x3 PASS; go vet SQLite PASS. Global histórico 82%/18%; X.5 no medido; E2E externos 0/46. Próxima iteración 3497: PX1.3 compatibilidad contable y PX6.1 aceptación externa.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3491

Base aplicada 3427. Incremental acumulativo pendiente 3428–3491. NO solicitar aplicación todavía. Iter3488–3489: rechazar timestamps de creación futuros en nuevas aprobaciones con presupuestos, tanto campaña como legacy. Iter3490: regresiones históricas ajustadas a rechazo de evidencia adulterada; selección ampliada x2 PASS, go vet SQLite PASS. Global histórico 82%/18%; X.5 no medido; E2E externos 0/46. Próxima iteración 3492: PX1.3 y PX6.1, cierres integrales pendientes.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3487

Base aplicada 3427. Incremental acumulativo pendiente 3428–3487. NO solicitar aplicación todavía. Iter3486: nueva aprobación con presupuesto diario heredado requiere que el instante de aprobación pertenezca a la ventana; replay idempotente mantiene resultado original. Iter3487: regresiones focalizadas x3 PASS, go vet SQLite PASS; suites integrales y RPC externo pendientes. Global histórico 82%/18%; X.5 no medido; E2E externos 0/46. Próxima iteración 3488: cierre funcional PX1.3/PX6.1.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3485

Base aplicada 3427. Incremental acumulativo pendiente 3428–3485. NO solicitar aplicación todavía. Iter3483: rechazar importes negativos históricos en acumuladores de presupuesto diario y campaña. Iter3484: rechazar negativos en CampaignUsage. Iter3485: regresiones focalizadas x3 PASS, go vet SQLite PASS; suites integrales y RPC externo pendientes. Global histórico 82%/18%; X.5 no medido; E2E externos 0/46. Próxima iteración 3486: continuar cierre funcional PX1.3/PX6.1.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3482

Base aplicada 3427. Incremental acumulativo pendiente 3428–3482. NO solicitar aplicación todavía. Iter3480: rechazo de ventanas contables ausentes o invertidas en ruta legacy para nuevas solicitudes, preservando replay idempotente. Iter3481: rechazo de filtros de estados duplicados o desconocidos. Iter3482: regresiones focalizadas x3 PASS y go vet SQLite PASS; suites integrales y RPC externo pendientes. Global histórico 82%/18%; X.5 no medido; E2E externos 0/46. Próxima iteración 3483: cierre funcional PX1.3 y PX6.1.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3479

Base aplicada 3427. Incremental acumulativo pendiente 3428–3479. NO solicitar aplicación todavía. Iter3477: rechazo de presupuesto negativo en ruta diaria legacy. Iter3478: validación tokenID contable versus claim.TokenID en ruta token-scoped. Iter3479: regresiones focalizadas x3 PASS y go vet SQLite PASS; suites integrales y RPC externo pendientes. Global histórico 82%/18%; X.5 no medido; E2E externos 0/46. Próxima iteración 3480: cierre funcional PX1.3 y PX6.1.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3476

Base aplicada 3427. Incremental acumulativo pendiente 3428–3476. NO solicitar aplicación todavía. Iter3475: rechazo de consumos previos negativos en lector histórico, diario y campaña. Iter3476: regresiones aritmética e idempotencia x2 PASS; sin suites integrales. Pendientes PX6.1 aceptación externa, PX1.3 integral, PX1.1/PX1.2 semántica, finality/reorg externo, 46 E2E externos 0 certificados. Global histórico 82%/18%; X.5 no medido. Próxima iteración 3477: cierre funcional de presupuesto/idempotencia y PX6.1.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3474

Base aplicada 3427. Incremental acumulativo pendiente 3428–3474. NO solicitar aplicación todavía. Iter3472: replay idempotente antes de verificar pertenencia al presupuesto temporal. Iter3473: replay sin reconstruir ventana histórica; nuevas aprobaciones siguen validadas. Iter3474: focales x3 PASS, race focal x2 PASS, go vet SQLite PASS. Pendientes PX6.1 aceptación externa, PX1.3 integral, PX1.1/PX1.2 semántica, finality/reorg externo, 46 E2E externos 0 certificados. Global histórico 82%/18%; X.5 no medido. Próxima iteración 3475: ampliar escenarios funcionales y cierre de idempotencia y presupuestos, después PX6.1.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3471

Base aplicada 3427. Incremental acumulativo pendiente 3428–3471. NO solicitar aplicación todavía. Iter3469: presupuesto diario efectivo negativo rechazado por escritor, regresión SQLite sin persistencia y caso positivo. Iter3470: regresiones focalizadas x3 PASS y go vet SQLite PASS. Iter3471: empaquetado. Pendientes PX6.1 aceptación externa, PX1.3 integral, PX1.1/PX1.2 semántica, finality/reorg externo, 46 E2E externos 0 certificados. Global histórico 82%/18%; X.5 no medido. Próxima iteración 3472: cierre funcional, con énfasis en presupuesto y semántica de idempotencia.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3468

Base aplicada 3427. Incremental acumulativo pendiente 3428–3468. NO solicitar aplicación todavía. Iter3465: escritor rechaza ventana contable que excluye instante de aprobación. Iter3466: escritor rechaza estados contables duplicados/desconocidos antes de la transacción. Iter3467: regresiones focalizadas x3 PASS, race x2 PASS, go vet SQLite PASS. Iter3468: empaquetado. Pendientes PX6.1 aceptación externa, PX1.3 integral, PX1.1/PX1.2 semántica, finality/reorg externo, 46 E2E externos 0 certificados. Global histórico 82%/18%; X.5 no medido. Próxima iteración 3469: cerrar escenarios funcionales y detectar brechas productivas antes de aplicar.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3464

Base aplicada 3427. Incremental acumulativo pendiente 3428–3464. NO solicitar aplicación todavía. Iter3460: escritor ignora presupuesto de campaña sin campaña. Iter3461: lector rechaza presupuesto o consumo fantasma en evidencia v1 sin campaña. Iter3462: regresión de persistencia y presupuesto de campaña efectivo tras reinicio SQLite. Iter3463: focalizadas x3 PASS, race x2 PASS, go vet SQLite PASS; sin suite general ni RPC EVM externo. Iter3464: empaquetado. Pendientes PX6.1 aceptación externa, PX1.3 integral, PX1.1/PX1.2 semántica, finality/reorg externo, 46 E2E externos 0 certificados. Global histórico 82%/18%; X.5 no medido. Próxima iteración 3465: completar escenarios funcionales y detectar brechas productivas antes de aplicar.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3459

Base aplicada 3427. Incremental acumulativo pendiente 3428–3459. NO solicitar aplicación todavía. Iter3456–3458: ampliación integrada HTTP RPC ambiguo, journal, restart, ACK y rechazo de chainID incorrecto, recibo nil sin error y cabecera de altura incorrecta; dos variantes Once345 y Renewing348. Iter3459: focalizadas x3 PASS, go vet SQLite PASS; sin suite general ni RPC EVM externo. Esta entrega añade pruebas de aceptación integrada, no cambios de producción. Pendientes PX6.1 aceptación externa, PX1.3 integral, PX1.1/PX1.2 semántica, finality/reorg externo, 46 E2E externos 0 certificados. Global histórico 82%/18%; X.5 no medido. Próxima iteración 3460: buscar defectos productivos reproducibles y cerrar bloques antes de aplicar.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3455

Base aplicada 3427. Incremental acumulativo pendiente 3428–3455. NO solicitar aplicación todavía. Iter3452–3454: ampliación integrada HTTP RPC ambiguo, journal, restart, ACK y rechazo de cabecera ausente, cabecera reorganizada, altura regresada y profundidad insuficiente; dos variantes Once345 y Renewing348. Iter3455: focalizadas x3 PASS, race x2 PASS, go vet SQLite PASS; sin suite general ni RPC EVM externo. Una expectativa inicial de profundidad fue corregida en el test (bloque 100, altura 102 equivale a tres confirmaciones). Esta entrega añade pruebas de aceptación integrada, no cambios de producción. Pendientes PX6.1 aceptación externa, PX1.3 integral, PX1.1/PX1.2 semántica, finality/reorg externo, 46 E2E externos 0 certificados. Global histórico 82%/18%; X.5 no medido. Próxima iteración 3456: buscar defectos productivos reproducibles y cerrar bloques antes de aplicar.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3451

Base aplicada 3427. Incremental acumulativo pendiente 3428–3451. NO solicitar aplicación todavía. Iter3448–3450: ampliación integrada HTTP RPC ambiguo, journal, restart, ACK y rechazo de recibo revertido, hash ajeno o altura no canónica; dos variantes Once345 y Renewing348. Iter3451: focalizadas x3 PASS, race x2 PASS, go vet SQLite PASS; sin suite general ni RPC EVM externo. Esta entrega añade pruebas de aceptación integrada, no cambios de producción. Pendientes PX6.1 aceptación externa, PX1.3 integral, PX1.1/PX1.2 semántica, finality/reorg externo, 46 E2E externos 0 certificados. Global histórico 82%/18%; X.5 no medido. Próxima iteración 3452: buscar defectos productivos reproducibles, ampliar pruebas de recuperación con RPC externo y cerrar bloques antes de aplicar.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3447

Base aplicada 3427. Incremental acumulativo pendiente 3428–3447. NO solicitar aplicación todavía. Iter3444–3446: ampliación integrada HTTP RPC ambiguo, journal, restart, sucesión, ACK e idempotencia por los dos operadores productivos Once345 y Renewing348. Iter3447: focalizadas x3 PASS, go vet SQLite PASS; sin race, suite general ni RPC EVM externo. Esta entrega añade pruebas de aceptación integrada, no un cambio de producción nuevo. Pendientes PX6.1 aceptación externa, PX1.3 integral, PX1.1/PX1.2 semántica, finality/reorg externo, 46 E2E externos 0 certificados. Global histórico 82%/18%; X.5 no medido. Próxima iteración 3448: buscar defectos productivos reproducibles en integración RPC/reorg y cerrar bloques antes de aplicar.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3443

Base aplicada 3427. ZIP incremental acumulativo pendiente 3428–3443. NO solicitar aplicación todavía. Iter3441: barrera de continuidad y vencimiento después del join del heartbeat renewing. Iter3442: regresión cancelación desde inspección final y limpieza de lease. Iter3443: focalizadas x3 PASS, go vet SQLite PASS; sin race, suite general ni E2E externo. Pendientes PX6.1 integración externa, PX1.3 integral, PX1.1/PX1.2 semántica, EVM finality/reorg externo, 46 E2E 0 certificados. Global histórico 82%/18%; X.5 no medido. Próxima iteración 3444: pruebas integradas de sucesión, RPC ambiguo y journal/ACK.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3440

Base aplicada 3427. ZIP incremental acumulativo pendiente 3428–3440. NO solicitar aplicación todavía. Iter3438: barrera final de expiración para one-shot recovery. Iter3439: barrera final de expiración y continuidad del heartbeat para renewing recovery. Iter3440: focalizadas x2 PASS, go vet SQLite PASS; selección amplia de tests timeout, reejecutada en grupos focalizados. Sin E2E externo ni suite integral. Pendientes: PX6.1 integración RPC/journal/ACK/reinicio, PX1.3 integral, PX1.1/PX1.2, EVM finality/reorg externo, 46 E2E 0 certificados. 82% global/18% pendiente histórico; X.5 sin porcentaje independiente. Próxima iteración 3441: pruebas de límites de autoridad e integración productiva.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3437

Base aplicada 3427; incremental acumulativo pendiente 3428–3437. NO solicitar aplicación todavía. Iter3435: defensa de lectura ante valores no booleanos de wallet proof; SQLite CHECK impide escribirlos, confirmado mediante regresión. Iter3436: rechazar evidencia JSON de estados no canónica respecto de json.Marshal del escritor transaccional; regresión con mutación y restauración en SQLite real. Iter3437: regresiones 3435/3433/3431/3429 normales x3 PASS, race x2 PASS, go vet SQLite PASS; empaquetado e integridad comprobados. No hubo cierre integral PX1.3 ni PX6.1; no se ejecutaron suites generales ni E2E externo. Pendientes: PX1.3 integral, PX6.1 RPC/journal/ACK/reinicio, PX1.1/PX1.2 semántica, finality/reorg EVM externo, 46 contratos E2E (0 certificados). Estimación histórica 82% global/18% pendiente, X.5 no cuantificable. Próxima iteración 3438: priorizar integración productiva PX6.1 y cierre funcional por bloque, evitando sucesión de validaciones aisladas.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT_MAESTRO — corte 3434

Base aplicada 3427. Incremental acumulativo pendiente 3428–3434; no solicitar aplicación todavía. Hito 3433: el lector histórico PX1.3 rechaza ventanas contables válidas pero desplazadas fuera del instante de aprobación; SQLite real comprueba desplazamiento anterior/posterior y restauración. Regresiones 3426/3429/3431/3433 normales x2 PASS; race x2 PASS; go vet SQLite PASS. Hito 3434: actualización documental y empaquetado. No se ejecutó suite SQLite integral ni E2E externo. Pendientes: PX1.3 cierre integral, PX6.1 RPC/journal/ACK/reinicio, PX1.1/PX1.2, EVM finality/reorg externo, 46 E2E (0 certificados). Global histórico 82%/18% sin recalibración; X.5 no cuantificable. Próxima iteración 3435.

## Continuidad íntegra heredada

# SCAVIUM Faucet — Implementación 26 — PROMPT MAESTRO — corte 3432

Base aplicada 3427; acumulativo 3428–3432. 3431: rechazo de ventanas contables ausentes para evidencia enforcement v1; 3432: regresiones focalizadas x2 PASS, race timeout. Sin cierre PX1.3/PX6.1 ni E2E. No aplicar todavía. Histórico 82%/18%; X.5 sin porcentaje; E2E 0/46.

## Continuidad íntegra heredada del corte 3430

# SCAVIUM Faucet — Implementación 26 — PROMPT MAESTRO — corte 3430

Base aplicada 3427. Acumulativo 3428–3430. 3429: comprobación aritmética de presupuesto histórico v1; 3430: regresiones x3 y vet SQLite PASS. PX1.3 y PX6.1 no cerrados. No pedir aplicación hasta cierre amplio. Histórico 82%/18%; X.5 no cuantificado; E2E 0/46.

## Continuidad íntegra heredada del corte 3428

# SCAVIUM Faucet — Implementación 26 — PROMPT MAESTRO — corte 3428

Base 3427 aplicada; incremental nuevo 3428–N. Se corrigió coherencia de evidencia histórica invite/redención para snapshots enforcement v1, con regresión focalizada. Continuar PX1.3 integral, PX6.1 RPC/finality/reorg, PX1.1/PX1.2 y 46 E2E. No aplicar hasta cierre amplio. Mantener Go 1.23.2 offline, auditoría append-only, pruebas focalizadas y documentación exacta. Histórico 82%/18%; X.5 no cuantificado; E2E 0/46. Race intentado y agotó timeout, no aprobado.

## Continuidad íntegra heredada del corte 3427

# SCAVIUM Faucet - Implementacion 26 - PROMPT_MAESTRO - corte 3427

Continuar desde corte 3427, siguiente 3428. Base aplicada 3227; ZIP acumulativo 3228-3427. Implementacion 26. Nueva validacion PX1.3 en historical_policy_evidence_iter3297.go y prueba 3426. Priorizar nuevas correcciones funcionales, PX6.1 finality/reorg y PX1.3 cobertura integral. Go 1.23.2 offline, auditoria append-only, no pedir aplicar aun.

Estado historico 82% implementado, 18% pendiente, X.5 no cuantificado, E2E 0/46. No solicitar aplicar.

## Historial heredado del corte 3425

# SCAVIUM Faucet - Implementacion 26 - PROMPT_MAESTRO - corte 3425

Continuar desde corte 3425, siguiente 3426. Base aplicada 3227; ZIP acumulativo 3228-3425. Implementacion 26. Recorrido RPC HTTP ambiguo -> journal durable -> ACK -> restart ya cubierto por TestWorker3268, fortalecido en 3425 con identidad de ACK persistido. Avanzar con correcciones funcionales y PX1.3, PX1.1/PX1.2; no repetir pruebas ya existentes. Auditoria append-only, Go 1.23.2 offline, no pedir aplicar aun.

Estado historico 82% implementado, 18% pendiente, X.5 no cuantificado, E2E 0/46. No solicitar aplicar.

## Historial heredado del corte 3424

# SCAVIUM Faucet - Implementacion 26 - PROMPT_MAESTRO - corte 3424

Continuar desde corte 3424, siguiente 3425. Base aplicada 3227; ZIP acumulativo 3228-3424. Implementacion 26. Priorizar prueba integral RPC ambiguo -> journal durable -> ACK -> restart con SQLite real y RPC simulado/externo; PX1.3 y PX1.1/PX1.2. Auditoria append-only, Go 1.23.2 offline, no pedir aplicar aun.

Estado historico 82% implementado, 18% pendiente, X.5 no cuantificado, E2E 0/46. No solicitar aplicar.

## Historial heredado del corte 3422

# SCAVIUM Faucet - Implementacion 26 - PROMPT_MAESTRO - corte 3422

Continuar desde corte 3422, siguiente 3423. Base aplicada 3227; ZIP acumulativo 3228-3422. Implementacion 26. Priorizar prueba integral RPC ambiguo -> journal durable -> ACK -> restart con SQLite real y RPC simulado/externo; PX1.3 y PX1.1/PX1.2. Auditoria append-only, Go 1.23.2 offline, no pedir aplicar aun.

Estado historico 82% implementado, 18% pendiente, X.5 no cuantificado, E2E 0/46. No solicitar aplicar.

## Historial heredado del corte 3421

# SCAVIUM Faucet - Implementacion 26 - PROMPT_MAESTRO - corte 3421

Continuar desde corte 3421, siguiente 3422. Base aplicada 3227; ZIP acumulativo 3228-3421. Implementacion 26. Priorizar aceptacion integral RPC ambiguo -> journal durable -> ACK -> restart con SQLite real y RPC simulado/externo; PX1.3 y PX1.1/PX1.2. Auditoria append-only, Go 1.23.2 offline, no pedir aplicar aun.

Estado historico 82% implementado, 18% pendiente, X.5 no cuantificado, E2E 0/46. No solicitar aplicar.

## Historial heredado del corte 3419

# SCAVIUM Faucet - Implementacion 26 - PROMPT_MAESTRO - corte 3419

Continuar desde corte 3419, proxima iteracion 3420. Base aplicada 3227; ZIP acumulativo 3228-3419. Priorizar cierre integral RPC ambiguo -> journal durable -> ACK -> restart con SQLite real y RPC simulado/externo; PX1.3 y PX1.1/PX1.2. Auditoria append-only, Go 1.23.2 offline, no solicitar aplicar aun.

Estado historico 82% implementado, 18% pendiente, X.5 no cuantificado, E2E 0/46. No solicitar aplicar.

## Historial heredado del corte 3417

# SCAVIUM Faucet - Implementacion 26 - PROMPT_MAESTRO - corte 3417

Continuar desde corte 3417, proxima iteracion 3418. Base aplicada 3227; ZIP acumulativo 3228-3417. Produccion valida ChainID al terminar reconciliacion de arranque, tambien sin journal. Mantener auditoria append-only, Go 1.23.2 offline, priorizar pruebas integradas RPC ambiguo -> journal -> ACK -> restart, PX1.3 y PX1.1/PX1.2.

Estado historico 82% implementado, 18% pendiente, X.5 no cuantificado, E2E 0/46. No solicitar aplicar.

## Historial heredado del corte 3415

# SCAVIUM Faucet - Implementacion 26 - PROMPT_MAESTRO - corte 3415

Continuar desde corte 3415; siguiente 3416. Base aplicada 3227; ZIP acumulativo desde 3228. Tests 3414-3415 cubren reservas sending concurrentes con callback/entre ciclos. Priorizar flujo real RPC ambiguo -> journal -> ACK -> restart y defectos funcionales; conservar auditoria append-only y entorno offline Go 1.23.2.

Estado historico 82% implementado, 18% pendiente, X.5 no cuantificado, E2E 0/46. No solicitar aplicar.

## Historial heredado del corte 3413

# SCAVIUM Faucet - Implementacion 26 - PROMPT MAESTRO - corte 3413

Continuar desde corte 3413; base aplicada 3227, siguiente 3414. ZIP acumulativo, audit append-only, Go 1.23.2 y dependencias offline. Tests 3412-3413 comprueban barreras SQLite durante y entre ciclos del worker. Priorizar aceptacion E2E RPC ambiguo -> journal -> ACK -> restart con SQLite real y worker; PX1.3 y PX1.1/1.2 pendientes. Global 82/18 historico, X.5 sin cifra verificada, E2E 0/46. No aplicar aun.

## Historial heredado del corte 3411

# SCAVIUM Faucet - Implementacion 26 - PROMPT MAESTRO - corte 3411

Continuar desde corte 3411; base aplicada 3227, siguiente 3412. ZIP acumulativo, audit append-only, Go 1.23.2 y dependencias offline. Tests 3410-3411 comprueban cambio/restauracion de red RPC entre ciclos. Priorizar aceptacion E2E RPC ambiguo -> journal -> ACK -> restart con SQLite real y worker; PX1.3 y PX1.1/1.2 pendientes. Global 82/18 historico, X.5 sin cifra verificada, E2E 0/46. No aplicar aun.

## Historial heredado del corte 3409

# SCAVIUM Faucet - Implementacion 26 - PROMPT MAESTRO - corte 3409

Continuar desde corte 3409; base aplicada 3227, siguiente 3410. ZIP acumulativo, audit append-only, Go 1.23.2 y dependencias offline. Regresion de barrera cancelada completada; priorizar E2E RPC ambiguo -> journal -> ACK -> restart, worker y pruebas integradas; PX1.3 y PX1.1/1.2 pendientes. Global 82/18 historico, X.5 sin cifra verificada, E2E 0/46. No aplicar aun.

## Historial heredado del corte 3407

# SCAVIUM Faucet - Implementacion 26 - PROMPT MAESTRO - corte 3407

Continuar desde corte 3407; base aplicada 3227, siguiente 3408. ZIP acumulativo, audit append-only, Go 1.23.2 y dependencias offline. Priorizar regresion especifica de cancelacion con broadcast_inflight en liveStartupRecovery475 y E2E RPC ambiguo -> journal -> ACK -> restart. PX1.3 y PX1.1/1.2 pendientes. Global 82/18 historico, X.5 sin cifra verificada, E2E 0/46. No aplicar aun.

## Historial heredado del corte 3405

# SCAVIUM Faucet - Implementacion 26 - PROMPT MAESTRO - corte 3405

Continuar desde corte 3405; base aplicada 3227, siguiente 3406. ZIP acumulativo, audit append-only, Go 1.23.2 y dependencias offline. Priorizar regresiones especificas de cancelacion en liveStartupRecovery475 y E2E RPC ambiguo -> journal -> ACK -> restart. PX1.3 y PX1.1/1.2 pendientes. Global 82/18 historico, X.5 sin cifra verificada, E2E 0/46. No aplicar aun.

## Historial heredado del corte 3402

# SCAVIUM Faucet - Implementacion 26 - PROMPT MAESTRO - corte 3402

Continuar desde corte 3402, base aplicada 3227, siguiente iteracion 3403. Mantener ZIP acumulativo solo archivos cambiados desde 3227, auditoria append-only, documentos de continuidad actuales, pruebas focalizadas y race. No pedir aplicar antes del cierre general. Preservar Go 1.23.2, GOMODCACHE offline, GOTOOLCHAIN=local. PX6.1 integrado con worker pero sin aceptacion E2E RPC externo. PX1.3, PX1.1/1.2 pendientes. 82% global historico; 18% pendiente; X.5 sin cifra verificada; E2E 0/46. Hitos 3401 y 3402: barreras de cancelacion antes del reconciliador y despues de inventario.

## Historial heredado del corte 3400

# SCAVIUM Faucet - Implementacion 26 - PROMPT MAESTRO - corte 3400

## Contrato de continuidad
Base aplicada 3227; ZIP acumulativo 3228-3400 SIN APLICAR. Proxima iteracion 3401. Avanzar con multiples iteraciones y correcciones reales, conservar auditoria append-only y tres documentos de continuidad diferenciados. No solicitar aplicacion antes de cierre amplio. No inventar certificaciones ni porcentaje X.5.

## Entorno Go 1.23.2 y dependencias offline del proyecto
Go 1.23.2; GOMODCACHE=/mnt/data/work3228/gomodcache GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off. Dependencias offline scavium-go123-dependencies-impl26-v2.zip (166 modulos). Repo /mnt/data/work3228/scavium-netgen.

## Estado vigente
3399-3400: se rechaza cancelacion posterior al callback y durante segunda comprobacion RPC; app completo, race focalizado y vet PASS. Global historico 82% implementado/18% pendiente; X.5 no verificable; E2E 0/46. Ver HANDOFF_Corte3400, PROXIMA_TAREA_Corte3400 y auditoria historica.

## Historial heredado del corte 3398

# SCAVIUM Faucet - Implementacion 26 - PROMPT MAESTRO - corte 3398

## Contrato de continuidad
Base aplicada 3227; ZIP acumulativo 3228-3398 sin aplicar. Proxima iteracion 3399. Continuar con implementaciones reales y multiples iteraciones, preservar auditoria append-only y tres documentos de continuidad diferenciados. No solicitar aplicacion antes de cierre amplio. No inventar certificaciones ni porcentaje X.5.

## Entorno Go 1.23.2 y dependencias offline del proyecto
Go 1.23.2; GOMODCACHE=/mnt/data/work3228/gomodcache GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off. Dependencias offline scavium-go123-dependencies-impl26-v2.zip (166 modulos). Repo /mnt/data/work3228/scavium-netgen.

## Estado vigente
3398: doble verificacion RPC ChainID por ciclo, antes y despues de reconciliar. Paquete app PASS, race focalizado PASS, vet PASS. Global historico 82% implementado/18% pendiente; X.5 no verificable; E2E 0/46. Ver HANDOFF_Corte3398, PROXIMA_TAREA_Corte3398 y auditoria historica.

## Historial heredado del corte 3397

# SCAVIUM Faucet - Implementacion 26 - PROMPT MAESTRO - corte 3397

## Contrato de continuidad
Base aplicada 3227; ZIP acumulativo 3228-3397 sin aplicar. Proxima iteracion 3398. Continuar con implementaciones reales y multiples iteraciones, preservar auditoria append-only y tres documentos de continuidad diferenciados. No solicitar aplicacion antes de cierre amplio. No inventar certificaciones ni porcentaje X.5.

## Entorno Go 1.23.2 y dependencias offline del proyecto
Go 1.23.2; GOMODCACHE=/mnt/data/work3228/gomodcache GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off. Dependencias offline scavium-go123-dependencies-impl26-v2.zip (166 modulos). Repo /mnt/data/work3228/scavium-netgen.

## Estado vigente
3397: verificacion RPC ChainID por ciclo con journal vacio, suite app PASS, race focalizado PASS, vet PASS. Global historico 82% implementado/18% pendiente; X.5 no verificable; E2E 0/46. Ver HANDOFF_Corte3397, PROXIMA_TAREA_Corte3397 y auditoria historica.

## Historial heredado del corte 3396

# SCAVIUM Faucet - Implementacion 26 - PROMPT MAESTRO - corte 3396

## Contrato de continuidad
Base aplicada 3227; acumulativo 3228-3396 sin aplicar; proxima iteracion 3397. Iterar con codigo y pruebas reales, preservar auditoria append-only, mantener tres documentos diferenciados, ZIP de cambios acumulados desde 3227. No solicitar aplicacion antes de cierre amplio. No inventar certificaciones ni porcentaje X.5.

## Entorno Go 1.23.2 y dependencias offline del proyecto
Go 1.23.2; GOMODCACHE=/mnt/data/work3228/gomodcache GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off. Dependencias offline scavium-go123-dependencies-impl26-v2.zip (166 modulos). Repo /mnt/data/work3228/scavium-netgen.

## Estado vigente
Ultimo codigo productivo 3395, invariantes de red/finalidad en cada ciclo del worker; 3396 regresion positiva. Global historico 82% implementado/18% pendiente; X.5 no verificable; E2E 0/46. Ver HANDOFF_Corte3396, PROXIMA_TAREA_Corte3396 y auditoria historica.

## Historial heredado del corte 3394

# SCAVIUM Faucet - Implementacion 26 - PROMPT MAESTRO - corte 3394

## Contrato de continuidad
Base aplicada 3227; acumulativo 3228-3394 sin aplicar; proxima iteracion 3395. Iterar con codigo y pruebas reales, preservar auditoria append-only, mantener tres documentos diferenciados, ZIP de cambios acumulados desde 3227. No solicitar aplicacion antes de cierre amplio. No inventar certificaciones ni porcentaje X.5.

## Entorno Go 1.23.2 y dependencias offline del proyecto
Go 1.23.2; GOMODCACHE=/mnt/data/work3228/gomodcache GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off. Dependencias offline scavium-go123-dependencies-impl26-v2.zip (166 modulos). Repo /mnt/data/work3228/scavium-netgen.

## Estado vigente
Ultimo codigo productivo 3394, preflight del journal firmado con identidad exacta. Global historico 82% implementado/18% pendiente; X.5 no verificable; E2E 0/46. Ver HANDOFF_Corte3394, PROXIMA_TAREA_Corte3394 y auditoria historica.

## Historial heredado del corte 3393

# SCAVIUM Faucet - Implementacion 26 - PROMPT MAESTRO - corte 3393

## Contrato de continuidad
Base aplicada 3227; acumulativo 3228-3393 sin aplicar; proxima iteracion 3394. Iterar con codigo y pruebas reales, preservar auditoria append-only, mantener tres documentos diferenciados, ZIP de cambios acumulados desde 3227. No solicitar aplicacion antes de cierre amplio. No inventar certificaciones ni porcentaje X.5.

## Entorno Go 1.23.2 y dependencias offline del proyecto
Go 1.23.2; GOMODCACHE=/mnt/data/work3228/gomodcache GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off. Dependencias offline scavium-go123-dependencies-impl26-v2.zip (166 modulos). Repo /mnt/data/work3228/scavium-netgen.

## Estado vigente
Ultimo codigo productivo 3392; pruebas 3392-3393. Global historico 82% implementado/18% pendiente; X.5 no verificable; E2E 0/46. Ver HANDOFF_Corte3393, PROXIMA_TAREA_Corte3393 y auditoria historica.

## Historial heredado del corte 3391

# SCAVIUM Faucet - Implementacion 26 - PROMPT MAESTRO - corte 3391

## Contrato de continuidad
Base aplicada 3227; acumulativo 3228-3391 sin aplicar; proxima iteracion 3392. Iterar con codigo y pruebas reales, preservar auditoria append-only, mantener tres documentos diferenciados, ZIP de cambios acumulados desde 3227. No solicitar aplicacion antes de cierre amplio. No inventar certificaciones ni porcentaje X.5.

## Entorno Go 1.23.2 y dependencias offline del proyecto
Go 1.23.2; GOMODCACHE=/mnt/data/work3228/gomodcache GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off. Dependencias offline scavium-go123-dependencies-impl26-v2.zip (166 modulos). Repo /mnt/data/work3228/scavium-netgen.

## Estado vigente
Ultimo codigo productivo 3391; pruebas 3390-3391. Global historico 82% implementado/18% pendiente; X.5 no verificable; E2E 0/46. Ver HANDOFF_Corte3391, PROXIMA_TAREA_Corte3391 y auditoria historica.

## Historial heredado del corte 3389

# SCAVIUM Faucet - Implementacion 26 - PROMPT MAESTRO - corte 3389

## Contrato de continuidad
Base aplicada 3227; acumulativo 3228-3389 sin aplicar; proxima iteracion 3390. Iterar con codigo y pruebas reales, preservar auditoria append-only, mantener tres documentos diferenciados, ZIP de cambios acumulados desde 3227. No solicitar aplicacion antes de cierre amplio. No inventar certificaciones ni porcentaje X.5.

## Entorno Go 1.23.2 y dependencias offline del proyecto
Go 1.23.2; GOMODCACHE=/mnt/data/work3228/gomodcache GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off. Dependencias offline scavium-go123-dependencies-impl26-v2.zip (166 modulos). Repo /mnt/data/work3228/scavium-netgen.

## Estado vigente
Ultimo codigo productivo 3388; pruebas 3389. Global historico 82% implementado/18% pendiente; X.5 no verificable; E2E 0/46. Ver HANDOFF_Corte3389, PROXIMA_TAREA_Corte3389 y auditoria historica.

## Historial heredado del corte 3387

# SCAVIUM Faucet - Implementacion 26 - PROMPT MAESTRO - corte 3387

## Contrato de continuidad
Base aplicada 3227; acumulativo 3228-3387 sin aplicar; proxima iteracion 3388. Iterar con codigo y pruebas reales, preservar auditoria append-only, mantener tres documentos diferenciados, ZIP de cambios acumulados desde 3227. No solicitar aplicacion antes de cierre amplio. No inventar certificaciones ni porcentaje X.5.

## Entorno Go 1.23.2 y dependencias offline del proyecto
Go 1.23.2; GOMODCACHE=/mnt/data/work3228/gomodcache GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off. Dependencias offline scavium-go123-dependencies-impl26-v2.zip (166 modulos). Repo /mnt/data/work3228/scavium-netgen.

## Estado vigente
Ultimo codigo productivo 3386; pruebas 3387. Global historico 82% implementado/18% pendiente; X.5 no verificable; E2E 0/46. Ver HANDOFF_Corte3387, PROXIMA_TAREA_Corte3387 y auditoria historica.

## Historial heredado del corte 3385

# SCAVIUM Faucet - Implementacion 26 - PROMPT MAESTRO - corte 3385

## Contrato de continuidad
Base aplicada 3227; acumulativo 3228-3385 no aplicado; proxima iteracion 3386. Implementaciones y regresiones reales, auditoria append-only, tres documentos diferenciados, ZIP solo cambios acumulados desde 3227. No solicitar aplicacion antes de cierre amplio. No inventar certificaciones.

## Entorno Go 1.23.2 y dependencias offline del proyecto
Go 1.23.2; GOMODCACHE=/mnt/data/work3228/gomodcache GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off. Dependencias offline scavium-go123-dependencies-impl26-v2.zip (166 modulos). Repo /mnt/data/work3228/scavium-netgen.

## Estado vigente
Ultimo codigo productivo 3382; cobertura 3385. Historico 82% implementado/18% pendiente; X.5 no verificable; E2E 0/46. Ver HANDOFF_Corte3385, PROXIMA_TAREA_Corte3385 y auditoria historica.

## Historial heredado del corte 3383

# SCAVIUM Faucet - Implementacion 26 - PROMPT MAESTRO - corte 3383

## Contrato de continuidad
Base aplicada 3227; acumulativo 3228-3383 sin aplicar. Proxima iteracion 3384. Implementar codigo y pruebas reales, preservar auditoria append-only, mantener tres documentos diferenciados y ZIP con cambios acumulados desde 3227. No pedir aplicar hasta cierre funcional amplio. No inventar certificaciones ni pruebas.

## Entorno Go 1.23.2 y dependencias offline del proyecto
Go 1.23.2; GOMODCACHE=/mnt/data/work3228/gomodcache GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off. Dependencias offline `scavium-go123-dependencies-impl26-v2.zip`, 166 modulos. Repo `/mnt/data/work3228/scavium-netgen`.

## Estado vigente
Codigo productivo 3382. 82%/18% historico; X.5 no verificable; E2E 0/46. Consultar HANDOFF_Corte3383, PROXIMA_TAREA_Corte3383 y auditoria completa.

## Historial heredado del corte 3381

# SCAVIUM Faucet - Implementacion 26 - PROMPT MAESTRO - corte 3381

## Contrato de continuidad
Base aplicada 3227; acumulativo 3228-3381 sin aplicar. Proxima iteracion 3382. Implementar codigo y pruebas reales, preservar auditoria append-only, mantener tres documentos diferenciados y ZIP con cambios acumulados desde 3227. No pedir aplicar hasta cierre funcional amplio. No inventar certificaciones ni pruebas.

## Entorno Go 1.23.2 y dependencias offline del proyecto
Go 1.23.2; GOMODCACHE=/mnt/data/work3228/gomodcache GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off. Dependencias offline `scavium-go123-dependencies-impl26-v2.zip`, 166 modulos. Repo `/mnt/data/work3228/scavium-netgen`.

## Estado vigente
Codigo productivo 3381. 82%/18% historico; X.5 no verificable; E2E 0/46. Consultar HANDOFF_Corte3381, PROXIMA_TAREA_Corte3381 y auditoria completa.

## Historial heredado del corte 3380

# SCAVIUM Faucet — Implementación 26 — PROMPT MAESTRO — corte 3380

## Contrato de continuidad
Base aplicada 3227; ZIP acumulativo 3228–3380 aún sin aplicar. Próxima iteración 3381. Iterar realmente sobre código y pruebas, mantener auditoría append-only, tres documentos por corte diferenciados, ZIP únicamente con cambios acumulados desde 3227. No solicitar aplicar hasta cierre funcional general. No atribuir pruebas no ejecutadas.

## Entorno Go 1.23.2 y dependencias offline del proyecto
Go 1.23.2, `GOMODCACHE=/mnt/data/work3228/gomodcache GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off`; ZIP compartido `scavium-go123-dependencies-impl26-v2.zip` (166 módulos). Ruta `/mnt/data/work3228/scavium-netgen`.

## Estado vigente
Último código producción 3380, última regresión 3380; global histórico 82% implementado/18% pendiente; X.5 sin porcentaje verificable; E2E 0/46. Ver HANDOFF_Corte3380, PROXIMA_TAREA_Corte3380 y auditoría íntegra.

## Historial heredado del corte 3379

# SCAVIUM Faucet — Implementación 26 — PROMPT MAESTRO — corte 3379

## Contrato de continuidad
Base aplicada 3227; ZIP acumulativo 3228–3379 aún sin aplicar. Próxima iteración 3380. Iterar realmente sobre código y pruebas, mantener auditoría append-only, tres documentos por corte diferenciados, ZIP únicamente con cambios acumulados desde 3227. No solicitar aplicar hasta cierre funcional general. No atribuir pruebas no ejecutadas.

## Entorno Go 1.23.2 y dependencias offline del proyecto
Go 1.23.2, `GOMODCACHE=/mnt/data/work3228/gomodcache GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off`; ZIP compartido `scavium-go123-dependencies-impl26-v2.zip` (166 módulos). Ruta `/mnt/data/work3228/scavium-netgen`.

## Estado vigente
Último código producción 3356, últimas regresiones 3379; global histórico 82% implementado/18% pendiente; X.5 sin porcentaje verificable; E2E 0/46. Ver HANDOFF_Corte3379, PROXIMA_TAREA_Corte3379 y auditoría íntegra.

## Historial heredado del corte 3377

# SCAVIUM Faucet — Implementación 26 — PROMPT MAESTRO — corte 3377

## Contrato de continuidad
Base aplicada 3227; ZIP acumulativo 3228–3377 aún sin aplicar. Próxima iteración 3378. Iterar realmente sobre código y pruebas, mantener auditoría append-only, tres documentos por corte diferenciados, ZIP únicamente con cambios acumulados desde 3227. No solicitar aplicar hasta cierre funcional general. No atribuir pruebas no ejecutadas.

## Entorno Go 1.23.2 y dependencias offline del proyecto
Go 1.23.2, `GOMODCACHE=/mnt/data/work3228/gomodcache GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off`; ZIP compartido `scavium-go123-dependencies-impl26-v2.zip` (166 módulos). Ruta `/mnt/data/work3228/scavium-netgen`.

## Estado vigente
Último código producción 3356, últimas regresiones 3377; global histórico 82% implementado/18% pendiente; X.5 sin porcentaje verificable; E2E 0/46. Ver HANDOFF_Corte3377, PROXIMA_TAREA_Corte3377 y auditoría íntegra.

## Historial heredado del corte 3375

# SCAVIUM Faucet — Implementación 26 — PROMPT MAESTRO — corte 3375

## Contrato de continuidad
Continuar desde base aplicada 3227 y ZIP acumulativo 3228–3375 todavía sin aplicar; próxima iteración 3376. Ejecutar iteraciones reales, con código y pruebas, sin atribuir pruebas no ejecutadas; actualizar auditoría append-only y tres documentos específicos de corte, preservando historia anterior. No solicitar aplicar hasta cierre funcional general.

## Entorno Go 1.23.2 y dependencias offline del proyecto
Go 1.23.2; `GOMODCACHE=/mnt/data/work3228/gomodcache GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off`. ZIP compartido `scavium-go123-dependencies-impl26-v2.zip` (166 módulos). Ruta `/mnt/data/work3228/scavium-netgen`.

## Estado y fuentes
Último código de producción 3356, últimas regresiones 3375. Histórico 82%/18%; X.5 sin % verificable; E2E 0/46. Consultar HANDOFF_Corte3375, PROXIMA_TAREA_Corte3375 y auditoría estática completa.

## Historial heredado del corte 3371

# SCAVIUM Faucet — Implementación 26 — PROMPT MAESTRO — corte 3371

Continuar desde base aplicada 3227, ZIP acumulativo 3228–3371 sin aplicar; próxima iteración 3372. Iterar realmente sobre código y pruebas, mantener auditoría append-only, preservar documentación previa y actualizar por corte los tres documentos de continuidad con funciones diferenciadas.

Entorno Go 1.23.2 y dependencias offline del proyecto: `GOMODCACHE=/mnt/data/work3228/gomodcache GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off`. ZIP compartido `scavium-go123-dependencies-impl26-v2.zip` (166 módulos). Histórico 82% implementado/18% pendiente, X.5 no verificable, E2E 0/46.

Consultar HANDOFF_Corte3371 y PROXIMA_TAREA_Corte3371, junto con auditoría estática completa.

## Historial heredado del corte 3368

# SCAVIUM Faucet — Implementación 26 — PROMPT MAESTRO — corte 3368

Continuar desde base aplicada 3227, ZIP acumulativo 3228–3368 sin aplicar; próxima iteración 3369. Iterar realmente sobre código y pruebas, no inventar resultados, mantener auditoría append-only, preservar documentación previa y actualizar por corte los tres documentos de continuidad con funciones diferenciadas.

Entorno Go 1.23.2 y dependencias offline del proyecto: `GOMODCACHE=/mnt/data/work3228/gomodcache GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off`. ZIP compartido `scavium-go123-dependencies-impl26-v2.zip` (166 módulos). Histórico 82% implementado/18% pendiente, X.5 no verificable, E2E 0/46.

Consultar HANDOFF_Corte3368 y PROXIMA_TAREA_Corte3368, junto con auditoría estática completa.

## Historial heredado del corte 3365

# SCAVIUM Faucet — Implementación 26 — PROMPT MAESTRO — corte 3365

Continuar desde base aplicada 3227 y ZIP acumulativo 3228–3365 (no aplicar aún). Siguiente iteración 3366. Conservar código y documentación previos, iterar de manera real y validar antes de entregar. Actualizar auditoría estática append-only y tres documentos de continuidad distintos, con corte vigente.

Entorno Go 1.23.2 y dependencias offline del proyecto: `GOMODCACHE=/mnt/data/work3228/gomodcache GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off`; ZIP compartido `scavium-go123-dependencies-impl26-v2.zip` (166 módulos). No inventar suites E2E ni progreso. Histórico 82% implementado/18% pendiente; X.5 sin verificación; E2E 0/46.

Consultar HANDOFF_Corte3365 y PROXIMA_TAREA_Corte3365, además de auditoría histórica.

## Historial heredado del corte 3363

# SCAVIUM Faucet — Implementación 26 — PROMPT MAESTRO — corte 3363

Continuar desde base aplicada 3227 y ZIP acumulativo 3228–3363 (no aplicar aún). Siguiente iteración 3364. Conservar código y documentación previos, iterar de manera real y validar antes de entregar. Actualizar auditoría estática append-only y tres documentos de continuidad distintos, con corte vigente.

Entorno Go 1.23.2 y dependencias offline del proyecto: `GOMODCACHE=/mnt/data/work3228/gomodcache GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off`; ZIP compartido `scavium-go123-dependencies-impl26-v2.zip` (166 módulos). No inventar suites E2E ni progreso. Histórico 82% implementado/18% pendiente; X.5 sin verificación; E2E 0/46.

Consultar HANDOFF_Corte3363 y PROXIMA_TAREA_Corte3363, además de auditoría histórica.

## Historial heredado del corte 3362

# SCAVIUM Faucet — Implementación 26 — PROMPT MAESTRO — corte 3362

Continuar desde base aplicada 3227 y ZIP acumulativo 3228–3362. Iteración siguiente 3363. Mantener el contrato de incrementales acumulativos, iteraciones reales, correcciones productivas cuando se detecten defectos, pruebas focalizadas y auditoría append-only. No pedir aplicación hasta un cierre funcional general. Conservar los tres documentos de continuidad, diferenciando sus funciones y actualizando cada corte.

Entorno Go 1.23.2 y dependencias offline del proyecto: `GOMODCACHE=/mnt/data/work3228/gomodcache GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off`; archivo compartido `scavium-go123-dependencies-impl26-v2.zip` (166 módulos).

No atribuir E2E no ejecutados ni aumentar sin evidencia el avance global histórico 82% / pendiente 18%; X.5 no verificable, E2E 0/46. Consultar el HANDOFF_Corte3362 y la auditoría histórica para detalles y la PROXIMA_TAREA_Corte3362 para prioridades.

## Historial heredado del corte 3359

# SCAVIUM Faucet — Implementación 26 — PROMPT MAESTRO — corte 3359

Continuar desde base aplicada 3227 y ZIP acumulativo 3228–3359. Iteración siguiente 3360. Conservar código y auditoría, no reiniciar numeración. Realizar iteraciones reales, correcciones productivas y pruebas focalizadas; no pedir aplicar hasta cierre funcional general.

Entorno Go 1.23.2 y dependencias offline del proyecto: GOMODCACHE explícito; GOTOOLCHAIN=local, GOPROXY=off, GOSUMDB=off. Archivo compartido scavium-go123-dependencies-impl26-v2.zip (166 módulos).

No declarar E2E sin pruebas externas ni inflar el 82% global histórico / 18% pendiente. X.5 no verificado; 0/46 E2E certificados. Documentos HANDOFF y PROXIMA_TAREA tienen funciones distintas.

## Historial heredado del corte 3357

# SCAVIUM Faucet — Implementación 26 — corte 3357 — PROMPT_MAESTRO

Base aplicada 3227; acumulativo 3228–3357 sin aplicar. Global histórico 82% implementado/18% pendiente. X.5 sin porcentaje independiente verificable; 0/46 E2E certificados. Próxima iteración 3358. No solicitar aplicación todavía.

Continuar Implementación 26 desde base aplicada 3227, ZIP acumulativo 3228–3357. Mantener numeración y documentación diferenciada. Cada corte requiere código real, pruebas focalizadas, auditoría append-only, ZIP acumulativo. Priorizar inspección de PX6.1 en rutas de producción y cerrar evidencia integral PX1.3; no limitarse a corrupciones de lectura. Entorno Go 1.23.2 offline: GOMODCACHE explícito, GOTOOLCHAIN=local, GOPROXY=off, GOSUMDB=off; archivo compartido scavium-go123-dependencies-impl26-v2.zip. No inflar porcentajes.

## Continuidad documentada del corte 3354

# SCAVIUM Faucet — Implementación 26 — corte 3354 — PROMPT_MAESTRO

Base aplicada 3227; acumulativo 3228–3354 sin aplicar. Global histórico 82% implementado/18% pendiente. X.5 sin porcentaje independiente verificable; 0/46 E2E certificados. Próxima iteración 3355. No solicitar aplicación todavía.

Continuar Implementación 26 desde base aplicada 3227, ZIP acumulativo 3228–3354. Mantener numeración y documentación diferenciada. Cada corte requiere código real, pruebas focalizadas, auditoría append-only, ZIP acumulativo. Priorizar aprobación real con campaña activa y PX6.1 producción, no limitarse a corrupciones de lectura. Entorno Go 1.23.2 offline: GOMODCACHE explícito, GOTOOLCHAIN=local, GOPROXY=off, GOSUMDB=off; archivo compartido scavium-go123-dependencies-impl26-v2.zip. No inflar porcentajes.

## Continuidad documentada del corte 3352

# SCAVIUM Faucet — Implementación 26 — corte 3352 — PROMPT_MAESTRO

Base aplicada: 3227. Incremental acumulativo sin aplicar: 3228–3352. Próxima iteración: 3353. Avance histórico 82% global, 18% pendiente; X.5 no verificable; 0/46 E2E certificados. No solicitar aplicación todavía.

Continuar Implementación 26 sin reiniciar numeración. Trabajar desde ZIP 3228–3352 y base aplicada 3227. Iterar código, pruebas, correcciones, auditoría y packaging acumulativo. Priorizar cierres funcionales reales PX6.1 y PX1.3; distinguir pruebas sintéticas de flujo real. Preservar auditoría y generar documentos distintos y progresivos por corte. Entorno Go 1.23.2 offline: GOMODCACHE explícito, GOTOOLCHAIN=local, GOPROXY=off, GOSUMDB=off; dependencia compartida scavium-go123-dependencies-impl26-v2.zip. No inflar porcentajes.

## Continuidad del corte 3350 (conservada)

# SCAVIUM Faucet — Implementación 26 — corte 3350 (PROMPT_MAESTRO)

**Base aplicada:** 3227. **Incremental acumulativo NO aplicado:** 3228–3350.
**Última implementación de código:** 3349. **3350:** reparación documental de continuidad; no constituye nueva funcionalidad.
**Estado histórico sin recálculo:** 82% global, 18% pendiente; X.5 sin porcentaje independiente verificable; 0/46 contratos E2E certificados.
**Pruebas integrales y E2E externos:** pendientes. **No aplicar todavía.**

## Instrucciones maestras vigentes

Continuar **SCAVIUM Faucet, PhaseX, Implementación 26**, sin reiniciar numeración. Base aplicada 3227; acumulativo 3228–3350 aún no aplicado. La próxima iteración de código es **3351**.

Trabajar directamente sobre el incremental acumulativo más reciente. Realizar varias iteraciones reales (código, pruebas focalizadas, correcciones, auditoría) antes de entregar; priorizar cierres funcionales completos PX6.1 y PX1.3. No presentar nuevas pruebas aisladas como certificación integral. Mantener el ZIP acumulativo con solo archivos nuevos/intervenidos respecto de 3227, y verificar su integridad y ausencia de duplicados.

Preservar íntegramente `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md` y agregar entradas sin truncar. Cada nuevo corte debe producir tres documentos **distintos**, con título, base, corte y próxima iteración correctos: PROMPT_MAESTRO (reglas/contexto), HANDOFF (estado/evidencia) y PROXIMA_TAREA (plan/criterios de aceptación). No copiar el mismo documento para las tres funciones.

Entorno Go: go1.23.2, dependencias offline `scavium-go123-dependencies-impl26-v2.zip`; usar `GOMODCACHE` explícito, `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOSUMDB=off`. Suites integrales reservadas para validación posterior del usuario. Reportar hitos y porcentajes sin inflarlos; histórico 82%/18%, X.5 no verificable, E2E 0/46. No solicitar aplicación hasta hito general.

## Historial de cortes anteriores (conservado literalmente)

# SCAVIUM Faucet — Implementación 26 — corte 3267 (PROMPT_MAESTRO)

**Base aplicada:** 3227. **Acumulativo NO aplicado:** 3228–3267. No solicitar aplicación hasta hito funcional general.


## Impl26 — Corte 3267 (iteraciones 3264–3267; base aplicada 3227)
- **3264:** nueva regresión `TestBroadcast3264ExpiredFenceDuringRPC` en `broadcast_fenced_expiry_iter3264_test.go`: expirar la autoridad SQLite durante `TransactionReceipt` y `HeaderByNumber`, impedir ACK, conservar journal pendiente y no retransmitir.
- **3265:** rechazar renovación del token vencido; reabrir SQLite, rechazar la generación caducada y permitir recuperación confirmada bajo una nueva autoridad.
- **3266:** pruebas focalizadas `TestBroadcast(3264|3259|3256|3253)` `-count=3` PASS y `TestBroadcast3264` `-race -count=2` PASS, con Go 1.23.2 y dependencias offline. No se ejecutaron suites integrales.
- **3267:** auditoría append-only, continuidad y empaquetado acumulativo. Este corte incorpora pruebas y documentación, no modifica código de producción.
- **Limitación:** RPC simulado; no certifica PX6.1 integral, EVM real, PX1.1/PX1.2, PX1.3, 46 E2E ni suites generales.
- **Estado:** estimación histórica global 82% implementado/18% pendiente, X.5 sin porcentaje independiente verificable, E2E 0/46. No solicitar aplicación todavía; siguiente 3268: avanzar integración multiproceso y aceptación PX6.1.

## Contexto previo preservado (corte 3263)

# SCAVIUM Faucet — Implementación 26 — corte 3243 (PROMPT_MAESTRO)

**Base aplicada:** 3227. **Incremental acumulativo NO aplicado:** 3228–3243. El ZIP sustituye al 3228–3238; no aplicar todavía.

**Hitos 3239–3243:** integración real de caída física del emisor dentro de RPC, seis sucesores, trigger adverso durante liberación, rollback durable visible desde otra conexión, no rebroadcast ni confirmación prematura, reintento seguro, liberación única y confirmación durable única. Producción sin cambios adicionales respecto de 3238; nuevas pruebas en `sender_crash_successors_iter947_test.go`. Pruebas focalizadas normales -count=3 PASS, -race -count=2 PASS, go vet SQLite PASS. No se ejecutaron suites integrales.

**Próxima iteración 3244:** ampliar aceptación integrada RPC ambiguo→journal→ACK→reinicio→reconciliación y PX6.1; priorizar código funcional si se detectan brechas. Mantener delta acumulativo desde 3227 hasta cierre general; pruebas integrales SQLite/general serán ejecutadas por usuario cuando se solicite aplicar.

**Pendientes:** PX6.1 aceptación integral, PX1.3 snapshots históricos auténticos, PX1.1/PX1.2 evidencia semántica, finality/reorg EVM real, SQLite y general integral normal/race, 46 contratos E2E. Global histórico 82%/18% (sin recalibrar); X.5 sin % verificable; 0/46 E2E certificados.

## Contexto previo preservado (corte 3238)

# SCAVIUM Faucet — Implementacion 26 — corte 3178

**Base aplicada:** 3020. **Incremental acumulativo NO aplicado:** 3021-3178; reemplaza el acumulativo no aplicado 3021-3175. No solicitar aplicar hasta cierre funcional amplio.

## Iteraciones reales 3176-3178
- 3176: correccion funcional en `worker.go`: el timestamp de creacion de una transaccion enviada no puede ser anterior a la fecha durable `NextAttemptAt` del reclamo. Un resultado contradictorio bloquea ACK y preserva `sending` para reconciliacion, sin Fail ni reencolado. Se mantiene compatibilidad con fechas historicas ausentes.
- 3177: pruebas de frontera de un nanosegundo y equivalencia entre zonas horarias, mediante `worker_sender_retry_causality_iter3176_test.go`. `go test -count=1 -timeout=120s` de worker+chain PASS; `go test -race -count=2 -timeout=180s` de worker+chain PASS; `go vet` worker+chain PASS. Go 1.23.2, dependencias offline.
- 3178: auditoria, documentos de continuidad por corte y empaquetado acumulativo con verificacion CRC y comparacion byte a byte.

## Alcance y pendientes
El control causal posterior al envio esta verificado en los casos probados. No se certifico reconciliacion EVM real, PX6.1 integral ni SQLite integral.
PX6.1 aceptacion integral; PX1.3 snapshots historicos autenticos; PX1.1/PX1.2 evidencia semantica; EVM finality/reorg real; SQLite integral normal/race en entorno usuario; E2E 0/46 certificados. Proxima iteracion 3179: priorizar cierre de reconciliacion/ACK y PX6.1 con integracion, no solamente controles aislados.

**Avance global historico:** 82% implementado, 18% pendiente (sin recalibracion integral). **X.5:** sin porcentaje independiente verificable.

## Entorno Go 1.23.2 y dependencias offline del proyecto
`scavium-go123-dependencies-impl26-v2.zip` contiene 166 modulos; configurar `GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOMODCACHE=<cache extraido>`. Las pruebas SQLite integrales quedan para el usuario al cierre acordado.

---

## Contexto previo completo del corte 3175

# SCAVIUM Faucet — Implementacion 26 — corte 3175

**Base aplicada:** 3020. **Incremental acumulativo NO aplicado:** 3021-3175; reemplaza el acumulativo no aplicado 3021-3172. No solicitar aplicar hasta cierre funcional amplio.

## Iteraciones reales 3173-3175
- 3173: correccion funcional `worker.go`: los IDs durables que contienen UTF-8 invalido o separadores Unicode de linea/parrafo U+2028/U+2029 no autorizan Send ni liberacion automatica. Unicode valido sigue permitido. `worker_identity_separators_iter3173_test.go` comprueba los cuatro casos y la proteccion de reservas en lotes mixtos.
- 3174: `go test -count=1 -timeout=120s ./cmd/scavium-faucet/internal/worker ./cmd/scavium-faucet/internal/chain` PASS; `go test -race -count=2 -timeout=180s` en ambos paquetes PASS; `go vet` ambos paquetes PASS, Go 1.23.2 y dependencias offline.
- 3175: auditoria, documentos de continuidad por corte y ZIP acumulativo con verificacion CRC y comparacion byte a byte. Esta entrega NO cierra PX6.1 ni reconciliacion EVM completa; la correccion es puntual.

## Pendientes y siguiente tarea
PX6.1 aceptacion integral; PX1.3 snapshots historicos autenticos; PX1.1/PX1.2 evidencia semantica; EVM finality/reorg real; SQLite integral normal/race en entorno usuario; E2E 0/46 certificados. Proxima iteracion 3176: concentrarse en reconciliacion/ACK y PX6.1 con pruebas integradas y cierre funcional amplio, no continuar exclusivamente con validaciones de identidad.

**Avance global historico:** 82% implementado, 18% pendiente (sin recalibracion integral). **X.5:** sin porcentaje independiente verificable.

## Entorno Go 1.23.2 y dependencias offline del proyecto
`scavium-go123-dependencies-impl26-v2.zip` contiene 166 modulos; configurar `GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOMODCACHE=<cache extraido>`. Las pruebas SQLite integrales quedan para el usuario al cierre acordado.

---

## Contexto previo completo del corte 3172

# SCAVIUM Faucet — Implementacion 26 — corte 3169

**Base aplicada:** 3020. **Incremental acumulativo NO aplicado:** 3021-3169. No solicitar aplicar antes de cierre general.

## Iteraciones 3166-3169
- 3166: produccion worker.go: ERC20 con TokenType ausente pero contrato/TokenID/simbolo explicitos no puede tratar TokenDecimals=0 como metadata omitida. La precision debe coincidir antes de ACK. Hash-only legado sigue compatible.
- 3167: regresiones de precision 0/6, metadata parcial y reclamo nativo; suites worker y chain con -race -count=2 PASS; go vet PASS.
- 3168: documentacion de alcance y riesgos: esta correccion no certifica reconciliacion EVM ni contratos E2E.
- 3169: empaquetado acumulativo, auditoria y continuidad por corte.

## Pendientes
PX6.1 aceptacion integral; PX1.3 snapshots historicos autenticos; PX1.1/PX1.2 evidencia semantica; EVM finality/reorg real; SQLite integral normal/race en entorno usuario; E2E 0/46 certificados. Proxima iteracion 3170: reconciliacion/ACK y PX6.1, ampliar pruebas integradas y cierre funcional.

**Avance global historico:** 82% implementado, 18% pendiente (no recalibrado). **X.5:** sin porcentaje independiente verificable.

## Entorno Go 1.23.2 y dependencias offline del proyecto
`scavium-go123-dependencies-impl26-v2.zip` contiene 166 modulos. `GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOMODCACHE=<cache extraido>`. No ejecutar SQLite integral en este entorno; el usuario la ejecutara al cierre acordado.

---

## Contexto previo completo del corte 3165

# Corte vigente 3165 — SCAVIUM Faucet, Implementacion 26

**Base aplicada 3020; incremental acumulativo 3021-3165 NO aplicado. NO solicitar aplicar hasta cierre general.**

## Iteraciones reales 3162-3165
- 3162: correccion de produccion `worker.go`: cuando `Transaction.TokenType` identifica explicitamente ERC20, `TokenDecimals=0` es un valor presente y debe coincidir con la reserva. Antes se interpretaba siempre como campo omitido y podia autorizar ACK contradictorio. Los adaptadores hash-only historicos permanecen compatibles.
- 3163: regresion integrada de cero incompatible, coincidencia, discrepancia no-cero y hash-only; worker+chain normal PASS.
- 3164: worker+chain `go test -race -count=3 -timeout=150s` PASS; `go vet` PASS con Go 1.23.2 y modulos offline.
- 3165: auditoria historica y empaquetado acumulativo con verificacion CRC y byte a byte.

## Estado, pendientes y proxima tarea
Global historico 82% implementado, 18% pendiente, no recalibrado. X.5: porcentaje independiente no verificable. Pendientes: PX6.1 aceptacion integral; PX1.3 snapshots historicos autenticos; PX1.1/PX1.2 evidencia semantica; EVM finality/reorg real; SQLite integral normal/race en entorno usuario cuando se acuerde aplicar; E2E 0/46 certificados. Proximo 3166: profundizar contratos funcionales de reconciliacion/ACK y aceptacion PX6.1, no limitarse a validadores aislados.

## Entorno Go 1.23.2 y dependencias offline del proyecto
ZIP compartido `scavium-go123-dependencies-impl26-v2.zip`, 166 modulos. `GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOMODCACHE=<cache extraido>`. Conservar historia, decisiones, y tres documentos por corte.

---

## Historia anterior preservada

# Estado vigente — corte 3161 (Implementación 26)

**Base aplicada 3020; ZIP acumulativo 3021–3161 todavía NO aplicado. No solicitar aplicación antes del cierre funcional general.**

## Iteraciones verificadas 3159–3161

- 3159: nuevo `scripts/verify-impl26-iter3159-worker-chain-acceptance.sh`: prueba normal conjunta `worker`+`chain`, race `-count=2` y `go vet`, ejecutados offline con Go 1.23.2: PASS.
- 3160: `bash -n` PASS; prueba negativa sin `GOMODCACHE` PASS. El verificador requiere caché offline explícita.
- 3161: continuidad y auditoría acumulativas, sin afirmar aceptación integral. No hubo modificaciones de lógica de producción en este corte.

## Pendientes prioritarios

PX6.1 aceptación integral, PX1.3 snapshots históricos auténticos, PX1.1/PX1.2 evidencia semántica, EVM finality/reorg con nodo real autorizado, SQLite integral normal/race en entorno del usuario y 46 contratos E2E todavía sin certificación. Avance global **82% implementado / 18% pendiente** es estimación histórica no recalibrada. X.5: sin porcentaje independiente verificado.

## Entorno Go 1.23.2 y dependencias offline del proyecto

Archivo compartido `scavium-go123-dependencies-impl26-v2.zip` (166 módulos). `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOSUMDB=off`, `GOMODCACHE` apuntando al cache offline. No confundir tests HTTP controlados con cadena EVM real.

---

## Archivo histórico conservado del corte 3158

# Corte vigente 3158 — Implementacion 26 (SCAVIUM Faucet)

**Base aplicada: 3020. Incremental acumulativo NO aplicado: 3021–3158. NO APLICAR todavia.**

## Hitos 3155–3158

- **3155:** cambio de produccion en `cmd/scavium-faucet/internal/worker/worker.go`: antes del ACK, rechazar evidencia de transaccion creada antes de `claim.UpdatedAt` (ultima actualizacion durable de la reserva), aunque sea posterior a `claim.CreatedAt`. Conservar `sending` para reconciliacion; nunca Fail/requeue despues de Send.
- **3156:** regresion integrada de zonas horarias equivalentes y limites de nanosegundo; igualdad y posterioridad autorizan ACK; anterioridad lo impide.
- **3157:** suite worker normal PASS, `-race -count=3` PASS y `go vet` PASS con Go offline.
- **3158:** auditoria historica y ZIP acumulativo verificado.

## Estado y proxima tarea

Pendientes: PX6.1 aceptacion integral; PX1.3 snapshots historicos autenticos; PX1.1/PX1.2 evidencia semantica; EVM finality/reorg real; SQLite integral normal/race en entorno del usuario al autorizar aplicar; contratos E2E 0/46 certificados. **Avance global historico 82% / pendiente 18%**, sin recalibracion integral. **X.5:** porcentaje independiente no verificado.

Proximo hito **3159**: avanzar en reconciliacion/ACK de extremo a extremo y evidencia de aceptacion PX6.1; evitar reducir la implementacion a controles aislados. Conservar el ZIP acumulativo 3021–N y no pedir aplicacion hasta cierre general.

## Entorno Go 1.23.2 y dependencias offline del proyecto

Archivo compartido `scavium-go123-dependencies-impl26-v2.zip`, 166 modulos. Usar `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOSUMDB=off` y `GOMODCACHE` del cache offline. No confundir corte 3158 con base aplicada 3020.

---

## Historial previo preservado

# Estado vigente — corte 3015 (Implementación 26)

Base aplicada 2822. Incremental acumulativo pendiente 2823–3015: NO APLICAR todavía.

Hitos 3013: cursor de auditoría huérfano rechazado sin modificar checkpoint. 3014: script de aceptación reproducible `scripts/verify-impl26-iter3014-acceptance.sh` (5/5 PASS offline). 3015: checkpoint borrado luego de haber sido válido, rechazado.

Pendientes: PX1.3 snapshots históricos, PX6.1 aceptación integral, 46 contratos E2E (0 certificados), suite SQLite completa, finality/reorg con nodo EVM real. Estimación histórica 82%/18% no recalculada. Mantener ZIP acumulativo y auditoría estática actualizada.

---

# Estado vigente — corte 3012

# Implementación 26 — corte 3012

Base aplicada: 2822. Incremental acumulativo sin aplicar: 2823–3012.

Iter3010–3011: encabezados RPC con altura ausente o contradictoria se consideran `rpc_unavailable`, nunca evidencia suficiente de reorganización. Iter3012: encabezado coherente de bloque competidor conserva detección `orphaned_receipt` y alerta persistente. Tres repeticiones focalizadas PASS; `go vet` SQLite PASS.

No se ejecutó suite SQLite completa ni blockchain EVM real; no hay certificaciones formales E2E nuevas. Estimación histórica 82% implementado / 18% pendiente; 0/46 E2E certificados.

Pendientes: finality/reorg con nodo EVM autorizado, PX1.3 snapshots históricos, PX6.1 aceptación integral, 46 contratos, suite SQLite/global y crash en commit. Mantener auditoría append-only y ZIP diferencial acumulativo. No pedir aplicación hasta cierre general.

Entorno Go 1.23.2 y dependencias offline del proyecto: `scavium-go123-dependencies-impl26-v2.zip` (166 módulos); `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOSUMDB=off`, `GOMODCACHE` offline. No efectuar blockchain real, Wallet o movimientos de fondos sin autorización.

---

# Historial y contrato conservados del corte 3009

# ESTADO VIGENTE — CORTE 3009

Base aplicada: 2822. Diferencial acumulativo **2823–3009** pendiente de aplicación; no aplicar todavía. Hitos 3007–3009: respuestas RPC con hashes ausentes o status inválido se tratan como incertidumbre, no como reorg. Tests focalizados x3 PASS, suites chain/worker PASS, go vet SQLite/chain/worker PASS. Suite SQLite integral y nodo EVM externo no certificados.

Pendientes: finality/reorg con nodo EVM real, PX1.3 snapshots históricos, PX6.1 aceptación integral y 46 contratos E2E sin certificar. Porcentaje 82% implementado/18% pendiente es estimación histórica sin recalibrar. Conservar entorno Go 1.23.2 offline y ZIP compartido de 166 módulos. Próxima tarea: aceptación por contratos y nodo controlado; no sustituir por pruebas unitarias aisladas.

---

# ACTUALIZACION VIGENTE — CORTE 3006

Base aplicada: 2822. Diferencial acumulativo pendiente: 2823–3006. No aplicar todavía.
Hitos 3005–3006: manejo seguro de recibos HTTP JSON-RPC incompletos o con alturas imposibles; pruebas focalizadas PASS x3 y go vet SQLite PASS. Suite SQLite completa no certificada.
Pendientes: nodo EVM real, PX1.3 snapshots históricos, PX6.1 aceptación integral, 46 contratos E2E sin certificar. Estimación histórica 82% implementado, 18% pendiente (no recalculada).
Próximo bloque: certificación con nodo EVM controlado, reconciliación completa, aceptación y auditoría integral. Entorno offline Go 1.23.2 y ZIP de 166 módulos.

---

# ESTADO VIGENTE CORTE 2992 — PROMPT_MAESTRO

Base aplicada **2822**; ZIP acumulativo pendiente **2823–2992**. **No aplicar todavía**. Código nuevo: corrección compatibilidad nativa y pruebas 2989–2992. Mantener tres documentos conjuntamente.

## Corte 2989–2992 — compatibilidad nativa comprobada

- **2989:** prueba de producción sobre SQLite: la reserva nativa histórica conserva `token_id=native`, `token_type=native`, `token_decimals=18`. El worker/sender anterior rechazaba esa representación.
- **2990:** el worker acepta solamente las dos identidades nativas conocidas (`""/0` y `native/18`), sin aceptar mezclas ni IDs arbitrarios.
- **2991:** el sender aplica la misma validación para invocaciones directas.
- **2992:** el worker real ejecuta reserva SQLite → firma → journal → RPC HTTP controlado → ACK durable con `native/18`; tres repeticiones PASS.
- `go test` suites completas `chain` y `worker` PASS; `go vet` `chain`, `worker` y `store/sqlite` PASS. Suite SQLite completa no ejecutada.
- Se preserva base aplicada **2822** y diferencial acumulativo **2823–2992**, todavía NO APLICAR.
- 82% / 18% sigue siendo estimación histórica, 0/46 E2E certificados.

---

# SCAVIUM Faucet — Prompt maestro autocontenido — corte 2988

**Instrucción para un nuevo chat:** continuar la Implementación 26 a partir de la base aplicada 2822 y del ZIP diferencial acumulativo 2823–2988, respetando el historial completo. Trabajar sobre el código real, ejecutar herramientas y pruebas cuando sea posible, iterar varias veces antes de entregar y no solicitar aplicación prematura. No declarar pruebas que no se hayan ejecutado.

**ARCHIVO HISTÓRICO DEL CORTE 2988 — NO ES EL ESTADO ACTUAL**

- Proyecto: SCAVIUM Faucet, repositorio `scavium-netgen`, PhaseX, **Implementación 26**.
- Última base **aplicada y validada por el usuario: 2822**. Todos los archivos desde 2823 son un diferencial acumulativo **NO APLICADO**.
- Último código implementado y probado: **2987**. Este corte 2988 restaura la continuidad documental; no declara nueva modificación de producción ni nuevas pruebas Go.
- ZIP diferencial acumulativo: `scavium-netgen-phaseX.impl26.iter2823-2988.zip`; conservar todos los cambios 2823–2987.
- Estimación histórica: **82% implementado, 18% pendiente**, sin recalibración formal. **0/46 contratos E2E certificados**.
- No pedir al usuario que aplique el ZIP hasta lograr un cierre funcional más amplio. No confundir RPC HTTP simulado con nodo EVM real.
- El historial debajo de la sección 'Archivo histórico' puede contener referencias antiguas a base 2611 o cortes 2778: son hechos de cortes pasados, NO estado actual.

**Entorno Go 1.23.2 y dependencias offline del proyecto**

- Go `1.23.2` Linux amd64; `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOSUMDB=off`.
- Cache local disponible en este entorno: `GOMODCACHE=/mnt/data/impl2823cache` (la ruta puede cambiar en el próximo chat).
- Archivo compartido: `scavium-go123-dependencies-impl26-v2.zip`, 166 módulos offline.
- El proyecto en la máquina del usuario puede utilizar Go 1.24.13; no alterar el contrato de compatibilidad sin validación.

**Reglas de entrega y ejecución**

- Iterar de verdad sobre código y pruebas, corregir regresiones, actualizar auditoría append-only `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md`.
- Entregar ZIP incremental **acumulativo** solo con archivos intervenidos desde la base aplicada 2822; nunca sustituirlo por un ZIP integral.
- Actualizar **tres documentos** en cada corte: `PROMPT_MAESTRO`, `HANDOFF` y `PROXIMA_TAREA`. El documento `impl26-iterXXXX-continuity.md` es auxiliar, no reemplaza ninguno.
- Declarar pruebas efectivamente ejecutadas, porcentajes estimativos, hitos cerrados, pendientes y momento en que se debe aplicar.

## Evolución comprobada desde 2823 hasta 2987 (síntesis)

- 2937–2963: auditoría de confirmaciones canónicas, alertas persistentes, paginación, leases multiproceso, salud y endpoints administrativos, validación de prueba canónica.
- 2964–2976: vencimiento de lease, identidad de alertas, revalidación entre pagos, cancelación RPC y controles de cursor ante corrupción.
- 2977–2979: `ethclient` con HTTP JSON-RPC controlado; reorg simulado, alerta, resolución y recuperación de caída RPC.
- 2980–2982: firma → journal → RPC; corrección de producción que valida el hash devuelto por `eth_sendRawTransaction` y rechaza `null` o hash contradictorio.
- 2983–2985: journal SQLite persistente, respuestas ambiguas, reapertura y bloqueo de retransmisión.
- 2986–2987: worker real → reserva SQLite → firma → journal → HTTP JSON-RPC → ACK persistente; tres escenarios (aceptado, ambiguo, hash contradictorio), reapertura de SQLite.
- 2988: reconstrucción y actualización del trío documental. **No es un hito de código ni de certificación E2E.**

## Evidencia y limitaciones

- En el corte 2987 se reportaron PASS x3 de pruebas focalizadas, suites `worker` y `chain`, `go vet` SQLite/worker/chain e integridad ZIP. Son evidencias de ese corte, no se reejecutan ni se amplían aquí.
- Las pruebas HTTP JSON-RPC usan un servidor controlado. No se certificó una blockchain externa ni la suite SQLite completa.
- La ruta de integración de 2986–2987 usa una reserva nativa explícita (`token_id=''`, `token_decimals=0`); queda pendiente revisar la compatibilidad de valores predeterminados `native`/`18` sin relajar validaciones.
- No hay evidencia de certificación formal PX1.3, PX6.1 ni 46 contratos E2E.

## Objetivo de continuidad

Cerrar funcionalmente el circuito RPC → journal SQLite → reconciliación → ACK del worker, con fail-closed, reinicios, ambigüedad de respuestas, finality/reorg; después resolver reservas históricas y contratos de aceptación. Conservar la arquitectura y seguridad existentes.

---

# Archivo histórico heredado — no confundir con estado vigente

# Corte 2778 — SCAVIUM Faucet Implementación 26

**Base aplicada por el usuario:** 2611. **Incremental acumulativo NO aplicado:** 2778. No pedir aplicación todavía.

## Hitos implementados 2776–2778
- **2776 (producción):** el arranque del worker exige evidencia local de journal firmado, pendiente, asociado a un reclamo `sending` y criptográficamente verificado ANTES de llamar al RPC de blockchain. Una barrera sintácticamente válida pero huérfana se conserva y bloquea el arranque.
- **2777 (producción):** la inspección de recuperación expone `JournalChainID` únicamente si el journal firmado supera la verificación criptográfica. El arranque exige coincidencia entre ese chain ID y la configuración antes de consultar RPC. Prueba con transacción Ethereum firmada y barrera persistente.
- **2778 (regresión):** bytes firmados corruptos bloquean el arranque antes de RPC; la barrera se conserva. Ajustada la expectativa de una prueba histórica de barrera huérfana para el nuevo contrato.

## Pruebas efectivamente ejecutadas
Go 1.23.2, GOMODCACHE=/mnt/data/impl2734cache, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local.
`go test ./cmd/scavium-faucet/internal/app ./cmd/scavium-faucet/internal/store/sqlite -run 'Test(Startup277[0-8]|Broadcast(2701|2702|2770|2767|2768))' -count=3 -timeout 180s`: PASS ambos paquetes.
`go vet ./cmd/scavium-faucet/internal/app ./cmd/scavium-faucet/internal/store/sqlite`: PASS.
No se ejecutaron suites generales ni certificación con blockchain real.

## Pendientes
- Reinicio integral del servicio worker con RPC blockchain real, caída durante transmisión y pérdida de respuesta, idempotencia y ausencia de rebroadcast.
- ACK externo integral; finality/reorg; reservas históricas v0; PX1.1, PX1.2, PX1.3, PX6.1; 46 E2E sin certificar.
- Avance histórico orientativo 82% implementado / 18% pendiente. Certificación E2E 0/46. No declarar cierre general.

---

# Corte actual 2739 — continuidad sobre base aplicada 2611

# SCAVIUM Faucet Implementación 26 — Handoff iteraciones 2738–2739

Base aplicada por usuario: 2611. Corte incremental acumulativo: 2739. No aplicar todavía.

## Cambios de producción
- 2738: `InspectBroadcastChainEvidence2703` conserva el hash y la altura de inclusión canónica de la primera inspección. `ReleaseVerifiedBroadcastBarrier2705` exige que la segunda inspección de recibo coincida en ambos campos antes de borrar `broadcast_inflight`. Una transacción que se mueva entre bloques por reorg no autoriza liberar la barrera en esa ventana.
- 2739: prueba `TestBroadcast2738ChangedCanonicalInclusionRetainsBarrier` con lector de cadena que responde encabezados canónicos para ambas inclusiones diferentes. Se verifica rechazo con marcador intacto y liberación posterior cuando la evidencia se estabiliza.

## Validaciones reales
- Go 1.23.2; GOMODCACHE=/mnt/data/impl2734cache; GOPROXY=off; GOSUMDB=off; GOTOOLCHAIN=local.
- `go test ./cmd/scavium-faucet/internal/store/sqlite -run 'TestBroadcast(2738|2736|2737|2712|2718|2720|2732)' -count=4 -timeout 120s` PASS.
- `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS.
- No se ejecutaron suites generales ni blockchain real.

## Próxima tarea y pendientes
1. Certificar ACK externo e idempotencia integral con reinicio y pérdida de respuesta, sin retransmisión.
2. Recuperación y no-rebroadcast con RPC blockchain real; finality/reorg integral.
3. Reservas históricas v0; PX1.1, PX1.2, PX1.3 y PX6.1.
4. Certificación E2E: 0/46.

Porcentaje histórico orientativo: 82% implementado, 18% pendiente. No se incrementa sin certificación funcional amplia. Mantener auditoría histórica append-only y ZIP diferencial acumulativo sobre 2611.

---

## Historial y contexto heredado del corte 2737

# Corte 2729 — actualización acumulativa de implementación 26

Base aplicada por usuario: 2611. Incremental acumulativo generado: 2729 (NO APLICADO). Los cortes 2728–2729 refuerzan `EndSignedBroadcast` con verificación exacta de tipo SQLite (`typeof`) y contenido de `broadcast_inflight` antes de eliminarlo, dentro de la misma transacción de escritura. Dos alteraciones BLOB/TEXT independientes (claim_id, tx_hash) son rechazadas; se conserva el marcador y la recuperación exige evidencia verificable. Pruebas focalizadas PASS x4; `go vet` SQLite PASS. No se ejecutaron pruebas blockchain reales ni suites generales. No se declara ACK externo certificado. Pendiente: ACK externo integral, finality/reorg, reservas históricas v0, PX1.1/PX1.2/PX1.3/PX6.1 y 46 certificaciones E2E. Avance histórico estimado 82%, pendiente 18%. Próxima tarea: cerrar contrato de ACK externo e idempotencia sin retransmisión. Mantener el historial a continuación.

---

# SCAVIUM Faucet Impl26 — corte 2649 (acumulativo 2405–2649)

Base: ZIP acumulativo 2405–2646 proporcionado en esta conversación. No aplicado por el usuario.

## Iteraciones efectivas
- 2647: guard de producción para reservas post-envío/terminales (`sent`, `confirmed`, `failed`, `rejected`) antes de Send; fail-closed sin ACK ni Fail.
- 2648: la cancelación tras Dequeue también preserva dichas reservas para reconciliación, sin ReleaseUnsentClaim.
- 2649: compatibilidad probada para estados activos `queued` y `sending`; centralización del guard de estado.

## Evidencia local
- Go 1.23.2, GOTOOLCHAIN=local, GOPROXY=off, GOSUMDB=off, GOMODCACHE=/mnt/data/cache2612.
- `go test ./cmd/scavium-faucet/internal/worker -run 'TestWorker264[789]|TestWorker263[678]' -count=3 -timeout 60s`: PASS.
- `go vet ./cmd/scavium-faucet/internal/worker`: PASS.
- No se ejecutaron suites generales ni blockchain/wallet reales.

## Pendientes / próxima tarea
1. Circuito RPC → journal → ACK multiproceso con fencing durable y crash recovery integrado; no se certificó en este corte.
2. Política integral de reservas históricas v0; finality/reorg.
3. PX1.1/PX1.2/PX1.3/PX6.1; certificación formal de 46 contratos (0/46).
4. Suites generales exclusivamente en entorno del usuario al aplicar incremental.

Avance histórico orientativo: 82% implementado / 18% pendiente. Sin aumento por esta ronda.
No aplicar todavía: continuar acumulando hasta cierre funcional más amplio.


## Actualizacion de continuidad — corte 2651
# SCAVIUM Faucet — Implementacion 26, iteraciones 2650-2651

Base: ZIP acumulativo 2405-2649. Entrega: acumulativo 2405-2651.

## Hito 2650 — estados de reserva autorizados
Se cambio el worker para que solo `queued` y `sending` habiliten Send. `received`, `validated`, `paused`, estados desconocidos y vacios son inconsistentes con una reserva activa; se retienen para reconciliacion. La cancelacion despues de Dequeue aplica el mismo criterio.

## Hito 2651 — proteccion de snapshots malformados
La inspeccion de todo el lote protege cualquier identidad con al menos un snapshot de estado incompatible antes de liberar reservas. Las reservas independientes, activas y sin evidencia se pueden liberar. Esto evita liberar un ID por el primer snapshot activo cuando uno posterior contradice su lifecycle.

## Validacion local focalizada
- Go 1.23.2; GOMODCACHE offline, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local.
- TestWorker2650/2651 y 2647-2649: PASS, 2 repeticiones.
- Regresiones seleccionadas 2636-2651: PASS, 3 repeticiones.
- go vet paquete worker: PASS.
- No se ejecutaron suites generales, blockchain, wallet ni fondos.

## Limitaciones / pendientes
No se cierra RPC -> journal -> ACK multiproceso ni fencing durable; siguen pendientes version 0 historica, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1 y 46 contratos E2E. Avance historico sin recalibrar: 82% implementado / 18% pendiente, 0/46 certificados. No aplicar aun el incremental; las pruebas generales quedan para el entorno local del usuario al acordar aplicacion.

## Proxima tarea
Priorizar pruebas integradas de recuperacion multiproceso con SQLite real y crash entre journal/ACK (solo focalizadas en este entorno), identificar fallas de produccion y corregirlas; no sumar validaciones aisladas como sustituto de cierre funcional.


# Implementacion 26 PhaseX — corte 2653 (incremental acumulativo 2405–2653)

## Base y alcance
Base: ZIP acumulativo 2405–2651 recibido. Iteraciones internas reales: 2652, 2653 y una pasada de regresion de compatibilidad. No se aplico en el entorno del usuario.

## Hito 2652 — cambio de produccion
La limpieza de respuestas de reserva malformadas ya no libera identidades con datos economicos invalidos (destinatario nulo, importe nulo/negativo/fuera de uint256, token no soportado, ERC20 sin contrato o decimals invalidos). La ausencia de evidencia de transaccion en un snapshot corrupto no prueba que sea seguro reciclarlo. Se mantiene la liberacion de identidades independientes validas. Se agrego `validUnsentReservation2652` y pruebas focalizadas.

## Hito 2653 — cancelacion y compatibilidad
La ruta de cancelacion posterior a Dequeue tampoco libera reservas economicamente ambiguas. Se actualizo la prueba historica de cancelacion de una reserva malformada, que ahora espera fail-closed. Se conservaron mensajes de diagnostico para identidad vacia y evidencia de transaccion, despues de detectar regresiones focalizadas y corregirlas.

## Evidencia ejecutada
- Go 1.23.2, 166 dependencias offline (GOMODCACHE=/mnt/data/cache2612, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local).
- Pruebas focalizadas nuevas y seleccionadas: PASS (3 repeticiones).
- Regresiones seleccionadas 2636–2653 y 1559/1560: PASS (3 repeticiones tras correcciones).
- go vet del paquete worker: PASS.
- No se ejecutaron suites generales, blockchain, wallet ni fondos.

## Pendientes y criterio de aplicacion
RPC -> journal -> ACK multiproceso sin cierre integral; politica version 0 historica; finality/reorg; PX1.1, PX1.2, PX1.3 y PX6.1; 0/46 contratos formalmente certificados E2E. Estimacion historica 82%/18%, no recalibrada. No aplicar todavia: continuar iterando sobre el mismo acumulativo. Pruebas generales reservadas para el entorno local del usuario.

## Proxima tarea
Construir test focalizado multiproceso SQLite real con caida entre journal y ACK, verificar fencing/recuperacion sin retransmision y corregir codigo de produccion segun resultados. No declarar el circuito cerrado por esta proteccion de worker.


---

# Actualización de continuidad — corte 2656

# Implementación 26 — iteraciones 2654–2656

Base: ZIP acumulativo 2405–2653, sin aplicación local solicitada.

## 2654 — reserva nativa con metadatos ERC20
Se endurece `validUnsentReservation2652`: una reserva nativa o de tipo vacío con dirección de contrato, decimales no cero o token ID es ambigua y no se libera automáticamente en respuestas malformadas. Regresión con seis escenarios (error del adaptador / lote malformado).

## 2655 — coherencia de validación antes de Send
La ruta normal de `processBatch` reutiliza la validación económica del cleanup. Se evita que una reserva rechazada para liberación sea aceptada para broadcast. Tres variantes adversariales.

## 2656 — cancelación posterior a reserva ambigua
La cancelación conserva el lease de una reserva nativa con metadatos ERC20, sin Send/Ack/Release. Regresión focalizada.

## Evidencia de ejecución
- Go 1.23.2, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local, GOMODCACHE=/mnt/data/cache2612.
- TestWorker2654: PASS.
- Regresiones seleccionadas 2640/2641/2652/2653/2654/2655: PASS x3.
- TestWorker2654/2655/2652/2653 -race: PASS x2.
- Regresiones seleccionadas 2647/2648/2652/2653/2654/2655/2656: PASS x3.
- go vet worker: PASS.
- Suites integrales y blockchain/wallet/fondos: NO ejecutadas, reservadas para entorno del usuario.

## Límites y próximo trabajo
No se cerró la recuperación integrada multiproceso RPC -> journal -> ACK, ni la política de reservas históricas versión 0, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1 o certificación E2E (0/46). Avance histórico estimado 82%, pendiente 18%; sin incremento atribuible a estos hitos. Próxima prioridad: diseñar y ejecutar un test focalizado real de caída entre procesos y transición durable, corregir defectos que revele y no añadir exclusivamente validaciones aisladas. No aplicar aún este ZIP; acumular hasta cierre funcional mayor.


## Continuidad del corte 2658
Ver docs/scavium-faucet/impl26-iter2657-2658-handoff.md. Base acumulativa 2405-2656, nuevo corte 2658. Cambio de produccion: identidad de reservas padded fail-closed; pruebas focalizadas PASS x3, go vet worker PASS. Sin pruebas generales. Mantener 82%/18% historico, 0/46 E2E. Proxima tarea prioritaria: circuito multiproceso RPC -> journal -> ACK con SIGKILL y recuperacion durable. No aplicar aun.


## Actualizacion corte 2660
Ver docs/scavium-faucet/impl26-iter2659-2660-handoff.md. Pruebas multiproceso SQLite 2659-2660 PASS; sin cambios de produccion ni cierre de RPC-journal-ACK real. Pendiente 18% historico, E2E 0/46. No aplicar aun.


## Actualización corte 2662

Ver `docs/scavium-faucet/impl26-iter2661-2662-handoff.md`. Base 2660; nuevo corte 2662. Tests SIGKILL simulado pre/post COMMIT, reapertura entre procesos, bloqueo de nuevo firmado y ACK durable PASS. Sin modificaciones de producción ni certificación RPC real. Próximo trabajo: sender RPC -> journal -> ACK integrado y fencing durante Send. No aplicar aún.

## Actualización acumulativa — corte 2664

Se completaron iteraciones 2663–2664 desde ZIP 2405–2662. Dos procesos OS independientes compiten por `PrepareSignedTransaction` sobre SQLite y solo uno deja journal durable; el ganador obtiene ACK y un tercer proceso verifica `sent`, perdedor `sending`, una transacción, ningún intento abierto. Pruebas focalizadas 2659–2664 PASS x3; nuevas con `-race` PASS x2; `go vet` SQLite PASS. Archivo: `cmd/scavium-faucet/internal/store/sqlite/journal_competing_process_iter2663_test.go`. Auditoría append-only actualizada. **No hubo modificación de producción**; RPC real, exclusión durable durante Send, finality/reorg, versión 0, PX1.1/1.2/1.3/6.1 y E2E 0/46 siguen pendientes. Avance estimado histórico 82%/18%. No aplicar aún. Siguiente prioridad: integración real RPC → journal → ACK con crash y sin doble difusión.


## Actualizacion corte 2666
Consultar docs/scavium-faucet/impl26-iter2665-2666-handoff.md. Ultimo corte acumulativo: 2666. Cambios de produccion en chain sender: identidad economica nativa y claim ID canonico. Tests focalizados PASS; RPC-journal-ACK multiproceso sigue pendiente. No aplicar aun.

## Corte 2667–2668 — no-op firmado y compatibilidad EIP-1559/ERC20

- Base acumulativa 2405–2666. Modificación de producción: `internal/store/sqlite/signed_attempts_iter77.go` rechaza antes de abrir la transacción SQLite una transacción firmada sin valor nativo ni calldata, incluso para reservas históricas versión 0. Evita persistir evidencia de un pago imposible y bloquear innecesariamente el journal.
- Regresiones `signed_noop_iter2667_test.go`: rechazo legacy sin efectos durables, rechazo EIP-1559 sin pago, aceptación EIP-1559 con calldata y valor nativo cero para no bloquear ERC20.
- Pruebas focalizadas `TestJournal266[78]|TestPrepareSignedTransactionRejectsInconsistentEvidence93` PASS x3, `go vet` SQLite PASS. Go 1.23.2, cache offline. Suites generales y blockchain real no ejecutadas.
- Sigue pendiente el cierre RPC → journal → ACK multiproceso con difusión real, fencing atómico de Send, SIGKILL en difusión, finality/reorg, versiones históricas y PX1.1/PX1.2/PX1.3/PX6.1. Certificación E2E 0/46; porcentaje histórico 82%/18%, sin incremento. No aplicar aún.

Próxima prioridad: integración real de sender RPC, journal, ACK, fencing durable y crash entre procesos.


## Actualización corte 2671
Consultar `impl26-iter2669-2671-handoff.md` y la auditoría estática append-only. Se añadió rechazo de destinatario nulo al journal SQLite y se corrigió fixture multiproceso. PASS pruebas focalizadas x2 y go vet. No aplicar; 82%/18%, 0/46 E2E. Próximo: integración RPC real/journal/ACK y fencing durable.


## Actualizacion corte 2673

Consultar `docs/scavium-faucet/impl26-iter2672-2673-handoff.md`. Se agrego prueba SIGKILL posterior a aceptacion RPC simulada y se corrigieron fixtures historicos 2458/2471. PASS focalizado x2, go vet PASS. No hay cambios de produccion ni RPC real. Base acumulativa 2405-2673; no aplicar aun. Proxima tarea: fencing durable y prueba RPC real controlada, version 0/finality/reorg y contratos E2E.

## Corte 2676 — actualización acumulativa

Base: 2405–2673. Iter2674 comprueba bloqueo de un segundo emisor tras SIGKILL y antes de reconciliación; iter2675 comprueba recuperación y un nuevo envío tras ACK con nonce actualizado; iter2676 corrige fixture histórico 944. Código de producción sin cambios; pruebas integradas en SQLite. Consultar `impl26-iter2674-2676-handoff.md`. Próxima prioridad: fencing durable durante RPC Send, caída entre difusión y ACK, cierre real de RPC → journal → ACK. Suites generales diferidas. Avance histórico 82% / 18%; E2E 0/46.


## Continuidad corte 2678

Ver docs/scavium-faucet/impl26-iter2677-2678-handoff.md. Iteraciones 2677–2678: segunda difusion sin ACK bloquea tercero, incluso en conexion SQLite reabierta. Focalizadas PASS x3; vet PASS. No codigo de produccion nuevo. Pendiente fencing atomico Send/RPC; 82/18 historico, 0/46 E2E.


## Actualizacion acumulativa — corte 2680
Base: 2678. Iteraciones 2679-2680: prueba de competencia entre dos EthSender con SQLite independiente; solo uno difunde RPC simulado. Tercera conexion confirma journal unico y ACK no fabricado. Detalle en docs/scavium-faucet/impl26-iter2679-2680-handoff.md. Pendientes sin cambio: fencing atomico, RPC real, finality/reorg, version 0, PX1.1/1.2/1.3/6.1 y 46 E2E. Avance historico 82%/18%. No aplicar aun.

## Actualización del corte 2681

Base aplicada por usuario: 2611. Hito 2681: test de dos emisores con conexiones SQLite independientes compitiendo por **el mismo reclamo**; exactamente una difusión RPC simulada y un journal pendiente, sin ACK implícito. Pruebas 2679/2681: `-count=3` PASS, `-race -count=2` PASS; `go vet` SQLite PASS. No se modificó producción. El cierre del fencing atómico RPC/reconciliación sigue pendiente; 82%/18% histórico, 0/46 E2E. No aplicar aún. Entregar delta acumulativo respecto de 2611.


## Corte 2682 — reglas vinculantes de continuidad

Proyecto SCAVIUM Faucet PhaseX implementación 26. Base aplicada por el usuario: **2611**. Último código funcional verificado: **2681**. Corte 2682: documentación y empaquetado únicamente. Trabajar sobre el árbol acumulativo del corte 2681 y producir siempre un **ZIP diferencial respecto de 2611** hasta que el usuario confirme aplicar un corte nuevo. Mantener tres documentos de continuidad actualizados: PROMPT_MAESTRO, HANDOFF y PROXIMA_TAREA, junto con `phasex-impl26-static-implementation-audit.md` de manera append-only. Entregar evidencia de cambios reales y pruebas focalizadas; no declarar PASS si no se ejecutó. No ejecutar suites globales ni pruebas de blockchain real hasta acordar aplicación.

### Entorno Go 1.23.2 y dependencias offline del proyecto

Dependencias compartidas: `scavium-go123-dependencies-impl26-v2.zip`, 166 módulos; usar Go 1.23.2, `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOSUMDB=off`, con `GOMODCACHE` apuntando a la caché offline extraída. No sustituir el entorno con una versión Go distinta ni afirmar pruebas no ejecutadas.

### Estado técnico y prioridades

El journal persiste la firma antes de RPC y bloquea intentos pendientes, con regresiones de procesos independientes y aceptación RPC simulada. Falta demostrar la coordinación atómica entre SendTransaction en vuelo y reconciliación, recuperación sin retransmisión ante SIGKILL y ACK durable usando RPC controlado real. Después: reservas versión 0, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1 y 46 contratos E2E. Estimación histórica 82% implementado / 18% pendiente, 0/46 E2E; no recalibrar sin evidencia.


## Corte 2684 - continuidad posterior a 2682

- Base efectivamente aplicada por el usuario: incremental 2611. El ZIP de entrega es diferencial acumulativo 2611->2684, no un repositorio completo.
- Iteracion 2683: prueba de dos EthSender con conexiones SQLite independientes mientras la llamada RPC del primero permanece bloqueada; la preparacion del segundo falla por journal no resuelto.
- Iteracion 2684: tras finalizar RPC, tercera conexion confirma bloqueo durable y ausencia de ACK implicito.
- Verificaciones focalizadas: `go test ./cmd/scavium-faucet/internal/store/sqlite -run 'TestSender(2679|2681|2683)' -count=5 -timeout 90s` PASS; `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS (Go 1.23.2 offline).
- No se modifico codigo de produccion en 2683-2684; no se ejecuto la suite general.
- Pendiente principal: fencing atomico entre RPC en curso y reconciliacion; validacion RPC real, finality/reorg, version 0, PX1.1/PX1.2/PX1.3/PX6.1, 46 contratos E2E sin certificar.
- Estimacion historica no recalibrada: 82% implementado, 18% pendiente. No indicar aplicacion aun.


## Corte 2686 - autorizacion pre-RPC durable (iteraciones 2685-2686)

- Base aplicada por el usuario: **2611**. Ultimo corte generado: **2686**; no aplicado.
- Produccion: `chain/sender.go` incorpora el contrato opcional `SignedBroadcastAuthorizer`, invocado despues de persistir el journal y antes de `SendTransaction`; en caso de rechazo, el emisor queda bloqueado, sin liberar el nonce firmado.
- Produccion: `sqlite/signed_broadcast_authorization_iter2685.go` valida dentro de una transaccion SQLite de escritura que el journal exacto permanece sin resolver y que no hay fence activo.
- Pruebas: `signed_broadcast_authorization_iter2685_test.go` comprueba permiso valido, fence adquirido por otra conexion, liberacion del fence y rechazo tras ACK.
- Verificado: SQLite pruebas focalizadas 3 repeticiones PASS; chain 2 repeticiones PASS; `go vet` ambos paquetes PASS. No se ejecutaron suites generales.
- **Limitacion critica**: esta verificacion NO mantiene un lease durante la llamada RPC y no cierra la ventana entre COMMIT de autorizacion y `SendTransaction`; el fencing atomico y la reconciliacion simultanea siguen pendientes. No certificar como exactamente-once ni como cierre E2E.
- Proxima implementacion: disenar y probar lease de broadcast persistente con token/generacion y transiciones de recuperacion; bloquear reconciliacion concurrente durante llamada RPC o definir transicion durable de estado que obligue a reconciliar antes de resolver; incluir caidas SIGKILL y prueba contra RPC controlado.
- Pendientes historicos: RPC->journal->ACK integral, version 0, finality/reorg, PX1.1/1.2/1.3/6.1, 46 contratos E2E (0 certificados).
- Estimacion historica sin recalibrar: 82% implementado, 18% pendiente. No indicar aplicar todavia.


## Corte 2689 - iteraciones 2687, 2688 y 2689

Base aplicada por el usuario: 2611. Corte acumulativo: 2689. Entrega exclusivamente diferencial desde 2611.

- 2687: AuthorizeSignedBroadcast exige que signed_tx se decodifique como transaccion Ethereum y que su hash coincida con el hash del journal.
- 2688: la autorizacion exige request.status=sending e identidad canonica; no autoriza estados terminales.
- 2689: regresion con bytes firmados validos de otra transaccion y hash de texto anterior; rechazo confirmado.
- Verificaciones: TestSignedBroadcast(2685|2687), 5 repeticiones PASS; go vet SQLite PASS. Suites generales diferidas.
- Limite: comprobacion atomica solo antes de RPC, NO mantiene lease durante SendTransaction ni cierra la carrera RPC/reconciliacion.
- Pendientes: protocolo durable durante RPC, recuperacion integral RPC-journal-ACK, version 0, finality/reorg, PX1.1/1.2/1.3/6.1, 46 E2E sin certificar.
- Avance historico no recalibrado: 82% implementado / 18% pendiente. No aplicar aun.
- Entorno Go 1.23.2 y dependencias offline del proyecto: scavium-go123-dependencies-impl26-v2.zip, 166 modulos, GOTOOLCHAIN=local, GOPROXY=off.


## Actualización corte 2693 (2690-2692)
Base aplicada 2611; delta acumulativo hasta 2692. Autorización pre-RPC comprueba nonce, chain ID y firmante EVM recuperado contra columnas durables del journal; pruebas focalizadas PASS dos repeticiones. Fencing durante RPC, reconciliación concurrente, SIGKILL, E2E 0/46, finality/reorg, reservas v0 y PX1.1/PX1.2/PX1.3/PX6.1 siguen pendientes. No aplicar aún; suites integrales diferidas. Go 1.23.2 y dependencias offline en cache2612.


## Actualización verificada — corte 2693

Base aplicada 2611; diferencial acumulativo hasta 2693. Se reforzó la autorización pre-RPC con validación de clases SQLite de signed_tx, nonce, sender_address, chain_id, tx_hash, claim_id, resolved_at y estado. Nueva regresión TestSignedBroadcast2693RejectsNoncanonicalStorageTypes. Pruebas focalizadas 3 repeticiones PASS; go vet SQLite PASS. El fencing durable durante toda la llamada RPC NO está implementado; no certificar E2E ni aplicar todavía.


## Corte 2694 — continuidad acumulativa

Base aplicada: 2611. Último incremental: 2694 (NO APLICAR aún). Se agregó validación exacta del hash canónico y claim ID en AuthorizeSignedBroadcast; la comparación SQL case-insensitive solo identifica candidatos. TestSignedBroadcast2694RejectsCaseFoldedJournalHash PASS en dos repeticiones junto a regresiones 2685/2687/2690/2693. No se ejecutaron suites generales. No está resuelto el fencing durable durante RPC ni el protocolo SIGKILL/reconciliación; no atribuir cierre ni certificación E2E. Estimación histórica 82%/18%, 0/46 E2E. Mantener los tres documentos, auditoría append-only y diferencial respecto a 2611.


## Corte 2695–2697 — barrera durable de RPC (25 Nov 2026)

- Base aplicada por el usuario: **2611**; incremental acumulativo diferencial 2611→2697. No aplicar todavía.
- Iter2695: migración `033_broadcast_inflight_fence.sql`, `BeginSignedBroadcast` y `EndSignedBroadcast` atómicos en SQLite, integración en `EthSender.Send`; `AcquireReconciliationFence` rechaza una marca RPC activa.
- Iter2696: prueba integrada con llamada `SendTransaction` bloqueada y segundo proceso/conexión que intenta adquirir fencing; rechazo confirmado.
- Iter2697: prueba de reinicio de conexión con barrera durable persistente; no se permite una segunda transmisión ni reconciliación mientras la barrera persista.
- Verificaciones: `TestBroadcast2695`, `TestBroadcast2697` y `TestSender2683` cinco repeticiones PASS; regresiones focalizadas del sender/SQLite dos repeticiones PASS; `go vet` de SQLite/chain PASS. No se ejecutaron suites generales ni pruebas de cadena real.
- **Límite crítico**: después de SIGKILL el marcador se conserva indefinidamente. Esto evita un takeover inseguro pero **no es recuperación completa**. Se requiere procedimiento verificable de investigación RPC/receipt, resolución y liberación manual o autorizada, con evidencia durable y fencing generacional. No liberar por TTL ni por ausencia momentánea de receipt.
- Pendientes: recuperación segura de barrera abandonada, end-to-end RPC→journal→ACK/SIGKILL, reservas v0, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1 y 46 contratos E2E. Estimación histórica 82%/18% sin recalibrar.


## Corte 2698-2699: inspeccion de recuperacion RPC

Se agrego `InspectBroadcastRecovery` (solo lectura), que expone claim/hash y estado pendiente/sending de una barrera durable sobreviviente al reinicio. No borra la barrera ni habilita reenvios. Iter2699 rechaza hashes corruptos sin eliminar evidencia. Pruebas focalizadas 2695/2697/2698/2699 PASS x5, go vet SQLite PASS. La liberacion segura tras SIGKILL requiere evidencia de cadena y protocolo operacional todavia no implementados. Base aplicada 2611, delta acumulado 2611-2699. No aplicar aun. Avance historico 82%, pendiente 18%, E2E 0/46.


## Corte 2702 — iteraciones 2700–2702 (25/11/2026)

- Iter2700: InspectBroadcastRecovery lee marcador y journal en una misma transaccion SQLite (snapshot consistente).
- Iter2701: verifica criptograficamente signed_tx, hash, nonce, chain ID y firmante; expone JournalVerified sin autorizar limpieza ni retransmision.
- Iter2702: regresiones de corrupcion de bytes y drift de nonce; conserva marcador durable.
- Pruebas focalizadas TestBroadcast(2695|2697|2698|2699|2701|2702), cinco repeticiones: PASS; go vet SQLite: PASS.
- Pendiente critico: liberacion segura de marcador abandonado con evidencia on-chain y sin rebroadcast; pruebas SIGKILL y RPC->journal->ACK integrales.
- Base aplicada 2611; no solicitar aplicar el delta hasta cierre amplio; 82%/18% estimacion historica, E2E 0/46.
- Entorno Go 1.23.2; cache offline /mnt/data/cache2612, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local.


## Corte 2704 — iteraciones 2703–2704 (25/11/2026)

- Iter2703: nuevo inspector de evidencia on-chain de solo lectura `InspectBroadcastChainEvidence2703`. Cruza el journal firmado verificado con receipt, header canonico y profundidad de confirmaciones. No libera el marcador ni autoriza rebroadcast. La ausencia de receipt no es evidencia de no difusion.
- Iter2704: prueba de journal firmado corrupto; la inspeccion rechaza evidencia inconsistente y conserva la barrera durable.
- Verificaciones locales: `go test ./cmd/scavium-faucet/internal/store/sqlite -run 'TestBroadcast(2695|2697|2698|2701|2702|2703|2704)' -count=4 -timeout 120s` PASS; `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS. Sin suites generales ni RPC real.
- Pendiente critico: integrar inspeccion en flujo operativo de recuperacion con pruebas de SIGKILL y una liberacion generacional segura que no asuma ausencia de receipt como rechazo. Faltan ACK end-to-end, reservas v0, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1 y 46 contratos E2E.
- Base aplicada 2611; no aplicar aun. Estimacion historica 82% implementado, 18% pendiente; E2E 0/46.


## Corte 2705 — continuidad acumulativa

Base aplicada: 2611. Último corte: 2705. Nueva transición de producción `ReleaseVerifiedBroadcastBarrier2705` exige lectura interna de receipt canónico, éxito y confirmaciones, seguida de eliminación CAS del marcador RPC bajo transacción SQLite. Conserva journal pendiente, sin ACK ni rebroadcast. Pruebas focalizadas PASS x4. Pendiente: integrar el reconciliador con esta transición, probar SIGKILL y reorg entre evidencia y commit, finality/reorg, reservas v0, PX1.1/PX1.2/PX1.3/PX6.1, E2E 0/46. No aplicar aún. Avance histórico 82%/18%.


## Corte 2706 — recuperación y concurrencia
Se revalida la identidad criptográfica del journal dentro de la transacción SQLite que libera la barrera, después de consultar blockchain. Prueba de mutación de nonce durante RPC de lectura: PASS x5. Sigue pendiente excluir una llamada SendTransaction todavía activa al ejecutar la liberación de recuperación; no considerar cerrada la recuperación SIGKILL ni la certificación E2E. Base aplicada 2611; último corte 2706; no aplicar todavía.


## Corte 2708 - exclusion RPC/recovery con bloqueo del sistema operativo

Base aplicada: 2611. Ultimo incremental acumulativo: 2708 (no aplicado).
Se agrego bloqueo advisory flock sobre archivo auxiliar `<db>.broadcast-rpc.lock`, retenido desde BeginSignedBroadcast hasta EndSignedBroadcast. ReleaseVerifiedBroadcastBarrier2705 exige adquirir ese bloqueo de forma no bloqueante antes de consultar blockchain y liberar la barrera SQLite. Un proceso RPC activo bloquea la recuperacion; un proceso terminado libera el lock de kernel, conservando el marcador SQLite.
Las pruebas 2705 se actualizaron para verificar rechazo con emisor activo y exito tras cierre de emisor, con evidencia canonica suficiente. Regresiones focalizadas PASS x3 y go vet SQLite PASS.
Limitaciones: requiere filesystem local con semantica flock fiable; no se ha ejecutado SIGKILL real, ni prueba E2E con blockchain real, ni cierre ACK integral. El cierre de Store durante RPC aun debe coordinarse con el ciclo de vida del emisor. No aplicar todavia. Proximo trabajo: prueba SIGKILL multiproceso, cierre controlado de Store y reconciliacion ACK.
Estado historico estimado: 82% implementado, 18% pendiente, 0/46 E2E certificados.


## Corte 2709 — ownership durable de EndSignedBroadcast
- Produccion: EndSignedBroadcast exige que la instancia Store sea propietaria del bloqueo local de RPC; mantiene el mutex hasta el commit del DELETE y la liberacion del bloqueo OS. Una conexion distinta ya no puede finalizar la transmision ajena con solo conocer claim/hash.
- Regresion: TestBroadcast2709NonOwnerCannotEndActiveRPC, dos conexiones SQLite y fence de reconciliacion. TestBroadcast2695/2697/2709 -count=3 PASS; go vet sqlite PASS.
- Pendiente importante: Close() aun libera el bloqueo del sistema operativo, incluso si la llamada RPC sigue activa. Hay que coordinar ciclo de vida de Store y SendTransaction antes de considerar cerrado el fencing, y certificar SIGKILL real, reconciliacion y ACK.
- Base aplicada 2611; delta acumulativo 2611-2709. No aplicar aun. Avance historico 82/18; 0/46 E2E.


## Corte 2710 — Close seguro durante RPC activo
- Produccion: Store.Close rechaza el cierre si esta instancia posee el bloqueo de proceso de una difusion RPC activa. No libera flock ni cierra sql.DB en ese estado; EndSignedBroadcast debe concluir primero. Un SIGKILL libera flock por el kernel, pero conserva el marcador SQLite para recuperacion basada en evidencia.
- Regresion: TestBroadcast2710CloseCannotAbandonLiveRPC, dos conexiones SQLite, cierre rechazado, fencing concurrente bloqueado, End y cierre permitidos despues. PASS x3 junto a 2709.
- Pendiente: SIGKILL multiproceso real, recovery -> reconciliacion -> ACK sin rebroadcast, finality/reorg, reservas v0, PX1.1/1.2/1.3/6.1 y 0/46 E2E.
- Base aplicada 2611, ultimo corte 2710, entrega diferencial acumulativa. Estimacion historica 82/18 sin recalibracion. No aplicar aun.


## Corte 2712 — correccion de regresion y SIGKILL multiproceso (2026-11-25)
- 2711: se detecto FAIL real en TestBroadcast2705FinalizedRecoveryReleasePreservesJournal al ejecutar junto con 2710. Close() rechaza correctamente el cierre con RPC activo. Se corrigio la simulacion de crash en el test, sin cambiar produccion.
- 2712: nuevo test multiproceso Linux: proceso hijo mantiene flock y barrera SQLite, proceso padre verifica exclusion; SIGKILL libera flock, pero preserva barrera durable y no habilita reconciliacion sin evidencia.
- Evidencia: go test sqlite -run 'TestBroadcast(2705|2710|2712)' -count=3 PASS. No se realizaron suites generales.
- Base aplicada por el usuario: 2611. Corte acumulado: 2712. No aplicar todavia.
- Pendientes: conectar recuperacion SIGKILL a evidencia blockchain -> reconciliacion -> ACK exactamente una vez; reservas historicas v0; finality/reorg; PX1.1, PX1.2, PX1.3, PX6.1; 0/46 E2E certificados. Avance historico 82/18 sin recalibrar.


## Corte 2715 — SIGKILL a traspaso de ownership (2026-11-25)
- 2713: prueba multiproceso real que termina el emisor con SIGKILL y verifica la transferencia durable a reconciliacion con recibo canonico exitoso.
- 2714: recibo ausente o confirmaciones insuficientes NO liberan barrera.
- 2715: recuperacion single-use, journal pendiente, sin ACK ficticio; se adquiere fencing de reconciliacion posteriormente.
- Durante el desarrollo hubo FAIL inicial por fixture aleatoria diferente en padre e hijo; se corrigio leyendo tx_hash persistido.
- Evidencia: go test sqlite -run 'TestBroadcast(2705|2706|2707|2708|2709|2710|2712|2713)' -count=3 PASS; go vet sqlite PASS.
- No hay modificacion de produccion en 2713-2715; son pruebas de integracion y documentacion. No se certifica ACK final ni se ejecuta RPC blockchain real.
- Base aplicada 2611. Avance historico 82% / 18% pendiente; 0/46 E2E. No aplicar todavia.
- Pendiente prioritario: integrar reconciliacion y ACK durable sin rebroadcast; luego v0, finality/reorg, PX1.1/1.2/1.3/6.1.


## Corte 2717 - 2026-11-25 - iteraciones internas 2716-2717
Base aplicada: 2611. Este corte es acumulativo y NO debe aplicarse todavia.
2716 PRODUCCION: ReleaseVerifiedBroadcastBarrier2705 revalida en la misma transaccion SQLite el marcador broadcast_inflight, sus tipos de almacenamiento y la identidad exacta del claim y hash, antes de eliminarlo.
2717 TEST: regresion multiproceso SIGKILL: un claim_id convertido a BLOB en el marcador no permite liberar la barrera; al restaurarlo se conserva la recuperacion normal.
Pruebas focalizadas TestBroadcast(2713|2705|2706|2712|2710|2709) count=4 PASS; go vet SQLite PASS. No se ejecutaron suites generales ni blockchain real.
Pendientes: SIGKILL -> reconciliacion canonica -> ACK durable sin rebroadcast, reservas version 0, finality/reorg, PX1.1 PX1.2 PX1.3 PX6.1, certificacion E2E 0/46. Estimacion historica 82%/18%, sin recalibracion.
Siguiente tarea: integrar reconciliador con traspaso de barrera y ACK durable, probar interrupciones antes y despues del commit y duplicados; no autorizar retransmision por ausencia de recibo.


## Corte 2719 — integración SIGKILL → reconciliación → confirmación durable

- Base aplicada por el usuario: 2611. Este corte es diferencial acumulativo, no aplicar todavía.
- Iteración 2718: prueba Linux con proceso emisor SIGKILL real, liberación de barrera únicamente con recibo simulado exitoso y canónico, adquisición de fencing, observación y ResolveConfirmedSignedAttemptFenced. Se verifica commit atómico de estado confirmed, journal resuelto y una sola fila de reconciliation_confirmations; la repetición es rechazada.
- Iteración 2719: conexión SQLite independiente después del commit confirma durabilidad y rechazo de una nueva recuperación; no se invoca SendTransaction ni se rebroadcast.
- Verificación ejecutada: go test ./cmd/scavium-faucet/internal/store/sqlite -run 'TestBroadcast(2712|2713|2718)' -count=4 -timeout 120s PASS; go vet SQLite PASS.
- Límite: evidencia de cadena simulada, sin E2E blockchain real, sin certificar 46 contratos. El estado confirmado no es necesariamente el ACK externo; verificar contrato ACK en integración antes de llamarlo cerrado.
- Pendientes prioritarios: SIGKILL precommit/postcommit del reconciliador con prueba de idempotencia; contrato ACK externo, finality/reorg, reservas versión 0, PX1.1/PX1.2/PX1.3/PX6.1 y E2E.
- Estimación histórica no recalibrada: 82% implementado, 18% pendiente, 0/46 E2E certificados.


## Contexto maestro — actualización corte 2722

# SCAVIUM Faucet — corte 2722 (implementación 26)

Base aplicada por usuario: 2611. Delta acumulativo 2611→2722; no aplicar aún.

## Iteraciones internas verificadas
- 2720: prueba multiproceso de SIGKILL en checkpoint precommit de ResolveConfirmedSignedAttemptFenced; SQLite conserva sending, journal pendiente y cero confirmaciones.
- 2721: SIGKILL en checkpoint postcommit; reapertura muestra confirmed, journal resuelto y exactamente una confirmación durable.
- 2722: recuperación tras precommit; verifica que un lease vigente no se puede robar, simula vencimiento del lease, adquiere nueva generación y realiza una única confirmación durable. Segunda resolución rechazada.

## Evidencia ejecutada
Go 1.23.2, GOMODCACHE=/mnt/data/cache2612, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local.
`go test ./cmd/scavium-faucet/internal/store/sqlite -run 'TestBroadcast(2712SIGKILLRetains|2718SIGKILL|2720SIGKILL)' -count=5 -timeout 120s`: PASS.
`go vet ./cmd/scavium-faucet/internal/store/sqlite`: PASS.
No se ejecutaron suites generales ni blockchain real. Iteraciones 2720-2722 son pruebas de integración; no hay cambio de producción.

## Límites y siguientes tareas
La prueba usa una evidencia blockchain simulada y una manipulación explícita de vencimiento de lease exclusivamente en test. Falta certificar flujo externo ACK, idempotencia y RPC real; versiones históricas v0, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1, 46 contratos E2E (0 certificados). Porcentaje histórico 82% implementado / 18% pendiente, no recalibrado. Mantener auditoría append-only y entrega diferencial desde 2611.


## Corte 2723 — atomicidad de BeginSignedBroadcast

Base aplicada: 2611; acumulativo previo: 2722. Se corrigio una ventana TOCTOU entre AuthorizeSignedBroadcast y la insercion de broadcast_inflight. La verificacion criptografica del journal (bytes, hash, nonce, chain ID, firmante, identidad y estado sending) ahora se ejecuta bajo la misma transaccion SQLite escritora que persiste la barrera. Se extrajo authorizeSignedBroadcastTx2723 para compartir el protocolo entre la API publica y BeginSignedBroadcast. Regresion TestBroadcast2723BeginRejectsCorruptSignedJournalWithoutMarker: un nonce alterado no crea marcador; al restaurarlo se permite Begin/End. Pruebas focalizadas x3 PASS; go vet sqlite PASS, Go 1.23.2 offline. Suites globales y blockchain real diferidas.

Pendientes: ACK externo integral, certificacion de no-rebroadcast extremo a extremo, version historica 0, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1 y 46 contratos E2E. Avance historico 82%/18%, E2E 0/46. No aplicar todavia.


## Corte 2724-2725 — identidad del archivo de bloqueo RPC

Base aplicada 2611; incremental previo 2723. Cambios de produccion en broadcast_process_lock_iter2707.go: apertura del lock file con O_NOFOLLOW y O_CLOEXEC; comprobacion fstat de archivo regular y nlink=1. Esto rechaza enlaces simbolicos y hardlinks preexistentes que podrian desviar la exclusion entre procesos. Pruebas TestBroadcast2724RejectSymlinkLockPath y TestBroadcast2725RejectHardlinkedLockPath; regresiones 2705, 2712, 2720, 2724, 2725 x4 PASS y go vet SQLite PASS, Go 1.23.2 offline. Limitacion: estas comprobaciones no impiden por si solas un reemplazo malicioso del pathname despues de abrirlo; proteger permisos del directorio SQLite y del lock sigue siendo requisito operativo. No se hicieron pruebas blockchain reales ni suites globales.

Pendientes: ACK externo e idempotencia integral, recuperacion y no-rebroadcast con RPC real, version historica 0, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1, 46 E2E sin certificar. Avance historico 82% implementado, 18% pendiente. No aplicar aun.


## Corte 2727 - continuidad efectiva

Base aplicada por usuario: 2611. Ultimo diferencial acumulado: 2727 (NO aplicar todavia).
2726: validacion del inode y pathname canonico luego de flock; prueba de reemplazo del lock PASS.
2727: EndSignedBroadcast revalida la identidad del lock antes de borrar el marcador durable; falla cerrado si cambia.
Pruebas focalizadas TestBroadcast(2705|2712|2718|2720|2723|2724|2725|2726) PASS x2; TestBroadcast(2724|2725|2726) PASS x3; go vet SQLite PASS.
Pendiente: ACK externo integral, v0 historico, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1, E2E 0/46. Estimacion historica 82%/18%, no certificada.


## Corte 2731 — iteraciones 2730 y 2731 (acumulativo sobre 2611)

- Hito 2730: `EndSignedBroadcast` ahora revalida dentro de la misma transacción que elimina `broadcast_inflight` que el reclamo permanezca en `sending` y que exista exactamente un intento firmado sin resolver para el hash. Ante contradicción conserva el marcador y el lock, requiriendo investigación/recuperación.
- Hito 2731: regresión adicional de `resolved_at` no nulo, independiente de la mutación de `requests.status`; se rechaza la liberación hasta restaurar journal coherente.
- Evidencia: `go test ./cmd/scavium-faucet/internal/store/sqlite -run 'TestBroadcast(2730|2728|2720|2712|2718|2723)' -count=4 -timeout 120s` PASS; `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS; Go 1.23.2, módulos offline.
- Pendientes: ACK externo de extremo a extremo, reservas históricas v0, finality/reorg, PX1.1/1.2/1.3/6.1, E2E real 0/46. Estimación conservada: 82% / 18%. NO APLICAR todavía; base aplicada 2611.
- Esta iteración NO certifica RPC blockchain real ni ACK externo.


## Corte 2733 — actualización acumulativa

Base aplicada: 2611. Último diferencial generado: 2733, todavía NO aplicar. Iteración 2732: `Ack` comprueba `broadcast_inflight` dentro de su propia transacción SQLite y rechaza ACK mientras existe un RPC en curso. Iteración 2733: regresión adicional demuestra que un marcador huérfano persistido también bloquea ACK, aunque ya no exista un bloqueo Go local. Pruebas focalizadas PASS x3; `go vet` SQLite PASS. No se ejecutaron pruebas blockchain reales ni E2E (0/46). Avance histórico estimado 82%, pendiente 18%. Prioridad siguiente: semántica de ACK externo, reconciliación/finality/reorg, reservas históricas v0 y PX1.1/PX1.2/PX1.3/PX6.1.


## Corte 2735 — cambios nuevos verificados

Base aplicada: 2611. Incremental acumulativo: 2611–2735 (no aplicar todavía).

- 2734: `InspectBroadcastRecovery` valida clases SQLite exactas del marcador (INTEGER/TEXT/TEXT) antes de considerar confiable la evidencia; rechaza BLOB coercible a string.
- 2735: `InspectBroadcastChainEvidence2703` rechaza recibos con altura de bloque cero; no admite confirmaciones artificiales ni overflow para altura máxima uint64.
- Pruebas focalizadas de recuperación/broadcast x3: PASS; `go vet` SQLite: PASS. No se ejecutaron suites globales ni blockchain real.
- Próxima tarea: integrar evidencia de cadena y ACK externo end-to-end, idempotencia tras reinicios, versión histórica 0, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1, certificaciones 0/46.
- Estimación histórica no recalibrada: 82% implementado, 18% pendiente.


## Corte acumulativo 2737 (actual, base aplicada 2611)

Iter2736: `ReleaseVerifiedBroadcastBarrier2705` reconsulta receipt, head y header canonico dentro de la transaccion de escritura, antes de eliminar `broadcast_inflight`; ante reorg, error o evidencia insuficiente conserva el marcador. Iter2737: regresion de reduccion de confirmaciones entre consultas. Tests focalizados 2705/2713/2718/2720/2723/2726/2728/2730/2732/2734/2735/2736/2737 PASS x4; go vet sqlite PASS. No se corrieron suites generales ni blockchain real. Base aplicada: 2611; nuevo diferencial: 2611->2737; NO APLICAR TODAVIA. Pendientes: ACK externo integral, RPC real, historicos v0, finality/reorg, PX1.1/1.2/1.3/6.1, E2E 0/46. Estimacion historica 82%/18%, sin recalibrar. Proximo bloque: cerrar flujo ACK externo y recovery sin retransmision, evitando pruebas aisladas.


## Corte 2741 — iteraciones 2740–2741 (acumulativo sobre 2611)
- Iter2740 PRODUCCION: la inspeccion blockchain conserva `ReceiptGasUsed` y `ReceiptTxIndex` como parte de la evidencia de inclusion. La liberacion de barrera compara ambos valores en su segunda lectura RPC, ademas de hash, altura, status y encabezado canonico.
- Iter2741 REGRESIONES: `TestBroadcast2740ReceiptExecutionIdentityBetweenReads` prueba cambio de `GasUsed` y de `TransactionIndex`; cada cambio retiene el marcador, y la restauracion permite recuperacion.
- Verificacion focalizada: `go test ./cmd/scavium-faucet/internal/store/sqlite -run 'TestBroadcast(2740|2736|2737|2738|2739)' -count=2 -timeout 120s` PASS (Go 1.23.2, cache offline).
- Pendiente: ACK externo completo con RPC real y reinicios; reservas historicas v0; finality/reorg integral; PX1.1/PX1.2/PX1.3/PX6.1; 46 E2E sin certificar. Avance historico no recalibrado: 82% / 18%. No aplicar todavia.
- Nota de alcance: se verifica consistencia entre dos respuestas RPC, NO prueba inmutabilidad ni finalidad de la blockchain.


## Corte 2743 - Iteraciones 2742 y 2743 (2026-11-26)

**Base aplicada por el usuario:** 2611. **Ultimo ZIP acumulativo no aplicado:** 2743. No solicitar aplicacion aun.

- 2742: `ReleaseVerifiedBroadcastBarrier2705` comprueba `ChainID` frente al `chain_id` del intento firmado cuando el lector RPC ofrece `ChainID(context.Context) (*big.Int,error)`. Una red distinta, un error o un valor nulo conservan `broadcast_inflight`.
- 2743: segunda lectura de `ChainID` tras las consultas finales de recibo, altura y cabecera; protege ante failover de red durante la inspeccion. No se retransmite ni se confirma el claim.
- Nueva regresion `broadcast_chain_switch_iter2742_test.go`: rechazo de red equivocada y de cambio de red entre lecturas; recuperacion valida tras corregir la red.
- Verificaciones reales: `go test` SQLite focalizado x3 PASS; conjunto de regresiones focalizadas ampliado x2 PASS; `go vet` SQLite PASS. No se ejecutaron suites generales, race global ni E2E blockchain real.
- **Limite:** esta comprobacion es condicional. Los lectores que solo cumplen la interfaz minima de lectura no exponen ChainID y mantienen el contrato previo. No afirmar cierre de identidad de red para todos los adaptadores.
- **Pendientes prioritarios:** ACK externo de punta a punta con perdida de respuesta y recuperacion idempotente; RPC blockchain real y no retransmision; reservas historicas v0; finality/reorg; PX1.1/PX1.2/PX1.3/PX6.1; certificaciones E2E 0/46.
- **Estimacion historica sin recalibracion:** 82% implementado / 18% pendiente. Proximo trabajo: inspeccionar integracion real del ACK externo y cerrar un flujo funcional completo antes de agregar endurecimientos aislados.


## Corte 2745 - iteraciones 2744 y 2745 (2026-11-26)

**Base aplicada:** 2611. **Ultimo diferencial acumulativo no aplicado:** 2745. NO APLICAR TODAVIA.

- Iter2744 (produccion): `Store.Ack` vuelve a consultar `broadcast_inflight` dentro de la misma transaccion SQLite, despues de todas las escrituras y sus triggers, inmediatamente antes del commit. Impide que una barrera creada durante ACK coexista con `sent` y journal resuelto.
- Iter2744 (regresion): trigger `AFTER UPDATE OF status` inserta marcador; se comprueba rollback completo (claim `sending`, journal pendiente, ninguna transaccion ni marcador), ACK posterior valido y rechazo de ACK duplicado.
- Iter2745 (regresion): trigger `AFTER UPDATE OF resolved_at` inserta marcador durante resolucion del journal; rollback completo y ACK posterior valido.
- Verificacion real: `go test ./cmd/scavium-faucet/internal/store/sqlite -run 'TestAck(2744|2745|2732)|TestBroadcast(2736|2738|2740|2742)' -count=4 -timeout 120s` PASS; `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS con Go 1.23.2 y cache offline. No se ejecutaron suites generales ni blockchain real.
- Alcance: esta correccion protege atomicidad SQLite frente a triggers; no cierra el ACK externo RPC, la perdida de respuesta ni la certificacion E2E.
- Pendientes: ACK externo integral e idempotencia post-reinicio; blockchain RPC real; historicos v0; finality/reorg; PX1.1/PX1.2/PX1.3/PX6.1; E2E 0/46. Estimacion historica 82% implementado / 18% pendiente, sin recalibrar.
- Proximo objetivo: estudiar el contrato real de confirmacion del ACK externo y cerrar su recorrido de recuperacion con evidencia durable y sin retransmision.


## Actualizacion 2746-2748 (vigente)

Corte 2748. Base aplicada 2611. Incremental acumulativo no aplicado 2611-2748. Iter2746: ACK SQLite confirmado con respuesta perdida y reapertura; un segundo ACK se rechaza. Iter2747: fallo anterior al commit conserva sending/journal pendiente tras reapertura y permite ACK posterior unico. Iter2748: worker detiene lote cuando ACK se confirma pero el adaptador devuelve error. Pruebas focalizadas PASS x4. Pendiente: ACK externo RPC real, reservas historicas v0, finality/reorg, PX1.1/1.2/1.3/6.1, 46 E2E. No aplicar todavia. Entorno Go 1.23.2 y dependencias offline del proyecto: scavium-go123-dependencies-impl26-v2.zip (166 modulos); GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local. Porcentaje historico 82/18, no recalibrado.

## Corte 2751 — ACK durable con readback conservador

Base aplicada por usuario: 2611. Incremental acumulativo NO aplicado: delta2611-2751.

- Iter2749: Store.InspectDurableAck2749 verifica en snapshot read-only estado sent, hash y propiedad única de la transacción y journal firmado resuelto. Resultado false no autoriza retransmisión; contradicción devuelve error.
- Iter2750: worker consulta opcionalmente evidencia durable si Ack falla. Aun con commit verificado, fail-stop y ningún envío adicional. Sin interfaz, conserva comportamiento anterior.
- Iter2751: inspección rechaza journal resuelto mientras request sigue sending, journal BLOB y barrera RPC incompatible con estado sent.
- Verificación real: go test focalizado worker/sqlite -count=4 PASS; go vet worker/sqlite PASS. No se ejecutaron suites generales, -race, E2E ni RPC blockchain real.
- Pendientes: integración/certificación ACK externo real, crash/reorg/finality, reservas históricas v0, PX1.1/PX1.2/PX1.3/PX6.1, E2E 0/46.
- Estimación histórica sin recalibrar: 82% implementado, 18% pendiente; X.5 no recalibrado. No aplicar aún.
- Próximo hito: certificar readback frente a caída real del worker y ACK externo verificable, luego reservas v0 y bloques PX.


## Corte 2753 — continuidad acumulativa desde 2611

Iter2752: InspectDurableAck2749 ahora rechaza estados distintos de sending/sent; un estado no reconocido no significa ausencia de ACK.
Iter2753: la inspección rechaza journal firmado pendiente con hash distinto del solicitado; evita interpretar evidencia contradictoria como ACK ausente.
Pruebas reales: go test ./cmd/scavium-faucet/internal/store/sqlite -run TestAck(2749|2751|2752|2753) -count=4 -timeout 120s PASS; go vet SQLite PASS.
Alcance: consulta SQLite y regresiones; no certifica ACK externo, RPC real ni E2E.
Base aplicada 2611; ZIP diferencial acumulativo hasta 2753, no aplicar aún.
Avance histórico 82% / pendiente 18%; certificaciones E2E 0/46.
Pendientes: ACK externo real, idempotencia integral, recuperación blockchain real, reservas históricas v0, finality/reorg, PX1.1/1.2/1.3/6.1.
Próxima tarea: integración real del ACK externo con reinicios y recuperación, sin retransmisión.


## Continuidad 2754-2755 (26/11/2026)
Base aplicada: 2611. Incremental acumulativo NO aplicado: 2755.
2754: InspectDurableAck2749 rechaza resolved_at no nulo con storage class distinto de TEXT, tanto en sending como en sent; regresion TestAck2754RejectsNonTextResolution.
2755: la consulta de ACK verifica propiedad global del hash incluso cuando el reclamo sigue sending; regresion TestAck2755PendingClaimRejectsForeignHashOwnership con fila historica contradictoria.
Evidencia: go test ./cmd/scavium-faucet/internal/store/sqlite -run 'TestAck(2749|2751|2752|2753|2754|2755)' -count=3 PASS; go vet ./cmd/scavium-faucet/internal/store/sqlite ./cmd/scavium-faucet/internal/worker PASS.
No se corrieron suites generales, race ni blockchain real. No se certifico ACK externo ni E2E. Estimacion historica 82% implementado / 18% pendiente; certificaciones 0/46.
Proximo bloque: recuperar worker real tras perdida de respuesta y reinicio, con prueba de no retransmision; luego reservas v0, finality/reorg y PX1.1/PX1.2/PX1.3/PX6.1. No solicitar aplicar hasta cierre funcional amplio.


# Corte 2757 - Implementacion 26

Base aplicada por usuario: 2611. Incremental acumulativo no aplicado: 2611 a 2757.

## Iteraciones 2756-2757
- 2756: InspectDurableAck2749 rechaza claim inexistente con error explicito, en lugar de reportar ACK pendiente.
- 2757: InspectDurableAck2749 detecta propiedad del hash en journal firmado de otro claim aun sin transaccion confirmada. La ruta normal de PrepareSignedTransaction ya impide la duplicacion; se preserva ese control.
- Tests focalizados TestAck(2749|2751|2752|2753|2754|2755|2756|2757) -count=3 PASS.
- go vet SQLite y worker PASS.

## Pendiente
- Recuperacion multiproceso del worker con perdida de respuesta y comprobacion durable integral; ACK externo RPC real; reservas v0; finality/reorg; PX1.1/1.2/1.3/6.1; certificacion E2E 0/46.
- Estimacion historica no certificada: 82% implementado / 18% pendiente.
- NO aplicar todavia; continuar acumulando desde base 2611.


## Corte 2759 — Iteraciones 2758–2759 (26 noviembre 2026)

Base de aplicación del usuario: 2611. Incremental acumulativo NO aplicado: delta2611-2759.

- 2758: InspectDurableAck2749 ahora valida que un marcador broadcast_inflight del mismo claim tenga tx_hash TEXT exactamente igual al hash consultado. Evidencia RPC contradictoria se rechaza. Prueba con reapertura y marcador equivocado, correcto y BLOB.
- 2759: regresión de barrera RPC que bloquea Ack, liberación simulada de la barrera, ausencia de ACK automático, ACK posterior durable tras reapertura y rechazo de ACK duplicado. La eliminación directa de la barrera en la prueba NO constituye una vía de recuperación operativa; producción requiere ReleaseVerifiedBroadcastBarrier2705 con evidencia de cadena.
- Validación: go test SQLite -run TestAck(2744|2745|2749|2751|2752|2753|2754|2755|2756|2757|2758|2759) -count=4 PASS; go vet SQLite worker PASS. No se ejecutaron suites globales ni E2E blockchain.
- Estimación histórica: 82% implementado, 18% pendiente, E2E 0/46. Sin incremento por estas dos iteraciones.
- Pendientes: flujo integral RPC real y recuperación worker tras SIGKILL, ACK externo e idempotencia de extremo a extremo, reservas v0, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1, 46 certificaciones E2E.
- Próximo trabajo: implementar y probar integración de recuperación del worker después de SIGKILL con prueba de RPC simulada multiproceso, sin rebroadcast y sin saltar verificación de cadena.
- No solicitar aplicación del incremental hasta cierre funcional amplio.


## Corte 2763 — iteraciones 2760–2763 (26/11/2026)
- Base aplicada por usuario: 2611. ZIP acumulativo diferencial 2611→2763, **NO APLICAR** hasta cierre general.
- 2760: corrección productiva de overflow en confirmaciones del inspector RPC (saturación a MaxUint64).
- 2761: corrección productiva de segunda verificación RPC bajo transacción; comparar profundidad con minConfirmations-1 evita overflow.
- 2762: regresión del bloque de cabecera en MaxUint64, exactamente una confirmación.
- 2763: regresión del umbral exacto y conservación de la barrera ante insuficiencia de confirmaciones.
- Pruebas focalizadas SQLite (incluyendo 2703, 2720, 2740, 2758, 2759, 2760, 2762, 2763) x3: PASS; go vet SQLite PASS. No se ejecutó suite global ni E2E real.
- Pendientes: recuperación integral worker SIGKILL y ACK externo, RPC blockchain real/finality/reorg, reservas v0, PX1.1/PX1.2/PX1.3/PX6.1, certificaciones E2E 0/46. Avance histórico estimado 82%/18%, sin cambio.
- Próxima tarea: integración multiproceso real del worker tras respuesta perdida y cierre idempotente con prueba de no retransmisión; luego bloques funcionales.


## Corte 2766 — iteraciones 2764–2766 (26/11/2026)
- Base aplicada por el usuario: 2611. Delta acumulativo 2611→2766 NO APLICAR todavía.
- 2764: endurecimiento productivo de InspectDurableAck2749: resolved_at no puede ser TEXT vacío o compuesto por espacios. Regresión con reparación y reinspección.
- 2765: integración real multiproceso. Un hijo ejecuta Store.Ack de producción, confirma commit y queda suspendido; el padre envía SIGKILL y una nueva conexión verifica ACK persistido, rechazo de segundo ACK y journal resuelto. Reutiliza la preparación y el hijo de pruebas 2301; NO simula un reinicio completo del servicio worker ni RPC real.
- 2766: endurecimiento productivo adicional: resolución de journal debe ser fecha RFC3339Nano válida; regresiones con cadenas inválidas.
- Validación: go test SQLite -run TestAck(2764|2765|2301|2749|2751|2754|2758|2759) -count=3 PASS; go vet SQLite worker PASS. No suite global ni E2E blockchain.
- Estado histórico estimado: 82% implementado, 18% pendiente, certificaciones E2E 0/46. Sin cambio porcentual por falta de certificación integral.
- Pendiente: reinicio completo del servicio worker, flujo RPC externo y no-rebroadcast con recuperación de cadena, reservas v0, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1, E2E 46.
- Próximo trabajo: construir prueba de reinicio del worker completo que incluya recuperación y verificación de que no vuelve a invocar SendTransaction; avanzar luego sobre los bloques funcionales.


# Corte 2767 - Implementacion 26

Base aplicada por usuario: 2611. ZIP acumulativo 2611-2767, NO APLICAR TODAVIA.

## Hito 2767
Se incorpora VerifiedBroadcastChainReader2767 y ReleaseVerifiedBroadcastBarrierStrict2767, una interfaz de recuperacion que requiere ChainID del proveedor RPC. El metodo delega en la validacion canonica y doble comprobacion ya existente, sin ACK ni rebroadcast. No esta conectado al arranque automatico del servicio; ese trabajo sigue pendiente.

## Validacion real
Primera corrida fallo por un error en la prueba (columna claim_id inexistente en transactions); se corrigio a request_id. Luego PASS: go test sqlite -run TestBroadcast(2767Strict|2742|2743|2718|2760) -count=3 -timeout 180s; go vet sqlite PASS. No se ejecuto E2E real.

## Estado
Estimacion historica 82% implementado, 18% pendiente; 0/46 certificaciones E2E. Pendientes: integracion automatica en servicio/worker y recuperacion completa SIGKILL con RPC real; ACK externo e idempotencia integral; reserva v0; finality/reorg; PX1.1, PX1.2, PX1.3, PX6.1. Continuar iterando y no solicitar aplicacion todavia.


## Corte 2769 - recuperacion estricta multiproceso

Base del usuario: incremental aplicado 2611. Incremental acumulativo 2611-2769 aun NO aplicado.
Iteracion 2768: prueba multiproceso SIGKILL, recuperacion RPC con ChainID obligatorio, liberacion de barrera, reconciliacion protegida y confirmacion durable despues de reiniciar SQLite.
Iteracion 2769: misma prueba ampliada con rechazo de red incorrecta, recibo ausente y finality insuficiente antes de permitir la liberacion.
Pruebas reales: go test SQLite -run TestBroadcast(2768|2767|2718|2760|2763) -count=4 PASS; go vet SQLite PASS. No se ejecutaron suites generales ni E2E blockchain real.
Pendientes: integracion del coordinador automatico de recuperacion al inicio del servicio worker; ACK externo RPC completo; legacy v0; finality/reorg integral; PX1.1/PX1.2/PX1.3/PX6.1; 46 certificaciones E2E.
Avance historico estimado: 82% implementado, 18% pendiente; E2E 0/46. No solicitar aplicacion aun.
Proxima tarea: implementar flujo de arranque que detecte la barrera huerfana y coordine inspeccion RPC estricta y reconciliacion fenced sin rebroadcast, respetando bloqueo multiproceso.


## Corte 2770 — arranque automatico de barrera RPC (26 noviembre 2026)

Base del usuario aplicada: 2611. Incremental acumulativo NO aplicado: 2611 -> 2770.

Produccion: app/liveStartupRecovery475 detecta broadcast_inflight mediante Store.HasDurableBroadcastBarrier2770; si hay marcador, requiere cliente canonico y ChainID, ejecuta ReleaseVerifiedBroadcastBarrierStrict2767 con cfg.MinConfirmations y luego ejecuta ConfirmedRecoveryPreflight422 y verifyLiveRecoveryInventory592. Evidencia ausente, reorg, identidad incorrecta o RPC fallido bloquean arranque. No se retransmite ni se hace ACK al liberar marcador. Workers deshabilitados siguen en inspeccion sin RPC ni mutaciones.

Pruebas: TestBroadcast2770StartupDetectsOrphanWithoutClearing y TestLiveStartupRecovery477/LiveRecoveryBindingEmptyJournalAndRepeatedPoll474; tres repeticiones PASS. go vet app + sqlite PASS. La prueba simula cierre abrupto liberando el flock, no constituye certificacion con blockchain real.

Pendientes: verificar flujo completo del worker con RPC real, perdida de respuesta externa y reorg; reservas v0; PX1.1/PX1.2/PX1.3/PX6.1; certificacion E2E 0/46. Estimacion historica 82% implementado, 18% pendiente, sin cambio. NO aplicar aun.


## Corte 2771-2772 - guardas de arranque y barrera RPC (26 noviembre 2026)

Base aplicada por el usuario: 2611. Incremental 2611-2772 NO aplicado.
2771: app.liveStartupRecovery475 verifica que el ChainID RPC vivo sea exactamente cfg.ChainID ANTES de mutar una barrera broadcast_inflight; error, nil, rango invalido o diferencia bloquean el arranque.
2772: verifyLiveRecoveryInventory592 incluye broadcast_inflight como parte del inventario obligatorio, tanto en modo disabled como despues de la reconciliacion; no confunde ausencia de sending con seguridad de RPC.
Pruebas nuevas: TestStartup2771WrongNetworkDoesNotReleaseBarrier y TestStartup2772InventoryRejectsOrphanBarrierWithoutJournal. Focalizadas app 3 repeticiones PASS; app+sqlite 2 repeticiones PASS; go vet app+sqlite PASS. No suites generales ni E2E blockchain real.
Estado historico estimado: 82% implementado, 18% pendiente, E2E 0/46. Falta cerrar reinicio worker completo con RPC real y perdida de respuesta externa; finality/reorg, legacy v0, PX1.1/PX1.2/PX1.3/PX6.1. NO solicitar aplicar.
Proxima tarea: pruebas integradas del arranque con RPC simulado y confirmacion durable, seguidas de certificacion externa; avanzar en bloques funcionales restantes.


## Corte 2775 — iteraciones 2773–2775 (26 de noviembre de 2026)
Base aplicada por usuario: 2611. Incremental acumulativo no aplicado: 2611 → 2775.
- 2773: HasDurableBroadcastBarrier2770 valida identidad, tipos SQLite y hash completo antes de cualquier recuperación RPC; cinco variantes de corrupción probadas.
- 2774: lectura de conteo e identidad de la barrera en una sola transacción SQLite para impedir mezclar épocas. Dos fixtures de app corregidas para usar hashes canónicos.
- 2775: regresión de arranque que rechaza barrera corrupta antes de consultar identidad de red RPC.
- Pruebas reales: go test SQLite (2773, 2768, 2760, 2758) -count=3 PASS; go test app (Startup277*, LiveRecoveryInventory594) -count=3 PASS; go vet app y SQLite PASS.
- Limitación: no se completó certificación RPC real, reinicio integral de worker ni 46 E2E. Estimación histórica 82% implementado / 18% pendiente; E2E 0/46. No aplicar todavía.
- Próxima tarea: cerrar recuperación completa de worker tras SIGKILL y respuesta RPC perdida, sin retransmisión; continuar reservas v0, reorg/finality, PX1.1/1.2/1.3/6.1.


## Corte 2781 — iteraciones 2779–2781 (2026-11-26)
Base aplicada por el usuario: 2611. ZIP acumulativo diferencial: 2611 → 2781; no aplicar todavía.
- 2779: app/liveStartupRecovery475 verifica ChainID RPC para journals firmados pendientes aunque no exista broadcast_inflight; un RPC de otra red bloquea la reconciliación y preserva el journal.
- 2780: nuevo método SQLite VerifyUnresolvedSignedJournalNetwork2780 inspecciona todos los journals sin resolver y rechaza chain_id ajeno o mal tipado antes de consultar RPC.
- 2781: regresión de tipos SQLite: chain_id BLOB es rechazado; un integer válido se admite.
- Pruebas reales: go test ./cmd/scavium-faucet/internal/app ./cmd/scavium-faucet/internal/store/sqlite -run 'TestStartup(2779|2780|2777|2778|2771|2772)|TestBroadcast(2781|2767|2769)' -count=3 -timeout 180s: PASS. go vet ambos paquetes: PASS.
- Límites: no se ejecutó la suite general ni una blockchain real. No está certificado el reinicio completo del worker ni el ACK externo.
- Pendientes: ciclo real de worker y RPC con SIGKILL y pérdida de respuesta; idempotencia integral, finality/reorg, reservas v0, PX1.1/PX1.2/PX1.3/PX6.1, 46 E2E. Estimación histórica 82% implementado, 18% pendiente; E2E 0/46.


## Corte 2786 — iteraciones 2782–2786 (2026-11-26)
Base aplicada: 2611. Incremental acumulativo no aplicado: 2786. No pedir aplicación todavía.
- 2782 (producción): nuevo preflight por lote `liveWorkerRecoveryPreflight2782` conectado en app.go; rechaza barrera RPC persistente, incluso después del callback, y verifica el inventario completo antes de permitir reservas nuevas.
- 2783: regresión de barrera introducida durante reconciliación; el lote no puede avanzar.
- 2784: regresión de callback fallido y ausencia de consultas RPC cuando el inventario está vacío.
- 2785: journal firmado pendiente para red correcta y RPC ChainID incorrecto: bloquea lote, preserva journal, no ejecuta reconciliador.
- 2786: journal firmado para otra red: rechazo local anterior a cualquier RPC.
- Comandos ejecutados: `go test ./cmd/scavium-faucet/internal/app -run 'TestWorker278|TestStartup27|TestLiveRecoveryBinding' -count=3 -timeout 180s` PASS; `go vet ./cmd/scavium-faucet/internal/app ./cmd/scavium-faucet/internal/store/sqlite` PASS, Go 1.23.2, GOPROXY=off, GOMODCACHE=/mnt/data/impl2734cache.
- Alcance: protecciones de preflight del worker en producción, no certificación E2E; no se ejecutaron suites generales ni blockchain real.
- Pendientes: SIGKILL y pérdida de respuesta RPC en servicio real, idempotencia integral y ACK externo, reservas históricas v0, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1, 46 E2E. Porcentaje histórico 82%/18%; E2E 0/46.

## Corte 2789 — iteraciones 2787–2789 (2026-11-26)
Base aplicada: 2611. Incremental acumulativo no aplicado: 2789. No solicitar aplicación todavía.
- 2787 (producción): si un ciclo de worker detecta barrera RPC durable, invoca `liveStartupRecovery475` para recuperación estricta, con evidencia canónica, ChainID y reconciliación protegida; ante fallo se conserva la barrera y se detiene el lote. Si se recupera, no ejecuta dos veces el reconciliador.
- 2787 (regresión): barrera real con journal firmado de red distinta se rechaza localmente, sin RPC, sin callback ni eliminación de evidencia.
- 2788 (regresión): cancelación de contexto impide cualquier recuperación o reconciliación.
- 2789 (regresión): ciclo limpio ejecuta el callback canónico exactamente una vez.
- Pruebas reales: `go test ./cmd/scavium-faucet/internal/app -run 'TestWorker278[2-9]|TestStartup277[6-9]' -count=3 -timeout 180s` PASS; `go test ./cmd/scavium-faucet/internal/app -count=1 -timeout 180s` PASS; regresiones SQLite 2767-2770 PASS; `go vet ./cmd/scavium-faucet/internal/app` PASS. Offline Go 1.23.2.
- Alcance: recuperación estricta durante el ciclo del worker, sin reinicio manual en el caso recuperable. No probado aún el ciclo E2E con blockchain real ni la retransmisión en entorno real; no declarar cerrado el ACK externo.
- Pendientes: integración E2E SIGKILL + RPC real + continuación de worker sin duplicados; idempotencia integral; reservas v0; finality/reorg; PX1.1/PX1.2/PX1.3/PX6.1; certificación 0/46. Estimación histórica 82%/18%.


## Corte 2792 — iteraciones internas 2790–2792 (26/11/2026)

- Base aplicada por el usuario: 2611. Este ZIP sigue siendo incremental diferencial acumulativo; no aplicar todavía.
- 2790: prueba integrada real de proceso hijo Linux que entra en BeginSignedBroadcast con journal firmado Ethereum y lock flock; otro proceso no puede recuperar mientras vive. SIGKILL real, recuperación mediante liveWorkerRecoveryPreflight2782 + liveStartupRecovery475 + reconciliación canónica real de producción, con RPC simulado. Se verifica estado confirmed, una sola confirmación durable, cero journal pendiente, cero marcadores y cero retransmisiones.
- 2791: en la misma recuperación posterior a SIGKILL se comprueban rechazos de chain ID incorrecto, receipt ausente y finality insuficiente; la barrera y el journal permanecen intactos. Después se acepta evidencia canónica válida.
- 2792: segundo ciclo y nuevo Store SQLite verifican persistencia durable sin duplicados ni retransmisiones.
- Archivo agregado: cmd/scavium-faucet/internal/app/live_worker_sigkill_iter2790_test.go. No hay modificación de producción en este corte: es una prueba de integración del flujo productivo existente.
- Ejecutado: go test app completo PASS; TestWorker2790 ×3 PASS; regresiones SQLite 2712/2768/2770 PASS; go vet app/sqlite PASS. Suite SQLite completa y go test -race app no terminaron dentro del tiempo de ejecución disponible: NO declararlos PASS.
- Estado histórico estimado: 82% implementado, 18% pendiente; E2E blockchain real 0/46. Esta prueba es integración con SQLite/OS reales y RPC simulado, no certificación blockchain real.
- Próximo: cerrar ACK externo/idempotencia, legacy reservas v0, finality/reorg integral, PX1.1/PX1.2/PX1.3/PX6.1 y E2E 46 casos; repetir suites amplias y race en entorno con tiempo suficiente.


## Corte 2794 — iteraciones 2793–2794 (acumulativo desde 2611)
- 2793: prueba integrada con SIGKILL del emisor y segundo proceso de reconciliación que confirma en SQLite y muere con exit 75 antes de devolver ACK al llamador. El siguiente preflight verifica una única confirmación y cero retransmisiones. PASS x3.
- 2794: dos conexiones SQLite y dos preflights simultáneos tras pérdida de ACK. El fence puede rechazar una instancia concurrente (comportamiento fail-closed); la siguiente ejecución debe recuperar disponibilidad sin duplicar pruebas. PASS x10 tras corregir expectativa de contención.
- Suite app completa PASS; regresión SQLite Recovery815 y broadcast PASS x2; go vet app y SQLite PASS. go test -race focalizado NO COMPLETADO por timeout del entorno; no se declara PASS.
- Sin cambios de producción: ampliación sustantiva de la certificación local del contrato ACK/idempotencia, no certificación externa blockchain.
- Base aplicada usuario 2611; ZIP acumulativo NO aplicado 2794. No solicitar aplicación hasta cierre general.
- Pendientes: ACK externo con red real; blockchain real/reorg/finality; reservas históricas v0; PX1.1/1.2/1.3/6.1; E2E 0/46. Estimación histórica 82% implementado, 18% pendiente.


## Corte 2796 (continuidad incremental no aplicado)

Base aplicada 2611; incremental acumulativo 2611-2796, no aplicar aun. Iter2795: regresion real SQLite de reserva historica version 0, journal firmado durable y rechazo de replay despues de cerrar y reabrir DB. Iter2796: regresion global de exclusividad: journal legacy v0 no resuelto bloquea firma de otra reserva v1 tras reinicio. Ambos escenarios PASS x3 en paquete SQLite con cache Go offline; go vet SQLite PASS. Sin modificaciones de produccion; no declarar cierre de bloque v0. Pendientes: flujo completo de reservas v0, finality/reorg, PX1.1/1.2/1.3/6.1, ACK externo real y 46 E2E. Estimacion conservadora 82% implementado, 18% pendiente, 0/46 E2E. Proxima tarea: cubrir recuperacion/reconciliacion de v0 y finality/reorg con pruebas integradas, evitar iteraciones cosmeticas.


## Corte 2800 - iteraciones 2797-2800 (no aplicado)
Base aplicada: 2611. ZIP acumulativo diferencial 2611->2800.
Hitos: 2797 recuperacion canonica de reserva historica v0 tras reabrir SQLite sin promocion a v1; 2798 finality insuficiente conserva journal; 2799 segundo reinicio impide confirmar nuevamente y evita retransmision; 2800 recibo con block hash no canonico rechazado, posterior recuperacion canonica aceptada.
Pruebas: go test paquete sqlite -run 'TestLegacy2797|TestLegacyReservation279' -count=3 PASS; go test -race -run '^TestLegacy2797' PASS; go vet sqlite PASS. RPC simulado, SQLite real; NO equivale a E2E externo. Sin cambios de codigo de produccion en este corte.
Estimacion historica 82% implementado / 18% pendiente, E2E 0/46. Pendientes: cierre integral reservas v0 en otros escenarios, finality/reorg transversal, ACK externo y blockchain real, PX1.1/PX1.2/PX1.3/PX6.1, certificaciones E2E. NO APLICAR hasta cierre general.
Proxima tarea: explorar casos historicos v0 en reorg/receipts y resolver defectos reales de produccion; luego avanzar bloques funcionales, evitar limitarse a tests aislados.


## Corte 2803 — iteraciones 2801–2803
Base aplicada 2611; ZIP acumulativo 2611–2803, NO APLICAR todavía.
- 2801: prueba integrada de reserva histórica v0, observación durable y reorg entre observación y commit; rechazo sin confirmar.
- 2802: cierre/reapertura SQLite y rechazo de recibo canónico con status reverted; conserva journal y reserva.
- 2803: recibo nuevo canónico exitoso confirma una sola vez; versión histórica permanece 0 y no se llama SendTransaction.
- Durante la primera ejecución se detectó que la prueba conservaba un fence de reconciliación al reiniciar; se corrigió liberándolo explícitamente.
- Pruebas focalizadas `TestLegacy(2801|2797)` x3 PASS; `go vet` SQLite PASS. No se ejecutaron pruebas E2E blockchain real ni suites completas. No hay cambios de producción en este corte.
- Avance histórico sin recalibrar: 82% implementado / 18% pendiente, 0/46 E2E. Pendientes: cierre transversal finality/reorg, contrato reservas v0, ACK externo real, PX1.1/PX1.2/PX1.3/PX6.1. Próxima tarea: completar bloques funcionales de producción, no reiterar solamente regresiones.


# Implementación 26 — Corte 2806 (iteraciones 2804–2806)

Base aplicada por usuario: 2611. Incremental acumulativo 2611–2806: NO APLICAR todavía.

- 2804: producción: inspección de barrera RPC durable al entrar en `inspectRecoveryPreflightInventory424`; impide recuperación directa bajo marcador de difusión pendiente. Prueba con SQLite reabierto. La ruta pública ya tenía su propia defensa de fence, confirmada por la regresión.
- 2805: rechazo de barrera corrupta sin eliminar evidencia; se corrigió una columna inexistente en el fixture antes de pasar las pruebas.
- 2806: inventario vacío sigue permitido.
- Pruebas focalizadas `TestRecovery280[456]|TestBroadcast2770|TestLegacy2801` x3 PASS; `go vet` SQLite/app PASS. No se ejecutaron suites generales ni E2E de blockchain real.
- **Alcance:** defensa adicional del preflight del reconciliador; NO cierre funcional integral de PX ni de finality/reorg.
- **Estado histórico estimado:** 82% implementado / 18% pendiente, E2E 0/46. Sin incremento justificado.
- **Próxima tarea:** cerrar módulos PX1.1/PX1.2/PX1.3/PX6.1 y contrato transversal de finality/reorg; realizar pruebas reales al final según acuerdo.


## Corte 2808 — suite completa worker y diagnóstico fail-closed (2807–2808)

Base aplicada 2611. Se ejecutó la suite completa `go test ./cmd/scavium-faucet/internal/worker -count=3 -timeout 90s` con Go 1.23.2 y cache offline: PASS; `go vet ./cmd/scavium-faucet/internal/worker`: PASS. Antes de la corrección, seis regresiones históricas fallaron por expectativas obsoletas de cadencia del preflight (introducida por 2642/2782) y diagnóstico de identidad de reserva inválida. Se corrigieron aserciones preservando el contrato fail-closed; el worker diferencia ahora falta de ID, transacción firmada y demás identidades inválidas al rechazar reservas malformadas. No se ejecutaron E2E con blockchain real, ni suites globales; no se declara cierre PX6.1. 82% histórico implementado / 18% pendiente; 0/46 E2E. Pendientes: PX1.1/1.2 semánticos, PX1.3 baseline histórico, PX6.1 aceptación integral, reorg/finality transversal, reservas v0, ACK externo real y pruebas autorizadas. NO APLICAR; continuar acumulando.


## Corte 2810 — iteraciones 2809–2810
Se ejecutaron 11 paquetes funcionales no-SQLite (PASS). La suite SQLite por shards detectó dos fallos en shard 0 y cinco en shard 1. Se corrigieron tres pruebas: campañas ERC20 1183/1190 ahora firman transferencia ERC20 congruente con reserva; watcher 663 exige resolver journal antes de lectura legacy. Tres pruebas focalizadas PASS x3; go vet SQLite PASS. Shard 0 había pasado tras corrección; shard 1 conserva cuatro fallos históricos: TestFencedBatchRejectsMissingJournal339, TestSender947PhysicalCrashCompetingSuccessors, TestSendingRecoveryEvidenceReadOnly114, TestDequeueReplayBarrierSurvivesReopen151. No se alteraron triggers ni contrato de inmutabilidad para hacerlas pasar. NO se certifica suite SQLite completa, PX6.1 ni E2E. Base aplicada 2611, no aplicar todavía. Estimación histórica 82% / 18%, 0/46 E2E. Próxima tarea: reconstruir fixtures históricos legítimos sin UPDATE de versión ni borrado de journal protegido; continuar shards SQLite, PX1.3 y PX6.1.


## Corte 2812 — regresiones historicas SQLite (2811–2812)
Base aplicada: 2611. Incremental acumulativo 2611→2812, NO APLICAR todavía.
Cuatro fallos heredados de shard 1 corregidos sin modificar triggers de producción: TestFencedBatchRejectsMissingJournal339 ahora crea reserva sending huérfana legítima sin borrar journal inmutable; TestSendingRecoveryEvidenceReadOnly114 y TestDequeueReplayBarrierSurvivesReopen151 insertan journal unresolved y lo resuelven mediante UPDATE permitido; TestSender947PhysicalCrashCompetingSuccessors prepara una reserva native coherente y libera barrera durable tras SIGKILL mediante evidencia canónica estricta antes de reconciliar.
Validación real: cuatro regresiones PASS x3; las mismas PASS -race x1; go vet SQLite PASS. Suite SQLite completa intentada pero excedió timeout de ejecución; no declararla PASS. No cambios de producción en este corte.
Estimación histórica 82% implementado / 18% pendiente; E2E reales 0/46. Pendientes: suite SQLite global por shards, cierre PX1.1/PX1.2/PX1.3/PX6.1, finality/reorg transversal, reservas v0 integral y E2E blockchain real. Próxima tarea: ejecutar shards SQLite con logs y reparar defectos concretos; ampliar aceptación funcional PX6.1.

## Corte 2815 — iteraciones 2813–2815
Base aplicada 2611; acumulativo 2611→2815 NO APLICAR. Se ejecutaron shards determinísticos SQLite 0–3 de 32: PASS (55+55+54+36=200 pruebas asignadas). Se corrigieron regresiones de pruebas antiguas de identidad inmutable, resolución histórica, payload vacío y pruebas de integridad terminal, respetando triggers de producción. Los casos focalizados corregidos PASS x3; go vet SQLite PASS. No se modificó código de producción ni se ejecutó blockchain real. Shards 4–31 pendientes, suite global no certificada. Estimación conservadora 82% implementado/18% pendiente; E2E formales 0/46. Prioridad: terminar shards restantes, corregir defectos reales, aceptación PX6.1 y módulos PX1.1/PX1.2/PX1.3; reservas v0 y finality/reorg transversal.


## Corte 2816 — continuidad acumulativa (NO APLICAR)
Base aplicada: 2611. Se corrigieron tres fixtures históricos SQLite en TestDequeueResolvedReplayAcrossConnections138, TestWatcher651UnresolvedSentJournalAcrossRestart y TestWatcher657JournalMetadataFailClosedAcrossRestart. Los journals resueltos ahora se insertan pendientes y luego se resuelven mediante UPDATE permitido. La prueba de corrupción verifica rechazo por triggers y conservación del hash tras reabrir la base. Pruebas focalizadas x3 PASS. Shard 4/32 PASS (51 tests); shard 5 no terminó dentro del tiempo disponible, shards 5–31 no certificados. No se modificó producción. Avance histórico 82% / 18%; E2E 0/46. Próxima tarea: terminar shards 5–31 y aceptación PX6.1, PX1.1/PX1.2/PX1.3, finality/reorg y v0. No solicitar aplicación.


## Corte 2818 — iteraciones 2817–2818 (NO APLICAR)
Base aplicada 2611; acumulativo anterior 2816. Iteracion 2817: grupo SQLite 5/32 PASS (41 tests). Corregidos fixtures de cierre de conexion con broadcast RPC activo (Close debe rechazar), corrupcion del payload firmado (trigger inmutable) y metadatos del journal (trigger inmutable); sin relajar restricciones. Iteracion 2818: grupo SQLite 6/32 PASS (45 tests). Corregidos fixtures de preflight (mutacion timestamp rechazada, inventario valido continua) y de journal historico resuelto (insertar pendiente y luego UPDATE de resolucion). go vet SQLite PASS. Intento de -race focalizado no termino por timeout; NO certificado. Grupo 7/32 FAIL, diez escenarios historicos aun por adaptar (cierre con RPC activo, journals resueltos insertados directamente, mutaciones de identidad). Grupos 7-31 pendientes; suite global y E2E 0/46 pendientes. Proxima tarea: corregir grupo 7 sin debilitar triggers y avanzar grupos 8-31, despues PX6.1/PX1.1/PX1.2/PX1.3 y finality/reorg. Avance historico 82% implementado / 18% pendiente. No solicitar aplicacion.


## Corte 2822 (iteraciones internas 2819-2822)
Base aplicada: 2611. Incremental acumulativo previo: 2818. Iter2819: grupo SQLite 7 reprodujo 11 fallos historicos; se corrigieron fixtures de journals resueltos y watcher. Iter2820: se corrigieron fechas nanosegundo, muchos journals historicos y proteccion de identidad inmutable. Iter2821: grupo 7/32 PASS (47 pruebas); Close con RPC activo se comprueba como rechazo seguro. Iter2822: grupo 8/32 PASS (44 pruebas), se adaptaron pruebas de review a triggers de inmutabilidad. Grupo 9/32 FAIL (47 pruebas): SIGKILL/recovery RPC barrier, fechas/tipos historicos, preflight de journal y watcher signed bytes; no declarar suite completa PASS. Grupos 0-8 PASS (9/32), grupos 9-31 pendientes. Sin modificaciones de produccion en este corte; ajustes de fixtures/regresiones exclusivamente. Go E2E reales 0/46. Avance historico 82% implementado / 18% pendiente, no recalibrado. No solicitar aplicar el ZIP; continuar iterando sobre base 2611. Proxima tarea: corregir grupo 9, avanzar grupos 10-31 y cerrar contratos PX1.1/PX1.2/PX1.3/PX6.1, finality/reorg y reservas v0.


### Continuidad corte 2852 (26/11/2026)
Base aplicada 2822. Delta acumulativo 2823-2852 NO APLICAR. Iter2851 grupo SQLite 31 PASS (53). Iter2852 verificacion parcial 0-10 PASS, sin 32/32 consecutivo por limite temporal. Sin cambios de produccion. Global historico 82%/18%, E2E 0/46. Siguiente: completar shards 11-31, go vet, reservas v0, finality/reorg, PX1.1/PX1.2/PX1.3/PX6.1 y ACK externo.


## Corte 2998 — reconciliación HTTP JSON-RPC (iteraciones 2993–2998)

- Base aplicada por el usuario: **2822**. Incremental acumulativo pendiente: **2823–2998**. No aplicar hasta indicación de cierre.
- 2993: `InspectSignedAttempt` sobre `ethclient` HTTP: finality con dos confirmaciones y observación pendiente con una.
- 2994: reorg canónico simulado por cambio de encabezado, rechazo de finality y recuperación.
- 2995: caída HTTP del recibo, `null` (NotFound) y recuperación sin certificar el pago indebidamente.
- 2996: `InspectPersistedPayout` integral por HTTP valida hash, firma, nonce, chainID y profundidad.
- 2997: interrupción RPC y ausencia temporal de recibo no autorizan resolución; recuperación verificada.
- 2998: reorg tardío durante la segunda fase de validación del pago persistido se rechaza; recuperación verificada.
- Archivo de pruebas: `cmd/scavium-faucet/internal/chain/signed_reconciliation_http_iter2993_test.go`.
- Evidencia real: `go test -count=3 -run 'Test(SignedRecovery299[345]|PersistedRecovery299[678])' ./cmd/scavium-faucet/internal/chain` PASS.
- Suites completas `chain` y `worker` PASS; `go vet` en ambos PASS.
- **No se modificó producción en esta ronda.** Pruebas HTTP sobre servidor controlado, no nodo EVM real.
- Estimación histórica no recalculada: 82% implementado / 18% pendiente; 0/46 contratos E2E certificados formalmente.
- Próximo trabajo: integración de reconciliación del watcher con el journal SQLite y ACK de worker, nodo EVM controlado, PX1.3, PX6.1 y suite SQLite completa.

## Actualizacion del corte 3001 (prevalece sobre referencias anteriores)
- Base aplicada por el usuario: 2822. Incremental acumulativo pendiente de aplicar: 2823-3001. No solicitar aplicacion todavia.
- Hitos 2999-3001: watcher de produccion, SQLite y RPC HTTP real con nodo controlado; escenarios de confirmacion canonica, reorg, recibo ausente, caida RPC y recuperacion posterior. Test `watcher_http_endtoend_iter2999_test.go`.
- Pruebas focalizadas repetidas 3 veces PASS; suites completas `chain` y `worker` PASS; `go vet` de `chain`, `worker`, `store/sqlite` PASS.
- No hubo cambios de produccion ni pruebas con nodo EVM externo en 2999-3001; no declarar certificacion de finality real. SQLite completo no ejecutado.
- Avance historico no recalculado: 82% implementado, 18% pendiente; 0/46 contratos E2E formalmente certificados.
- Proxima tarea: integrar y certificar reconciliador + watcher + journal + ACK en mismo recorrido y reinicios; pruebas de nodo EVM controlado, suite SQLite completa, PX1.3 historico y PX6.1 aceptacion.
- Conservar siempre el trio prompt maestro, handoff y proxima tarea, ademas de auditoria estatica.

## ACTUALIZACION VIGENTE - CORTE 3004 (prevalece sobre cortes anteriores)
Base aplicada 2822. Incremental acumulativo 2823-3004 PENDIENTE, no aplicar. Iter3002-3004: test integral worker + firma + SQLite journal + RPC HTTP controlado + ACK + watcher, reorg simulado, outage, reapertura SQLite, integridad del testigo firmado y ciclo posterior idempotente. Tres repeticiones PASS, go vet SQLite PASS. Sin cambios de produccion en esta ronda. No se ejecuto SQLite completo ni nodo EVM real. 0/46 E2E certificados. Estimacion historica 82%/18%. Proxima prioridad: cerrar certificacion integral con nodo EVM controlado real y PX1.3/PX6.1; actualizar siempre los tres documentos tradicionales y la auditoria estatica.


## Corte 3018 - iteraciones 3016 a 3018 (26 noviembre 2026)
- Iter3016: en `AuditConfirmedCanonicalPage2939`, una respuesta RPC con TxHash distinto del solicitado se clasifica `rpc_unavailable`, no `changed_receipt`; el cursor no avanza y no se generan alertas falsas.
- Iter3017: respuesta contradictoria `(receipt != nil, ethereum.NotFound)` se clasifica `rpc_unavailable`; se conserva el cursor.
- Iter3018: regresion de `ethereum.NotFound` sin recibo; permanece `missing_receipt` con alerta durable.
- Evidencia: `go test -count=3` sobre los tests nuevos y regresiones focalizadas PASS; `go vet` SQLite PASS; `scripts/verify-impl26-iter3014-acceptance.sh` 5/5 PASS.
- Limitaciones: suite SQLite integral y 46 contratos E2E NO certificados. Sin pruebas sobre nodo EVM externo. No se considera cerrado PX1.3/PX6.1.
- Base aplicada 2822; incremental acumulativo 2823-3018, NO APLICAR. Estimacion historica 82%/18%, no recalibrada.
- Siguiente: priorizar PX1.3 snapshots historicos y PX6.1 aceptacion integral, certificacion E2E y finality/reorg en nodo controlado, con autorizacion antes de pruebas reales con fondos.


# ACTUALIZACION VIGENTE CORTE 3020 (prevalece sobre referencias historicas)

# SCAVIUM Faucet Impl26 - corte 3020

Base aplicada: 2822. Diferencial acumulativo NO aplicado: 2823-3020.

## Hitos implementados
- 3019: revalidacion transaccional de identidad exacta de confirmaciones inspeccionadas despues de RPC, antes de persistir alertas y cursor. Eliminar o alterar hash/altura durante RPC aborta sin efectos.
- 3020: revalidacion transaccional del checkpoint despues del RPC, para evitar reset silencioso cuando desaparece durante la consulta.

## Evidencia local ejecutada
- `go test ./cmd/scavium-faucet/internal/store/sqlite -run 'TestCanonical(3019|3020|3013|3015|3012|2942|2943|2976)' -count=3 -timeout 180s`: PASS.
- `go test ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/worker -timeout 180s`: PASS.
- `go vet ./cmd/scavium-faucet/internal/store/sqlite ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/worker`: PASS.
- Go 1.23.2, GOMODCACHE offline, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local.

## Limitaciones y proxima tarea
- No se ejecuto suite SQLite completa ni EVM real. No se certificaron los 46 contratos E2E.
- PX1.3 baseline historico, PX6.1 aceptacion integral, finality/reorg con nodo EVM, crash/Commit y certificaciones siguen pendientes.
- Estimacion historica sin recalibrar: 82% implementado / 18% pendiente, 0/46 E2E.
- No pedir aplicar hasta cierre amplio. Priorizar PX1.3/PX6.1 y pruebas integrales, no ajustes RPC aislados.

## Continuidad posterior al corte aplicado 3020: iteraciones 3021–3022

El usuario aplicó y confirmó corte 3020, commit correctivo `567d608`, árbol Git limpio. Se reinició incremental desde 3021. PX6.1: manifiesto de aceptación offline ligado al fingerprint del código/entorno/paquetes y SHA-256 de evidencias; integración con runner 1576 y pruebas adversariales 3022 PASS, regresión gate 1581 PASS. Ver `impl26-iter3021-3022-continuity.md` y auditoría estática. Aún **no aplicar** incremental 3021–3022. No se ejecutó suite integral, EVM externo ni 46 E2E; PX1.3 y PX6.1 siguen abiertos. Estimación histórica 82%/18%, 0/46 E2E. Próxima iteración 3023: baseline histórico PX1.3 y cierre funcional más amplio.


## Corte 3024 — endurecimiento PX6.1 (acumulado 3021–3024, base 3020)

- **3023:** la auditoría adversarial detectó que `acceptance.pass` era requisito de presencia pero no estaba incluido en los hashes del manifiesto; se incorporó al inventario obligatorio y se corrigió el orden de publicación (primero PASS, después manifiesto). Una alteración posterior del marcador ahora invalida la verificación. Se detectó también que los symlinks anidados podían omitirse silenciosamente en el recorrido de evidencia; se sustituyó por recorrido explícito sin seguir enlaces y con rechazo de enlaces a cualquier profundidad, incluidos directorios. Se rechazan archivos no regulares en las etapas.
- **3024:** pruebas adversariales extendidas: mutación de `acceptance.pass`, symlink de directorio anidado, además de los casos 3022; PASS. Regresiones `verify-impl26-iter1581-full-acceptance-gate-test.py` PASS y `verify-impl26-iter1580-acceptance-snapshot-test.py` PASS; `bash -n` y compilación Python PASS.
- **Alcance:** protección de evidencias offline de PX6.1, no certificación EVM real, no ejecución integral normal/race, ni cierre PX1.3. Los 46 E2E siguen sin certificarse. Estimación histórica 82%/18%, sin recálculo; no aplicar todavía.
- **Próxima tarea:** robustecer la invariancia de snapshots históricos PX1.3 con baseline reproducible y pruebas negativas; después consolidar aceptación integral PX6.1 sin elevar resultados parciales a certificación.

## Corte 3026 — iteraciones 3025–3026 (acumulativo 3021–3026, base aplicada 3020)

- **3025 / PX6.1:** fingerprint de aceptación 1580 endurecido para rechazar symlinks de fuente (incluidos rotos y directorios) y entradas no regulares; lectura con `O_NOFOLLOW` y `fstat` para no seguir un enlace reemplazado antes de abrir. Pruebas negativas de tres variantes y regresiones PASS.
- **3026 / PX1.3:** el comparador histórico 2903 rechaza symlinks en árbol fuente y entradas ZIP de tipo enlace/no regular; exige `go.mod` y `go.sum` además de `cmd/`, para evitar promover fixtures incompletos a evidencia histórica. Pruebas adversariales 2904 PASS.
- **Pruebas ejecutadas:** `python3 scripts/verify-impl26-iter2904-px13-historical-diff-test.py`, `python3 scripts/verify-impl26-iter1580-acceptance-snapshot-test.py`, `python3 scripts/verify-impl26-iter1581-full-acceptance-gate-test.py`, `python3 scripts/verify-impl26-iter3022-acceptance-attestation-test.py`: PASS. Sin suite Go integral ni EVM real.
- **Limitación crítica:** PX1.3 no certificado porque faltan los dos snapshots completos originales que delimitan el cambio documental de PhaseX.1. PX6.1 tampoco certificado hasta ejecución integral normal/race. 0/46 E2E certificados. 82%/18% son estimaciones históricas sin recalibrar.
- **Pendiente:** verificar snapshots históricos auténticos, cerrar semántica PX1.1/PX1.2, aceptación integral PX6.1, crash SQLite Commit, RPC/journal/ACK multiproceso, finality/reorg y certificación E2E. No aplicar aún.

## Actualización de continuidad 3029 (sin cambiar base aplicada 3020)

# Implementación 26 — iteraciones 3027–3029 (base aplicada 3020)

## 3027 — PX1.3, lectura de snapshots históricos
- El comparador 2903 rechaza un directorio raíz simbólico y entradas no regulares del árbol (incluidos FIFO), además de los enlaces internos previamente cubiertos.
- La lectura de cada archivo usa `O_NOFOLLOW` y `fstat` para rechazar una sustitución por enlace o entrada especial entre el inventario y la apertura; calcula SHA-256 por streaming.
- Se rechazan nombres ZIP con separador Windows (`\`) o segmentos vacíos/`.`/`..`, para evitar rutas ambiguas en comparaciones entre plataformas.

## 3028 — PX6.1, manifiesto de aceptación
- `verify` rechaza manifiestos simbólicos o no regulares, también si la sustitución ocurre durante la apertura (`O_NOFOLLOW` + `fstat`).
- Se preserva el esquema y los hashes existentes; no se convierte la aceptación offline en certificación EVM real.

## 3029 — pruebas adversariales y cierre documental
- Ampliados los tests 2904 con raíz simbólica, FIFO y ruta ZIP Windows; ampliados los tests 3022 con manifiesto simbólico y JSON corrupto.
- Pruebas focalizadas: tests 2904, 3022, 1580 y 1581 PASS; sintaxis Python y Bash PASS.
- No se ejecutaron tests Go integrales ni race ni EVM real. PX1.3 continúa **sin certificar**: se requieren los snapshots históricos completos originales de antes/después de PhaseX.1, no el delta 3021–3029.
- PX6.1 continúa **sin certificar** hasta ejecución integral normal/race y revisión de evidencias; 0/46 E2E formales certificados.
- Porcentajes históricos: global 82% / pendiente 18%; avance X.5 no recalculado sin matriz de evidencia.
- No aplicar todavía: el incremental 3021–3029 es acumulativo desde 3020, pendiente cierre funcional amplio.

## Actualización de continuidad posterior al corte 3020: 3030–3034


## Corte 3034 — PX1.3/PX6.1, iteraciones 3030–3034 (base aplicada 3020)

- **3030 / PX6.1:** el manifiesto ahora inventaría todos los archivos de la carpeta de aceptación, no solo etapas preseleccionadas. Así, archivos de evidencia añadidos o eliminados invalidan la atestación. El propio manifiesto se excluye para evitar autorreferencia.
- **3031 / PX6.1:** los archivos se abren con `O_NOFOLLOW`, se comprueban mediante `fstat` y se calculan sus SHA-256 por streaming; se rechazan symlinks y entradas especiales fuera de las etapas obligatorias.
- **3032 / PX6.1:** se rechaza un marcador `acceptance.pass` cuyo contenido no comience con la firma textual emitida por el ejecutor 1576. Esto no sustituye la verificación de etapas ni certifica los 46 contratos.
- **3033 / PX1.3:** el comparador histórico valida también las rutas y tipos de entradas de directorio de los ZIP, evitando que nombres como `cmd/../` queden ignorados.
- **3034 / regresiones y cierre documental:** se extendieron los tests adversariales para evidencia adicional, symlink fuera de etapas y directorios ZIP ambiguos. Se corrigió el fixture del test para el inventario completo. Tests 2904, 3022, 1580 y 1581 PASS; compilación Python y sintaxis Bash PASS.
- **Límites:** no se ejecutó aceptación integral Go normal/race ni EVM real. PX1.3 sigue sin certificar sin snapshots originales completos; PX6.1 sigue sin certificar sin ejecución integral. Certificaciones E2E formales 0/46. Estimación global histórica 82% / pendiente 18%; X.5 sin porcentaje verificable actualizado.
- **Entrega:** incremental acumulativo 3021–3034 sobre corte 3020. No aplicar todavía; continuar cerrando bloques.

## Actualización incremental 3039 (sin aplicar)


## Corte 3039 — PX6.1, iteraciones 3035–3039 (base aplicada 3020)

- **3035:** el marcador `acceptance.pass` debe coincidir exactamente con la ruta de la ejecución que se atesta. Se rechaza la reutilización de un marcador de otra ejecución.
- **3036:** el manifiesto incorpora el inventario de directorios de evidencia, incluso vacíos; agregar o quitar directorios después de publicar invalida la verificación.
- **3037:** lectura acotada del marcador mediante descriptor con `O_NOFOLLOW` y `fstat`, rechazo de bytes sobrantes y entradas no regulares.
- **3038:** validación estricta del conjunto de campos del manifiesto para impedir atributos de certificación ajenos al esquema; pruebas adversariales ampliadas.
- **3039:** regresiones focalizadas PASS: test adversarial 3022, comparador histórico 2904, snapshot 1580, gate de aceptación 1581, `py_compile` y `bash -n`. Sin ejecución integral Go/race ni EVM real.
- **Límites:** PX1.3 sigue sin los dos snapshots históricos originales; PX6.1 no certificado hasta ejecución integral normal/race; E2E formal 0/46. Avance global 82% histórico, pendiente 18%; X.5 no recalculado por falta de matriz verificable.
- **Entrega:** incremental acumulativo 3021–3039 sobre base aplicada 3020. No aplicar todavía.


## Actualización 3040–3042 (no aplicada; base 3020)

# Implementación 26 — continuidad 3040–3042

**Base aplicada:** 3020. **Acumulativo no aplicado:** 3021–3042. **Próxima iteración:** 3043.

- **3040 / PX6.1:** el manifiesto rechaza cambios en `scope` y exige tipos precisos para archivos de ledger, JSONL normal/race y marcador PASS, así como directorios de etapas transversal, multiproceso y owner. Pruebas adversariales de suplantación de archivo/directorio y scope: PASS.
- **3041 / PX6.1:** el ejecutor 1576 ahora instala limpieza `EXIT` tras adquirir el lock. Un error posterior a escribir `acceptance.pass`, incluida la publicación de la atestación, revoca tanto marcador como manifiesto. Regresión de fallo simulado de publicación: PASS.
- **3042 / PX6.1:** ampliación de la regresión para simular fallo en la verificación *después* de publicar; limpieza comprobada. Regresiones focalizadas 1581, 3022, 2904, 1580: PASS. `bash -n`, `py_compile` y CRC del ZIP: PASS.

**Límites:** ninguna suite Go normal/race integral ni blockchain EVM real ejecutada; PX1.3 requiere snapshots originales; 0/46 certificaciones E2E. La atestación offline no prueba que el contenido semántico de cada etapa sea correcto por sí mismo. Avance histórico 82 % / 18 %; X.5 sin porcentaje actualizado respaldado.

**Pendientes:** cerrar PX1.3 con snapshots auténticos, completar PX1.1/PX1.2, certificar PX6.1 con aceptación integral normal/race, crash SQLite Commit, recuperación multiproceso RPC/journal/ACK, finality/reorg EVM y 46 contratos E2E.

**Aplicación:** NO APLICAR AÚN. Continuar iterando desde 3043, acumulando desde 3020.

## Continuidad incremental 3043–3045 — NO APLICADO

# Implementación 26 — continuidad 3043–3045

**Base aplicada:** 3020. **Acumulativo no aplicado:** 3021–3045. **Próxima iteración:** 3046.

- **3043 / PX6.1:** el verificador rechaza objetos JSON con claves repetidas, incluidas claves anidadas; evita interpretaciones ambiguas de scope, source_sha256 e inventarios.
- **3044 / PX6.1:** validación explícita de tipos, formatos SHA-256, rutas relativas seguras y ausencia de directorios duplicados en el manifiesto.
- **3045 / PX6.1:** regresiones adversariales y cruzadas ejecutadas: attestation 3022, runner 1581, PX1.3 2904, snapshot 1580: PASS. Compilación Python y sintaxis Bash: PASS. No se ejecutó la suite Go integral.

**Límites:** el contenido semántico de las evidencias no está certificado por estos cambios. PX1.3 requiere snapshots históricos auténticos; PX6.1 requiere aceptación normal/race real; SQLite crash/Commit, recuperación multiproceso y finality/reorg EVM real siguen pendientes. 0/46 certificaciones E2E. Avance histórico 82 % / 18 %; X.5 sin cifra nueva verificable.

**Aplicación:** NO APLICAR AÚN. Continuar desde 3046 sobre acumulativo 3021–3045.



## Continuidad acumulativa 3046–3048 (base aplicada 3020)

# Implementación 26 — continuidad 3046–3048

**Base aplicada:** 3020. **Incremental acumulativo NO aplicado:** 3021–3048. **Próxima iteración:** 3049.

- **3046 / PX6.1 (código):** el ejecutor de pruebas Go reanudables (`iter1569`) deja de usar un fingerprint local que seguía enlaces simbólicos y no rechazaba entradas no regulares. Reutiliza el fingerprint canónico `iter1580`, que valida contenido fuente, identidad/entorno Go e inventario de paquetes. Los resultados en caché quedan ligados al mismo criterio que la aceptación integral.
- **3047 / PX6.1 (regresión):** nueva prueba `iter3047` que verifica mutación de código, rechazo de enlaces simbólicos, cambio de inventario de paquetes y cambio de entorno Go. PASS.
- **3048 / revisión:** pruebas focalizadas `iter1580`, `iter1581`, `iter1397`, `iter2904`, `iter3022` y `iter3047`: PASS; `bash -n`: PASS. No se ejecutó suite Go integral, race integral ni certificación EVM externa.

**Importante:** el fingerprint canónico ejecuta `go list ./...`, por lo que la reanudación realiza una comprobación adicional del inventario; es deliberada para evitar reutilización de resultados bajo paquetes diferentes. El cambio no constituye certificación semántica de los contratos E2E.

**Pendientes:** PX1.3 necesita snapshots históricos auténticos; PX6.1 requiere aceptación integral normal/race; PX1.1/PX1.2 requieren evidencias semánticas; crash durante Commit SQLite, recuperación multiproceso RPC/journal/ACK, finality/reorg sobre EVM real y 46 contratos E2E continúan sin certificación formal. Estimación global histórica: 82 % implementado / 18 % pendiente; X.5 sin cifra nueva respaldada.

**Aplicación:** NO APLICAR TODAVÍA. Continuar acumulando sobre 3021–3048 desde base 3020.


### Continuidad posterior al corte aplicado 3020 — iteración 3052 (sin aplicar)

El acumulativo 3021–3052 incluye endurecimiento PX6.1 del fingerprint de activos y scripts de proceso; prueba adversarial 3049 PASS y regresiones focalizadas PASS. Ver `impl26-iter3049-3052-continuity.md` y auditoría estática. La base aplicada sigue siendo 3020. Próxima iteración 3053. No solicitar aplicación ni pruebas integrales todavía; no se certificaron los 46 E2E. Avance histórico global 82% (18% pendiente), X.5 sin recálculo sustentado.


## Continuidad posterior — corte de desarrollo 3055 (no aplicado)

Base aplicada 3020; delta 3021–3055 acumulativo NO APLICADO. Próxima iteración 3056. Se eliminó la allowlist de extensiones del fingerprint PX6.1, con exclusión acotada de runtime en raíz; regresiones 3049, 1580, 3047, 1581, 3022 y 2904 PASS. Detalle en `impl26-iter3053-3055-continuity.md` y auditoría estática. Sin aceptación Go normal/race integral ni certificación EVM. Global histórico 82 % / 18 %; X.5 no recalculado. No aplicar todavía.


## Continuidad posterior — corte de desarrollo 3055 (no aplicado)

Base aplicada 3020; delta 3021–3055 acumulativo NO APLICADO. Próxima iteración 3056. Se eliminó la allowlist de extensiones del fingerprint PX6.1, con exclusión acotada de runtime en raíz; regresiones 3049, 1580, 3047, 1581, 3022 y 2904 PASS. Detalle en `impl26-iter3053-3055-continuity.md` y auditoría estática. Sin aceptación Go normal/race integral ni certificación EVM. Global histórico 82 % / 18 %; X.5 no recalculado. No aplicar todavía.

## Impl26/3056–3059 — aceptación funcional RPC controlado (corte no aplicado)

**Base aplicada:** 3020. **Delta acumulativo no aplicado:** 3021–3059. **Próxima iteración:** 3060.

- 3056: validador JSON de eventos `go test` con identidad exacta de paquete y de 11 tests RPC/SQLite; exige 3 RUN/PASS por test, paquete PASS terminal, rechaza cero tests, fallos, eventos extraños y logs truncados.
- 3057: regresión adversarial sintética con 18 casos negativos en dos etapas. PASS.
- 3058: integración en `scripts/verify-impl26-iter3014-acceptance.sh`, preservando `-count=3` y generando JSONL + manifiesto de testigos por etapa.
- 3059: ejecución real offline `go test` de ambas etapas y ejecución completa del script 3014: PASS sqlite-rpc-reorg, sqlite-worker-watcher, chain-suite, worker-suite y vet. Entorno Go 1.23.2, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local, GOMODCACHE offline.

**Alcance:** 11 tests seleccionados, 3 ejecuciones cada uno, sin red EVM externa. El script 3014 no certifica los 46 E2E ni reemplaza la aceptación integral `go test ./...`/race. PX1.3 aún requiere snapshots históricos auténticos; PX1.1/PX1.2 evidencia semántica, PX6.1 normal/race, crash SQLite Commit y finality/reorg real siguen pendientes.

**Estado:** 82 % global / 18 % pendiente (estimación histórica, no recalibrada). X.5 sin porcentaje verificado. **NO APLICAR TODAVÍA.**


## Impl26 3065-3068 - Evidencia de crash/Commit (acumulativo NO aplicado)

3065: el parser de testigos SQLite exige inicio de paquete, orden activo RUN/PASS, cierre sin tests activos y rechaza claves JSON duplicadas. Reprocesamiento del JSONL real de 3063: 6 testigos x 3 repeticiones, PASS. 3066: siete pruebas adversariales nuevas PASS, junto con las diez anteriores. 3067: intento -race focalizado no concluyente por tiempo de compilacion; NO CERTIFICADO. 3068: comprobaciones de sintaxis y empaquetado. No hay certificacion de power-loss, EVM real ni de los 46 E2E. Base aplicada 3020, delta 3021-3068 no aplicado; proxima iteracion 3069. Avance global historico 82%/18%; X.5 no recalculado.

## Actualizacion de continuidad 3069-3073 (delta NO aplicado)

# Impl26 - continuidad 3069-3073

Base aplicada: 3020. Delta acumulativo NO aplicado: 3021-3073. Proxima iteracion: 3074.

- 3069: ejecucion real `go test -race` focalizada TestFence2913MultiProcessSingleWinner: PASS (2.425 s).
- 3070: seis testigos crash/Commit, fencing, SIGKILL y ACK ejecutados dos veces con `-race`: 12/12 PASS, paquete SQLite PASS (17.576 s). Evidencia local: crash3069-race.jsonl y crash3069-race.witness.json (no incluidos en ZIP incremental).
- 3071: parser JSONL rechaza subtests huerfanos, incompletos, duplicados, sin padre activo, y padres que finalizan con hijos activos. Cinco escenarios adversariales nuevos PASS, junto a 17 previos. Revalidacion del JSONL real de race: PASS.
- 3072: ejecutor crash-witness admite `IMPL26_RACE=1` y `IMPL26_COUNT=1..20`, exige testigos nominales por repeticion. Ejecucion real del script con race y count=2: 12/12 PASS.
- 3073: auditoria documental, verificacion de sintaxis y ZIP acumulativo 3021-3073 desde 3020.

Limites: certificacion `-race` focalizada, NO integral. No prueba perdida fisica de energia, EVM externo ni 46 contratos E2E. PX1.3 requiere snapshots historicos autenticos. PX6.1 aceptacion normal/race integral pendiente. PX1.1/PX1.2 pendientes. Avance global historico 82%/18%; X.5 no recalculado. No aplicar todavia.


## Continuidad 3074-3078 (delta NO aplicado)

# Impl26 - continuidad 3074-3078

Base aplicada: 3020. Delta acumulativo NO aplicado: 3021-3078. Proxima iteracion: 3079.

- 3074: perfil `extended` de seis testigos SQLite independientes: ACK2427, ACK2602, ACK2301, ACK2304, Broadcast2720 y Broadcast2932. Reutiliza el validador de ciclo de vida JSONL y mantiene el perfil `core` anterior.
- 3075: aislamiento de perfiles y tres pruebas negativas adicionales (evidencia del perfil equivocado, testigo ausente y testigo duplicado); 22 escenarios anteriores y tres nuevos PASS.
- 3076: ejecucion real de los seis testigos extended con `-race -count=1`: 6/6 PASS. JSONL y witness locales no se distribuyen en el delta.
- 3077: intento de repetir extended con `-race -count=2` excedio el tiempo disponible, sin cierre de paquete: NO CERTIFICADO. El posterior core no se ejecuto debido al timeout.
- 3078: limpieza preventiva del manifiesto de exito antes de cada intento para impedir reutilizacion de atestacion obsoleta tras error/interrupcion; regresiones Python y Bash PASS, revalidacion del JSONL 3076 PASS.

Limites: no se ejecutaron suites Go integrales ni EVM externo. PX1.3 sigue requiriendo snapshots historicos originales; PX6.1 aceptacion integral pendiente. SQLite power-loss real y 46 E2E no certificados. Global historico 82% / 18%; X.5 sin medicion nueva. NO APLICAR TODAVIA.


## Continuidad 3079-3080 (delta NO aplicado)

# Impl26 - continuidad 3079-3080

Base aplicada: 3020. Delta acumulativo NO aplicado: 3021-3080. Proxima iteracion: 3081.

- 3079: perfil `combined` para los 12 testigos core+extended en una unica invocacion Go; verificador JSONL acepta `--profile combined` y exige los 12 nombres sin duplicados. Regresiones de perfiles incompletos PASS.
- 3080: auditoria de ejecucion. `python3 scripts/verify-impl26-iter3062-crash-witness-test.py` PASS (incluye escenarios previos y nuevos), `bash -n` PASS. Ejecucion real del perfil combined con `IMPL26_RACE=1 IMPL26_COUNT=1` iniciada; NO CONCLUYENTE por timeout externo durante `TestVersionedPrepare2596And2597CrashBoundary/precommit`. No se genero `crash.witness.json` ni se considera aprobado el grupo combinado. Los testigos anteriores mantienen su evidencia focalizada independiente.

Limites: no se ejecutaron suites Go integrales ni EVM externo. PX1.3 requiere snapshots historicos autenticos; PX6.1 aceptacion normal/race integral pendiente. SQLite power-loss real y 46 E2E no certificados. Global historico 82%/18%; X.5 no recalculado. NO APLICAR TODAVIA.


## Continuidad 3081-3086 (delta NO aplicado)

# Impl26 - continuidad 3081-3086

Base aplicada: 3020. Delta acumulativo NO aplicado: 3021-3086. Proxima iteracion: 3087.

- 3081: reejecucion aislada real `go test -race` de `TestVersionedPrepare2596And2597CrashBoundary` PASS (Go 1.813s). El corte 3080 combinado habia sido inconcluso, no un fallo reproducible de esta prueba aislada.
- 3082: ejecucion real del perfil `combined` con `IMPL26_RACE=1`, `IMPL26_COUNT=1`, doce testigos SQLite y multiproceso. JSONL Go registra 12 RUN/PASS y PASS del paquete (Go 34.338s); verificador `--profile combined --repetitions 1` PASS. La espera de la herramienta externa termino con timeout, pero se verificaron el JSONL completo, su PASS final y el manifiesto generado. Certificacion SOLO focalizada offline.
- 3083: manifiesto incluye SHA-256 de los bytes exactos del JSONL, perfil y modo race; se elimina la ambiguedad entre ejecuciones.
- 3084: publicacion atomica del manifiesto via archivo temporal, fsync y os.replace, sin exponer JSON parcial.
- 3085: nuevo modo `--check-manifest` que revalida JSONL y manifiesto; prueba adversarial nueva verifica alteracion de evidencia, perfil, race, count y hash. PASS. Regresiones anteriores del parser PASS.
- 3086: empaquetado incremental acumulativo y auditoria estatica; no se ejecutaron suites Go integrales ni EVM externo.

Limites: doce testigos con -race no certifican durabilidad frente a power-loss real, todo SQLite ni 46 E2E. PX1.3 sigue requiriendo snapshots historicos originales; PX6.1 aceptacion integral normal/race pendiente; PX1.1/PX1.2 semantica pendiente. Global historico 82%/18%; X.5 no recalculado. NO APLICAR TODAVIA.



## Continuidad desde 3086 - corte incremental 3092 (NO aplicado)

# SCAVIUM Faucet - Implementacion 26 - continuidad 3087-3092

Base aplicada: 3020. Incremental acumulativo NO aplicado: 3021-3092. Proxima iteracion: 3093.

- 3087: intento de `go test -count=1` sobre SQLite completo; ejecucion excedio el tiempo del entorno y se cancelo. **NO CERTIFICADO**. El runner de testigos ahora revoca el manifiesto anterior y limpia JSONL/stderr obsoletos antes de iniciar una nueva ejecucion.
- 3088: `trap EXIT/INT/TERM` para revocar PASS si Go, el parser o la publicacion fallan; un nuevo intento fallido no puede conservar un PASS anterior.
- 3089: el parser de testigos rechaza enlaces simbolicos para JSONL, manifiesto consultado y destino publicado, ademas de directorio de publicacion simbolico.
- 3090: nueva prueba de integracion del runner con un binario Go simulado, cubriendo exito, error de Go, JSONL invalido, rechazo de enlace simbolico y revocacion de PASS. PASS.
- 3091: ampliacion adversarial de `verify-impl26-iter3085-crash-attestation-test.py` para enlaces simbolicos; PASS. Revalidacion del JSONL real de 3082, 12 testigos combinados con -race: PASS (evidencia previa, NO nueva ejecucion).
- 3092: ejecucion real `go test -race -count=1 -run '^TestFence2913MultiProcessSingleWinner$'` SQLite: PASS (2.381 s); regresiones del parser, manifiesto, runner, bash -n y py_compile PASS. Empaquetado incremental y auditoria.

**Limites**: la suite SQLite completa NO concluyo; PX6.1 integral normal/race sigue pendiente. PX1.3 requiere snapshots historicos originales. PX1.1/PX1.2 requieren evidencia semantica. Nodo EVM real y 46 contratos E2E sin certificar. No atribuir la regresion con Go simulado a un test real de SQLite. Avance historico 82% / 18% sin recalibrar. X.5 sin porcentaje verificable. NO APLICAR TODAVIA.


## Continuidad 3093-3097 (NO aplicado)

# SCAVIUM Faucet - Impl26 continuidad 3093-3097

Base aplicada 3020. Delta acumulativo NO aplicado 3021-3097. Proxima iteracion 3098.

- 3093: cuatro pruebas funcionales nuevas de SQLite recovery (ACK2450, ACK2440, ACK2423 y Broadcast2929), go test -race -count=1 PASS (5.924s).
- 3094: runner de testigos rechaza symlinks en cualquier componente de directorio destino, ademas de enlaces directos. Se evita escribir evidencia a traves de ancestros redirigidos.
- 3095: regresiones nuevas con symlink de directorio intermedio, ruta con '..' y directorio usado como crash.jsonl; PASS con Go simulado. Las regresiones de parser y manifiesto tambien PASS. No confundir fake Go con prueba funcional.
- 3096: seis pruebas adicionales de recuperacion de broadcast (2698, 2699, 2701, 2702, 2705, 2706) con -race PASS (2.694s). Total 10 escenarios funcionales adicionales con -race en este corte.
- 3097: auditoria estatica y ZIP acumulativo con integridad CRC y verificacion byte a byte.

Limitaciones: 1653 funciones Test en 909 archivos SQLite, por lo que la suite integral NO esta certificada. PX6.1 normal/race integral pendiente, PX1.3 snapshots historicos autenticos pendientes, PX1.1/PX1.2 semantica pendiente, EVM real pendiente, 0/46 E2E formales. Global historico 82% / 18% sin recalibrar. X.5 sin porcentaje verificable. NO APLICAR TODAVIA.


## Iteraciones 3098-3102 - SQLite batches reproducibles

Se extendio el script existente `scripts/verify-impl26-sqlite-batches-iter2015.sh` para modo race optativo, reanudacion con huella de codigo+toolchain+parametros y publicacion atomica del marcador por lote. Evidencia real: 2 pruebas normal PASS, repeticion SKIP valida; 2 pruebas race PASS, repeticion SKIP valida; cambio de timeout invalida marcador y ejecuta de nuevo PASS. No confundir con certificacion de 1653 pruebas. La ejecucion integral se difiere expresamente al entorno del usuario cuando corresponda aplicar. Ver `docs/scavium-faucet/impl26-iter3098-3102-continuity.md`. Global historico 82%, X.5 no medido.


## Continuidad Impl26 3103-3106
# SCAVIUM Faucet - Impl26 iteraciones 3103-3106

Base aplicada 3020; acumulativo no aplicado 3021-3106.

- 3103: el marcador de lotes SQLite ahora contiene SHA-256 del log; no se reutiliza sin log valido. Prueba real SQLite lote 1/1653 PASS.
- 3104: la huella incorpora el propio script ejecutor. Prueba real de reanudacion: SKIP de lote aprobado PASS.
- 3105: alteracion deliberada del log; reanudacion invalido el marcador y reejecuto el test (PASS); tercera ejecucion SKIP con log renovado (PASS).
- 3106: auditoria y empaquetado acumulativo. La suite SQLite integral no se ejecuto. El usuario se ofrecio a correrla cuando corresponda aplicar.

Pendiente: PX6.1 integral normal/race, SQLite integral normal/race, PX1.3 snapshots historicos, PX1.1/PX1.2 semantica, EVM finality/reorg real, 46 E2E formales. Global historico 82%/18%; X.5 no cuantificado. NO APLICAR TODAVIA.


## Actualización iter3109

Base aplicada 3020; acumulativo 3021–3109 pendiente de aplicación. Se agregó revocación de PASS ante mutación de archivos Go durante la ejecución de un lote SQLite y prueba adversarial `scripts/verify-impl26-iter3108-sqlite-source-drift-test.sh` PASS. SQLite integral normal/race queda para el entorno del usuario después de autorizar aplicación. Próxima tarea 3110: PX6.1 funcional y reconciliación multiproceso. Global histórico 82%, pendiente 18%; X.5 sin cifra verificable.

### Actualización Impl26 3110–3114

Base aplicada **3020**; acumulativo sin aplicar **3021–3114**. Se corrigió una ventana TOCTOU funcional en `worker.processBatch`: auditoría canónica post-reserva y antes de `Sender.Send`, después de recuperación confirmada. Fallo/cancelación bloquean el envío conservando la reserva para reconciliación. Suite completa del paquete `worker` PASS normal y `-race -count=3`; `go vet` PASS. Evidencia y cambios detallados en `impl26-iter3110-3114-continuity.md` y auditoría estática. No ejecutar ni exigir SQLite integral hasta que se indique aplicar; el usuario acordó ejecutarla. Pendientes PX6.1, PX1.3, PX1.1/PX1.2, EVM finality/reorg, E2E 0/46. Avance global histórico 82%, pendiente 18%; X.5 no cuantificado. Próximo hito 3115. **NO APLICAR TODAVÍA**.


## Impl26 iteraciones 3115-3117 — identidad durable y procedencia en reservas malformadas

- 3115: el worker protege una identidad durable cuando el adaptador devuelve dos snapshots con el mismo ID pero distintas CampaignID/InvitationCode, aun cuando coincidan los datos economicos. Pruebas unitarias para ambas diferencias y ambos ordenes PASS.
- 3116: prueba funcional de cleanup con adaptador malformado: la identidad contradictoria no se libera, una reserva independiente valida si se libera, y no ocurre Send ni ACK. Suite worker completa con `go test -race -count=3` PASS. `go vet` del paquete PASS en 3115.
- 3117: auditoria y empaquetado acumulativo. Base aplicada 3020; incremental 3021-3117 no aplicado. SQLite integral normal/race diferida al entorno del usuario cuando se autorice aplicar.
- Pendientes: PX6.1 aceptacion integral, PX1.3 snapshots historicos autenticos, PX1.1/PX1.2 evidencia semantica, EVM finality/reorg real, 46 E2E formales. Global historico 82%/18%; X.5 no cuantificado. No declarar certificacion integral. NO APLICAR TODAVIA.


## Continuidad Impl26/3118–3121
Corte acumulativo 3021–3121, base aplicada 3020. Nuevos controles funcionales del worker: identidad de reintento/creación contradictoria y contador negativo bloquean envío/liberación insegura. Pruebas `go test -race -count=3` y `go vet` del paquete worker PASS. No aplicar aún. Próxima iteración 3122; SQLite integral a ejecutar por el usuario cuando se acuerde aplicar. Global histórico 82%, X.5 sin medición nueva. Ver `impl26-iter3118-3121-continuity.md`.

## Continuidad Impl26/3122–3124
Base aplicada 3020, incremental acumulativo 3021–3124 no aplicado. Proteccion de revisiones UpdatedAt contradictorias en reservas malformadas. Suite worker normal y race x3 PASS; vet PASS. SQLite integral reservada para entorno del usuario tras autorizar aplicacion. Proxima 3125. Global historico 82%; X.5 sin medicion validada. Ver impl26-iter3122-3124-continuity.md.

## Impl26 iteraciones 3125-3128 — revision temporal durable de reservas
- **3125:** `validUnsentReservation2652` ahora rechaza reservas con `UpdatedAt` anterior a `CreatedAt` cuando ambas fechas estan presentes. El rechazo es fail-closed: no se envia la transaccion ni se libera automaticamente la reserva malformada, para preservar reconciliacion durable.
- **3126:** pruebas de reserva individual y lote malformado con y sin error del adaptador; compatibilidad con timestamps historicos ausentes, fechas iguales y representaciones de zonas horarias distintas del mismo instante.
- **3127:** ejecucion real con Go 1.23.2 offline: `go test -count=1 -timeout=90s ./cmd/scavium-faucet/internal/worker` PASS, `go test -race -count=3 -timeout=120s ./cmd/scavium-faucet/internal/worker` PASS, `go vet ./cmd/scavium-faucet/internal/worker` PASS.
- **3128:** consolidacion de auditoria y ZIP acumulativo desde base aplicada 3020. No se ejecutaron SQLite integral, PX6.1 integral ni los 46 contratos E2E.
- **Pendientes:** SQLite integral normal/race (usuario ejecutara cuando se autorice aplicar), PX6.1 integral, PX1.3 snapshots autenticos, PX1.1/PX1.2 semantica, EVM finality/reorg real y 46 E2E formales. Estimacion historica global 82% implementado/18% pendiente, sin recalibracion; X.5 sin porcentaje verificable. **No aplicar aun**.


## Iteraciones 3132–3135 (corte acumulativo sin aplicar)
- **3132:** Corrección funcional de `validUnsentReservation2652`: rechaza `CreatedAt` y `UpdatedAt` futuros en reservas devueltas por adaptadores. Una reserva con revisión futura no puede autorizar `Send` ni liberación automática; permanece para reconciliación. Se mantienen compatibles las fechas ausentes de registros históricos.
- **3133:** Nuevas pruebas `worker_future_revision_iter3132_test.go` cubren ambos campos, lotes con identidad independiente, error y éxito del adaptador, reserva individual y compatibilidad con fechas históricas. `go test -count=1 -timeout=90s ./cmd/scavium-faucet/internal/worker` PASS.
- **3134:** `go test -race -count=3 -timeout=120s ./cmd/scavium-faucet/internal/worker` PASS; `go vet ./cmd/scavium-faucet/internal/worker` PASS. Go 1.23.2 y cache offline.
- **3135:** Actualización acumulativa de auditoría y de los TRES documentos (prompt maestro, handoff y próxima tarea); ZIP acumulativo desde base aplicada 3020, sin requerir aplicar cortes intermedios.
**Estado:** Base aplicada 3020; incremental 3021–3135 SIN APLICAR. SQLite integral normal/race será ejecutada por el usuario al autorizar aplicación. PX6.1 integral, PX1.3 históricos, PX1.1/PX1.2 semánticos, EVM finality/reorg y 46 E2E siguen pendientes. Global histórico 82%/18% sin recalibrar; X.5 sin porcentaje fiable. NO APLICAR todavía.
**Próxima tarea 3136:** revisión y cierre funcional de las invariantes de reservas, ACK y recuperación, priorizando escenarios con pruebas reales y preparando migración de chat autocontenida.


## Corte 3139 — Iteraciones 3136–3139 (continuidad acumulativa desde 3020)
- 3136: se impide autorizar envío o liberar automáticamente reservas cuyo `NextAttemptAt` sea anterior a `CreatedAt` no nulo; se preserva compatibilidad de campos ausentes.
- 3137: regresiones de compatibilidad y respuestas parciales del adaptador; suite completa `worker` PASS.
- 3138: regresión del camino de reserva única y ejecución `go test -race -count=3 ./cmd/scavium-faucet/internal/worker` PASS; `go vet` del paquete PASS.
- 3139: documentación, auditoría y ZIP incremental acumulativo.
- Base aplicada por usuario: 3020. Acumulativo no aplicado: 3021–3139. NO solicitar aplicación todavía.
- Pendiente: SQLite integral normal/race (a ejecutar por el usuario cuando se indique aplicar); PX6.1 aceptación integral; PX1.3 snapshots históricos auténticos; PX1.1/PX1.2 evidencia semántica; EVM finality/reorg real; 46 contratos E2E sin certificar.
- Porcentaje global histórico 82 % implementado / 18 % pendiente, NO recalibrado; X.5 sin porcentaje justificable.
- Próximo trabajo: inspeccionar y corregir contratos funcionales de recuperación/ACK/PX6.1; preparar handoff autocontenido por tamaño del chat.


## Impl26/3140-3142 — reloj unico de autorizacion y recuperacion (corte 3142)

- Base aplicada: 3020. Incremental acumulativo sin aplicar: 3021-3142.
- 3140: validUnsentReservation2652 delega a validUnsentReservationAt3140(claim, now), evitando lecturas repetidas del reloj durante una misma decision. Prueba determinista de limites temporales, revision futura y compatibilidad legacy.
- 3141: signedReservationIDsAt3141(claims, now) evalua todo lote malformado con un instante comun, en las dos rutas de limpieza. Prueba de orden inverso y limite de nanosegundo. La primera compilacion fallo por una asuncion incorrecta del numero de callsites; se corrigieron ambos y la prueba posterior paso.
- Validacion real: go test -count=1 ./cmd/scavium-faucet/internal/worker PASS; go test -race -count=3 -timeout=120s ./cmd/scavium-faucet/internal/worker PASS; go vet ./cmd/scavium-faucet/internal/worker PASS. Go 1.23.2, dependencias offline.
- Limite: pruebas focalizadas de worker, NO certificacion SQLite integral, PX6.1 integral, EVM real ni E2E (0/46).
- Estado global historico 82% / 18% pendiente; X.5 sin porcentaje medible. No recalibrar sin evidencia integral.
- Proxima tarea 3143: investigar autorizacion/reconciliacion durable y PX6.1, ampliar pruebas de integracion, preparar el corte de migracion de chat; no pedir aplicar el ZIP hasta cierre funcional general. La suite SQLite integral normal/race queda acordada para el entorno del usuario al aplicar.
- Mantener docs de prompt maestro, handoff y proxima tarea, y el audit historico; NO truncar contenido anterior.


## Corte 3145 — continuidad autocontenida (Impl26/3143–3145)

- **Base efectivamente aplicada:** 3020. **ZIP incremental acumulativo NO APLICADO:** 3021–3145. No aplicar aún; no confundir el nombre Corte3020 de archivos heredados con el corte vigente.
- **3143:** prueba nueva `worker_clock_timezone_iter3143_test.go`: fechas `CreatedAt`, `UpdatedAt` y `NextAttemptAt` en zonas horarias diferentes que representan el mismo instante deben ser equivalentes; un cambio real de un nanosegundo en `NextAttemptAt` protege la identidad duplicada. No se modificó la lógica de producción en este corte: la regresión confirma la semántica de `.Equal()` ya implementada.
- **3144:** generación de tres documentos de continuidad con sufijo `Corte3145`, preservando intactos los tres archivos históricos `Corte3020`. La numeración del archivo representa el corte documentado, no la base aplicada.
- **3145:** auditoría estática histórica actualizada y ZIP acumulativo construido a partir del ZIP 3021–3142, agregando únicamente los archivos nuevos y revisados.
- **Pruebas reales:** `go test -count=1 -timeout=120s ./cmd/scavium-faucet/internal/worker` PASS; `go test -race -count=2 -timeout=120s ./cmd/scavium-faucet/internal/worker` PASS; `go vet ./cmd/scavium-faucet/internal/worker` PASS. Go 1.23.2 con dependencias offline. No se ejecutó SQLite integral, aceptación PX6.1 integral ni E2E.
- **Pendientes:** SQLite integral normal/race (usuario la ejecutará tras autorización de aplicación); PX6.1 aceptación integral; PX1.3 snapshots históricos auténticos; PX1.1/PX1.2 evidencia semántica; EVM finality/reorg real; 46 E2E formales (0/46 certificados).
- **Estimación histórica global:** 82% completado / 18% pendiente; no recalibrada. **X.5:** porcentaje no verificable.
- **Próxima tarea 3146:** implementar y probar correcciones funcionales de reconciliación/ACK/PX6.1, evitando iteraciones centradas exclusivamente en verificadores; preparar migración de chat. No pedir aplicación antes de un cierre funcional general.
- **Entorno Go 1.23.2 y dependencias offline del proyecto:** `scavium-go123-dependencies-impl26-v2.zip` con 166 módulos; utilizar `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOSUMDB=off`, `GOMODCACHE` apuntando al caché extraído; no sustituir ni omitir dependencias silenciosamente.


## Corte 3149 — iteraciones reales 3146–3149

- **Base aplicada:** 3020. **Incremental acumulativo NO aplicado:** 3021–3149. El corte anterior no aplicado era 3021–3145.
- **3146:** corrección funcional en `cmd/scavium-faucet/internal/worker/worker.go`: `validUnsentReservationAt3140` rechaza IDs durables con caracteres de control. Una identidad ambigua no autoriza envío ni liberación automática; requiere reconciliación. Primera versión cubría CR/LF/TAB/NUL; suite `worker` normal PASS.
- **3147:** ampliación a todos los caracteres de control Unicode mediante `unicode.IsControl`, incluidos DEL y U+0085. Nuevas regresiones de identidad individual. `go test -race -count=3 ./cmd/scavium-faucet/internal/worker` PASS y `go vet` PASS.
- **3148:** regresión integrada de lote malformado con identidad inválida e identidad independiente válida, con y sin error del adaptador; exige liberar únicamente la identidad independiente, sin ACK ni envío. Regresión de compatibilidad con letras Unicode legítimas. `go test -race -count=3 ./cmd/scavium-faucet/internal/worker` PASS; `go vet` PASS.
- **3149:** auditoría histórica y los tres documentos nuevos por corte, ZIP incremental acumulativo con CRC y verificación byte a byte. No se ejecutaron pruebas SQLite integrales, PX6.1 integral, RPC EVM real ni 46 contratos E2E.
- **Pendientes sin cerrar:** PX6.1 aceptación integral; PX1.3 snapshots auténticos; PX1.1/PX1.2 evidencia semántica; EVM finality/reorg real; SQLite integral normal/race en entorno del usuario cuando se autorice aplicar; E2E formales 0/46.
- **Avance global histórico:** 82% / 18% pendiente, no recalibrado. **X.5:** sin porcentaje independiente verificable.
- **Próxima tarea 3150:** auditar autorización y reconciliación de pagos frente a respuestas contradictorias, realizar correcciones funcionales con pruebas y ampliar evidencia de integración PX6.1. Mantener base aplicada 3020 y ZIP acumulativo 3021–N hasta autorización expresa de aplicación.
- **Entorno Go 1.23.2 y dependencias offline del proyecto:** `scavium-go123-dependencies-impl26-v2.zip`, 166 módulos, `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOSUMDB=off`, `GOMODCACHE` del caché offline. Preservar íntegra la auditoría y documentos anteriores; no confundir corte 3149 con base aplicada 3020.


## Corte 3154 — iteraciones reales 3150–3154

- **Base aplicada:** 3020. **Incremental acumulativo NO aplicado:** 3021–3154; sustituye al 3021–3149 no aplicado. No pedir aplicacion aun.
- **3150:** correccion de produccion en `cmd/scavium-faucet/internal/worker/worker.go`: `validateSenderPayoutEvidence2557` rechaza una transaccion cuya `CreatedAt` precede a la `CreatedAt` durable del reclamo. El rechazo sucede despues de `Send`: nunca ACK ni Fail/requeue, conservar para reconciliacion. Compatibilidad con timestamps legacy ausentes.
- **3151:** regresion integrada `worker_sender_causality_iter3150_test.go`: transaccion anterior, igual y posterior; fechas ausentes de reclamo o transaccion. Suite worker normal PASS.
- **3152:** regresion de zonas horarias equivalentes y limites de un nanosegundo. No compara representaciones de texto sino instantes `time.Time`.
- **3153:** suite worker normal PASS; `go test -race -count=3 -timeout=120s ./cmd/scavium-faucet/internal/worker` PASS; `go vet ./cmd/scavium-faucet/internal/worker` PASS. Go 1.23.2 y dependencias offline. No se ejecuto SQLite integral, EVM real ni PX6.1 integral.
- **3154:** auditoria historica, tres documentos autocontenidos por corte, y ZIP incremental acumulativo con verificacion de integridad y contenido.
- **Pendientes:** PX6.1 aceptacion integral; PX1.3 snapshots historicos autenticos; PX1.1/PX1.2 evidencia semantica; EVM finality/reorg real; SQLite integral normal/race en entorno del usuario al autorizar aplicar; E2E formales 0/46 certificados.
- **Avance global historico:** 82% / 18% pendiente, no recalibrado. **X.5:** sin porcentaje independiente verificable.
- **Proxima tarea 3155:** priorizar cierre funcional amplio de reconciliacion/ACK y PX6.1 con pruebas de integracion; evitar controles triviales aislados. Mantener ZIP acumulativo desde 3021 y base aplicada 3020.
- **Entorno Go 1.23.2 y dependencias offline del proyecto:** `scavium-go123-dependencies-impl26-v2.zip` con 166 modulos; `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOSUMDB=off`, `GOMODCACHE` del cache offline. Preservar auditoria y todos los documentos anteriores.


## Corte 3172 — iteraciones 3170–3172

- **Base aplicada:** 3020. **Incremental acumulativo NO aplicado:** 3021–3172. Sustituye al 3021–3169 sin aplicar.
- **3170 (producción):** `worker.go` impide usar IDs durables con caracteres Unicode de formato (`Cf`, incluidos controles bidireccionales y caracteres invisibles) además de controles Unicode (`Cc`). Protege el camino de envío y la liberación automática de reservas ambiguas. Se conservan identificadores con letras Unicode legítimas.
- **3171 (regresiones):** `worker_format_identity_iter3170_test.go` prueba rechazo antes de `Send` y sin ACK/Fail, compatibilidad Unicode, protección de limpieza en lotes mixtos y duplicados inconsistentes.
- **3172 (verificación):** suites `worker` + `chain` normales PASS; `-race -count=2` PASS; `go vet` de ambos paquetes PASS. Se actualizan auditoría y documentos por corte y se verifica ZIP CRC/bytes.
- **No certificados:** SQLite integral normal/race, PX6.1 integral, snapshots históricos PX1.3, evidencias PX1.1/PX1.2, EVM real finality/reorg, 46 E2E formales (0/46).
- **Avance histórico:** 82% implementado / 18% pendiente (no recalibrado). X.5: sin porcentaje independiente verificable.
- **Próxima tarea 3173:** priorizar reconciliación/ACK y PX6.1 con integración funcional, evitando que los siguientes cortes sean solo guardas pequeñas. No solicitar aplicar hasta cierre funcional amplio.
- **Entorno Go 1.23.2 y dependencias offline del proyecto:** `scavium-go123-dependencies-impl26-v2.zip` (166 módulos), `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOSUMDB=off`, `GOMODCACHE` offline.


## Corte 3181 — iteraciones 3179–3181

Base aplicada 3020; incremental acumulativo 3021–3181 NO APLICADO. Nuevo verificador de cuatro paquetes `scripts/verify-impl26-iter3179-four-package-gate.sh`. Pruebas normales app/faucet/worker/chain PASS; race faucet/worker/chain PASS; race focalizado app Broadcast/Startup/Recovery PASS en ejecución independiente; vet cuatro paquetes PASS. Intento de race integral cuatro paquetes excedió tiempo: NO CERTIFICADO. Sin cambios de lógica de producción. Ver `impl26-iter3179-3181-continuity.md`. Próxima iteración 3182: reconciliación/ACK/PX6.1. Global histórico 82%, pendiente 18%, X.5 no verificado. No aplicar.


---

# SCAVIUM Faucet Impl26 - Iteraciones 3182-3185

Base aplicada: 3020. Incremental acumulativo sin aplicar: 3021-3185.

## Hitos reales
- 3182: regresión de ACK perdido en `Worker.Run`, prueba de detención definitiva antes de una segunda reserva, con commit confirmado, no confirmado e inspección fallida.
- 3183: regresión de inspección durable vinculada a ID y hash exactos.
- 3184: `go test -race -count=2 -timeout=180s` de worker y chain PASS; `go vet` de ambos PASS.
- 3185: documentación de corte y ZIP acumulativo verificado byte a byte.

No se cambió lógica de producción en este corte: se reforzó la evidencia de reconciliación/ACK. No se declara PX6.1 cerrado.

## Pendientes sin certificación
PX6.1 aceptación integral; PX1.3 snapshots históricos auténticos; PX1.1/PX1.2 evidencia semántica; finality/reorg EVM real; SQLite integral normal/race en entorno usuario; 46 contratos E2E (0 certificados); race integral de app.

Avance global histórico: 82% implementado, 18% pendiente, sin recalibración integral. X.5: sin porcentaje independiente verificable. No aplicar aún. Siguiente iteración 3186.


## Corte 3189 (iteraciones 3186-3189)
- Base aplicada 3020; incremental 3021-3189 SIN APLICAR.
- 3186: se impide ACK de una transacción declarada explícitamente ERC20 sin dirección de contrato. La evidencia post-broadcast incompleta se conserva para reconciliación; no se ejecuta Fail/requeue.
- 3187: pruebas de contrato ausente, contrato coincidente y adaptador histórico hash-only.
- 3188: suites worker y chain normales PASS; -race -count=2 PASS; go vet PASS, con Go 1.23.2 y módulos offline.
- 3189: auditoría y ZIP acumulativo verificados.
- No se certificó PX6.1 integral, EVM finality/reorg, SQLite integral, race app integral ni los 46 E2E.
- Avance global histórico 82%/18%, sin recalibración; X.5 sin porcentaje verificable. No aplicar aún. Próxima 3190: reconciliación ACK y PX6.1 con integración real.


## Corte 3193 (iteraciones 3190-3193)
- Base aplicada: 3020. Incremental acumulativo 3021-3193, SIN APLICAR.
- 3190: producción: un resultado ERC20 con TokenID/TokenSymbol explícito pero sin contrato ya no autoriza ACK cuando TokenType está omitido. El envío potencialmente emitido se conserva para reconciliación; nunca Fail/requeue.
- 3191: seis casos de regresión (ID, símbolo, ambos, contrato presente y adaptador hash-only).
- 3192: primera ejecución detectó incompatibilidad con dos aserciones de mensaje anteriores (3166). Se ajustaron las aserciones sin relajar la protección; suites worker y chain normales PASS; -race -count=2 PASS; go vet PASS. Go 1.23.2, dependencias offline.
- 3193: documentación y ZIP acumulativo verificados.
- No se certificaron PX6.1 integral, PX1.3 snapshots auténticos, PX1.1/PX1.2 evidencia, EVM finality/reorg, SQLite integral normal/race, app race integral ni 46 E2E.
- Avance global histórico 82%/18% sin recalibración; X.5 sin porcentaje independiente verificable. No aplicar aún. Siguiente iteración 3194: integración durable de reconciliación y aceptación PX6.1.


## Continuidad al corte 3196
Base aplicada 3020; incremental acumulativo 3021-3196, no aplicar todavía. Iteración 3194: regresión integrada de segundo ACK ambiguo en lote de tres; el tercero no se envía ni se reserva. Iteración 3195: worker y chain normales, race count=2 y vet PASS en Go 1.23.2 offline. Iteración 3196: auditoría, continuidad y empaquetado. No hubo cambios de producción en este corte. PX6.1, EVM finality/reorg, snapshots PX1.3, PX1.1/PX1.2, SQLite integral y 46 E2E permanecen pendientes. Avance histórico global 82%, X.5 sin cifra verificable. Próxima tarea: integración durable de ACK/reconciliación con almacenamiento SQLite y aceptación PX6.1.


## Actualización corte 3199 (iteraciones 3197–3199)

Base aplicada: 3020. Incremental acumulativo: 3021–3199; no aplicar aún.
Iteración 3197: `InspectDurableAck2749` en SQLite verifica en el mismo snapshot que el estado de la fila `transactions` no contradiga el ACK durable. Estados `failed`, `confirmed`, `queued` o valores no TEXT se rechazan cuando el reclamo está `sent`; el estado vacío histórico y `sent` son compatibles.
Iteración 3198: regresiones reales SQLite (normal y race x2), vet de SQLite. No se ha certificado SQLite integral ni EVM real.
Iteración 3199: auditoría y ZIP acumulativo.
Pendientes: ciclo integral SQLite ACK/reconciliación; PX6.1; PX1.3 snapshots auténticos; PX1.1/PX1.2 evidencia; EVM finality/reorg; SQLite normal/race integral en entorno del usuario; app race integral; 46 contratos E2E sin certificar. Global histórico 82% (18% pendiente), X.5 sin porcentaje verificable. Próxima tarea: ampliar pruebas de recuperación SQLite sobre ACK ambiguo y revisión de coherencia de journal/barrier en inspección durable.


## Corte 3202 — iteraciones 3200–3202

Base aplicada 3020; incremental acumulativo 3021–3202, no aplicar todavía.
3200: `InspectDurableAck2749` comprueba `prepared_at` y `resolved_at` con RFC3339Nano y comparación de instantes: no acepta resolución anterior a preparación, ni timestamp de preparación malformado. Prueba nueva `ack_inspection_chronology_iter3200_test.go` con casos nanosegundo y zonas horarias.
3201: regresión histórica `TestAck2764EmptyResolutionCannotProveLostReply` corregida: restaurar `resolved_at=prepared_at` en lugar de fecha fija anterior a la firma. Las pruebas focalizadas SQLite normales, `-race -count=2` y `go vet` SQLite PASS con Go 1.23.2 offline.
3202: auditoría y ZIP acumulativo. No se ejecutó SQLite integral ni blockchain real.
Pendientes: PX6.1 aceptación integral; ciclo ACK/reconciliación SQLite completo; PX1.3 snapshots históricos auténticos; PX1.1/PX1.2 evidencia semántica; EVM finality/reorg real; SQLite integral normal/race en entorno del usuario; app race integral; 46 contratos E2E no certificados. Avance global histórico 82%/18% sin recalibración, X.5 sin porcentaje independiente verificable. Próximo bloque: prueba end-to-end SQLite del ciclo ACK ambiguo/reinicio, journal y barreras, con fallos inyectados y correcciones de producción según resultados.


## Corte 3205 — iteraciones 3203–3205

Base aplicada 3020; incremental acumulativo 3021–3205, NO APLICAR todavía.
3203: corrección de producción `InspectDurableAck2749`: rechazo fail-closed de timestamps `prepared_at` y `resolved_at` futuros; conserva la comprobación RFC3339Nano y cronología previa. Reutiliza una sola lectura de reloj para ambas fechas.
3204: pruebas nuevas de preparación/resolución futuras en `TestAck3200RejectsResolutionBeforePreparationInSnapshot`, con regresiones SQLite focalizadas normales, `-race -count=2` y `go vet` SQLite PASS. No se ejecutó la suite SQLite integral.
3205: auditoría, documentos de continuidad por corte y empaquetado acumulativo con CRC y comparación byte a byte.
Pendientes: integración completa SQLite ACK ambiguo/reinicio/journal/barreras; PX6.1 aceptación integral; PX1.3 snapshots históricos auténticos; PX1.1/PX1.2 evidencia semántica; EVM finality/reorg real; SQLite integral normal/race en entorno del usuario; app race integral; 46 contratos E2E sin certificar. Avance global histórico 82%/18% sin recalibración; X.5 sin porcentaje independiente verificable. Próxima tarea: integrar el flujo real reserva-envío-ACK ambiguo-inspección-reinicio-recuperación en SQLite y cerrar los defectos encontrados.


## Corte 3208 — iteraciones 3206–3208

Base aplicada 3020; incremental acumulativo 3021–3208, NO APLICAR todavía.
3206: nueva prueba de integración SQLite real `TestAck3206RestartKeepsCommittedPayoutExclusive`: journal firmado pendiente bloquea la reserva; ACK durable sobrevive al cierre y reapertura de la base; la inspección certifica el hash y el reclamo pagado no se reencola; el siguiente reclamo puede reservarse. Primera ejecución detectó contrato de reserva con error explícito ante journal pendiente; se corrigió la expectativa.
3207: `TestAck3207RestartBeforeCommitRetainsSignedBarrier`: al reiniciar antes del commit de ACK, inspección devuelve no confirmado, reserva siguiente queda bloqueada y el reclamo firmado sigue en sending. Pruebas focalizadas con -race -count=2 PASS y go vet SQLite PASS. No se modificó producción en este corte.
3208: auditoría, documentos versionados y ZIP acumulativo verificado. No se ejecutó suite SQLite integral ni prueba RPC real.
Pendientes: integrar envío RPC real/barrier y ACK ambiguo en ciclo completo; PX6.1 aceptación integral; PX1.3 snapshots auténticos; PX1.1/PX1.2 semántica; EVM finality/reorg; SQLite integral normal/race; app race integral; 46 E2E no certificados. Avance histórico 82% implementado/18% pendiente, sin recalibrar. X.5 sin porcentaje independiente verificable.


## Corte 3211 — iteraciones 3209–3211

Base aplicada 3020; incremental acumulativo 3021–3211; NO APLICAR todavía.
3209: ampliación de TestFullCycle3002WorkerJournalAckWatcherReorgRestart para reiniciar el worker con SQLite persistente, journal firmado y ACK ya confirmado, antes de la finalización del watcher; verifica que no exista segundo broadcast y que la reclamación permanezca sent.
3210: -race detectó carrera real en el mock RPC watcherRPC2999 por flags compartidos; se incorporó RWMutex y se sincronizaron escrituras en el test integrado. Se corrigió ambigüedad de mutex entre servicios RPC embebidos. Repetición de pruebas focalizadas -race -count=2 PASS; regresiones normales y go vet SQLite PASS. Los cambios de esta tanda son de pruebas, no de producción.
3211: auditoría, continuidad versionada y empaquetado acumulativo. No se ejecutó suite SQLite integral.
Pendientes: integración ACK ambiguo en el ciclo RPC y recuperación de transacción sin ACK; PX6.1 aceptación integral; PX1.3 snapshots históricos auténticos; PX1.1/PX1.2 semántica; EVM finality/reorg real; SQLite integral normal/race; app race integral; 46 E2E no certificados. Avance histórico 82% implementado/18% pendiente, sin recalibrar. X.5 sin porcentaje independiente verificable.


## Corte 3214 (iteraciones 3212-3214)

- Iter3212: extensión de prueba integrada worker/SQLite/HTTP JSON-RPC ante RPC ambiguo, reinicio con SQLite reabierta, nuevo sender y nuevo worker; segundo reclamo en cola, no repetición de broadcast. Escenarios uncertain y wrong_hash.
- Iter3213: ejecución -race -count=2 reveló que la prueba antigua interpretaba context canceled en apagado voluntario como error de payout; corregida la aserción. Reejecución integrada PASS y go vet SQLite PASS.
- Iter3214: documentación y empaquetado acumulativo desde base aplicada 3020. Sin modificación de producción en este corte; pendiente cierre completo con reconciliación on-chain, barreras y aceptación integral.
- Global histórico 82% / pendiente 18%, no recalibrado; X.5 sin porcentaje verificable; 0/46 E2E certificados. No aplicar todavía.


## Corte 3217 - Iteraciones 3215-3217

- 3215: prueba de integración de sender Ethereum real, HTTP JSON-RPC controlado, SQLite durable y reinicio posterior a respuesta RPC ambigua. Sin recibo, la reconciliación conserva la firma sin resolver; con recibo canónico confirmado, resuelve una sola vez, sin segundo broadcast.
- 3216: ampliación del mismo escenario con recibo inmaduro (confirmaciones insuficientes) y bloque no canónico. Ambas situaciones deben impedir resolver. Se corrigió la secuencia de la prueba y se repitieron pruebas normales y race.
- 3217: auditoría y empaquetado incremental acumulativo sobre base aplicada 3020.
- Verificación ejecutada: go test -count=1 focalizado PASS; go test -race -count=2 focalizado (TestWorker3215, TestWorker2986, TestSender2983, TestRecovery908CanonicalReplay) PASS; go vet SQLite PASS. No se ejecutó la suite SQLite integral.
- No hay modificaciones de producción en este corte; sí nueva integración de extremo a extremo controlado. No certificar EVM real ni 46 contratos E2E.
- Porcentaje global histórico 82% implementado /18% pendiente, sin recalibración; X.5 sin porcentaje independiente verificable.
- Pendientes: PX6.1 integral, PX1.1/PX1.2, PX1.3 snapshots auténticos, EVM finality/reorg real, SQLite integral normal/race, app integral race, 46 E2E, y cierre integral de barreras RPC/ACK ambiguo. No aplicar todavía.


## Corte 3220 — iteraciones 3218–3220
- 3218: nueva integración SQLite real de barrera RPC firmada abandonada, liberación estricta con identidad de red y confirmaciones, reconciliación canónica separada e idempotente; prueba `TestBroadcast3218StrictReleaseThenCanonicalReconciliation` PASS.
- 3219: extensión adversa de la misma integración: tras liberar la barrera, rechazar reconciliación de cadena equivocada y recibo no canónico, conservar `sending`; PASS.
- 3220: verificación focalizada `go test -race -count=2` SQLite (incluye 3218, 2767 y 3215) PASS; suites completas normales `worker` y `chain` PASS; `go vet` SQLite PASS. Auditoría y empaquetado acumulativo.
- Alcance: cambios en pruebas y documentación; NO se modificó producción. No certifica RPC EVM real, SQLite integral, race integral de app ni los 46 contratos E2E.
- Base aplicada: 3020. Incremental acumulativo no aplicado: 3021–3220. Próxima iteración: 3221.
- Global histórico: 82% implementado /18% pendiente (no recalibrado); X.5 sin porcentaje independiente verificable.
- Pendientes: PX6.1 integral, PX1.1/PX1.2, PX1.3 snapshots auténticos, finality/reorg EVM real, SQLite integral normal/race, app race integral, 46 E2E y cierre funcional amplio de barreras RPC/ACK/reconciliación.
- No solicitar aplicar el ZIP todavía.


## Impl26 / corte 3222 — persistencia del traspaso RPC a reconciliación
- Iter3221: extensión de `broadcast_recovery_reconcile_iter3218_test.go` para cerrar y reabrir SQLite después de liberar la barrera RPC, antes de reconciliar. Se exige journal firmado pendiente, barrera ausente y claim `sending`; posteriormente se rechazan cadena equivocada y recibo no canónico, se acepta evidencia canónica y se verifica idempotencia.
- Iter3222: verificación focalizada `go test -count=1` PASS; `go test -race -count=2` del escenario PASS; `go vet` SQLite PASS. Una ejecución ampliada que incluía muchos escenarios `TestBroadcast` excedió el tiempo de ejecución de la herramienta: no se certifica esa ejecución ni la suite integral.
- No se modificó código de producción. Bloque RPC/ACK/reconciliación no declarado cerrado. Base aplicada 3020; acumulativo desde 3021. Global histórico 82% / 18% pendiente, sin recalibración; X.5 sin porcentaje autónomo verificable; E2E 0/46 certificados.
- Próxima tarea: probar transferencia de autoridad frente a fallo de commit/reorg concurrente y avanzar en cierre integral del flujo RPC ambiguo, journal, barrera, ACK y recuperación. No solicitar aplicación todavía.

## Impl26 / corte 3225 — exclusión de autoridad y fallo de commit
- Iter3223-3224: la integración de barrera RPC confirma que no se puede adquirir una lease de reconciliación mientras persista el marcador, y que la liberación verificada habilita una lease nueva sin producir ACK.
- Iter3225: prueba SQLite con trigger BEFORE DELETE que aborta el borrado del marcador: la transacción conserva barrera y journal, impide reconciliación y admite reintento después de retirar la falla.
- Verificación real: pruebas focalizadas `go test -count=2` PASS; `go vet` SQLite PASS. Intento `go test -race -count=2` excedió tiempo de herramienta, NO certificado.
- Solo pruebas y documentación; no cambios de producción. Base aplicada 3020, acumulativo desde 3021. Global histórico 82% implementado/18% pendiente, sin recalibración; X.5 sin porcentaje autónomo verificable; E2E 0/46 certificados.
- Pendientes: flujo RPC ambiguo/ACK/reconciliación integral, PX6.1, PX1.1/PX1.2, snapshots PX1.3, EVM real, SQLite normal/race integral y app race integral. No solicitar aplicar todavía.

## Impl26 / corte 3227 — autoridad durable y trigger de eliminación RPC
- Iter3226: corrección de producción en `broadcast_recovery_release_iter2705.go`: después del DELETE de `broadcast_inflight` y antes del commit se revalida la lease de reconciliación en la misma transacción; si un trigger creó autoridad activa o corrupción, se revierte el handoff.
- Regresión nueva `broadcast_release_fence_trigger_iter3226_test.go`: trigger AFTER DELETE instala lease activa; se exige rollback del marcador y de la lease, y éxito del reintento sin trigger. PASS focalizado.
- Iter3227: pruebas focalizadas `TestBroadcast(3226|3225|3218)` normales PASS; suites completas `worker` y `chain` normales PASS; `go vet` SQLite PASS. Intento `-race -count=2` agotó tiempo disponible: NO certificado.
- No se certifica aún ciclo E2E ni suite SQLite integral. Base aplicada 3020; acumulativo desde 3021. Global histórico 82% /18% pendiente; X.5 sin porcentaje independiente verificado. No solicitar aplicación todavía.
- Próximo hito: completar matriz de fallos concurrentes y reinicios, ejecutar race y SQLite integral en entorno apto, y cerrar aceptación PX6.1.


## Corte 3228 — restitución de fence transaccional (base aplicada 3227)
- Iter3228: al inspeccionar el ZIP recibido se detectó una discrepancia entre la auditoría del corte 3227 y el código: faltaba la segunda llamada a `rejectLiveReconciliationFence356` después del DELETE de `broadcast_inflight` y antes de `tx.Commit()` en `broadcast_recovery_release_iter2705.go`. Se incorporó en producción con rollback fail-closed.
- Verificación real: `TestBroadcast3226DeleteTriggerCannotInstallLiveFence` PASS; `TestBroadcast(3226|3225|3218)` `-count=2` PASS; `go vet` SQLite PASS. Intento focalizado `-race` excedió el tiempo de ejecución, NO certificado.
- Esta entrega corrige una discrepancia real del corte anterior; NO implica cierre funcional general ni certificación EVM real, SQLite integral o 46 E2E.
- Base aplicada: 3227. Delta de este ZIP: 3228 únicamente. Global histórico 82% implementado/18% pendiente, sin recalibración; X.5 sin porcentaje independiente verificable; 0/46 E2E certificados.
- Pendientes: integración RPC ambiguo/ACK/journal/reinicio, PX6.1, PX1.1/PX1.2, PX1.3 snapshots históricos auténticos, finality/reorg EVM real, SQLite integral normal/race, app race integral y 46 E2E.
- Próxima tarea: matriz de concurrencia y reinicio del traspaso de autoridad RPC/reconciliación; race focalizado e integración amplia, sin solicitar todavía pruebas integrales al usuario.


## Impl26 — Corte 3233 (iteraciones 3229–3233, base aplicada 3227)

- **Iter3229 (producción):** `ReleaseVerifiedBroadcastBarrier2705` comprueba después de `DELETE broadcast_inflight` y antes del `COMMIT` que el journal firmado conserve exactamente `signed_tx` (bytes), `nonce`, `chain_id`, `sender_address`, `tx_hash`, `claim_id`, `resolved_at IS NULL`, tipos SQLite y que el reclamo siga `sending`. Esta comprobación complementa el control de barrera y lease de la iter3228; un trigger AFTER DELETE ya no puede cambiar la autoridad del journal/claim sin rollback completo.
- **Iter3230 (pruebas):** nueva `TestBroadcast3230RecoveryDeleteTriggerMutatesJournalOrClaim`: cambios adversos de status, nonce y resolved_at en triggers AFTER DELETE; verifica rollback de marcador, journal, claim y reintento tras retirar trigger.
- **Iter3231 (pruebas):** agrega mutación de `signed_tx` (zeroblob), repeticiones focalizadas normales PASS (3 repeticiones) y `go vet` SQLite PASS.
- **Iter3232 (durabilidad):** cada escenario cierra y reabre SQLite después del rollback y antes del reintento; valida persistencia de marcador/journal. Regresiones normales `-count=3` PASS y `-race -count=2` PASS, incluyendo 3230, 3226, 3225; además 3218, 2924 y 2922 en normal.
- **Iter3233 (auditoría/empaquetado):** documentación de continuidad y ZIP acumulativo del delta 3228–3233 respecto de la base aplicada 3227; NO ejecutar suites SQLite/general integrales en este corte; quedan para la validación del usuario cuando corresponda aplicar un hito general.
- **Límite:** no se certifica RPC EVM real, reorg/finality real, PX6.1 aceptación completa, PX1.1/PX1.2 semántica, PX1.3 snapshots históricos auténticos, ni 46 contratos E2E. No declarar cierre general. Global histórico 82% implementado/18% pendiente (sin recalibración); X.5 sin porcentaje independiente verificable; 0/46 E2E formalmente certificados.
- **Próxima tarea:** integrar la matriz completa RPC ambiguo → journal → ACK durable → reinicio → reconciliación y cubrir las rutas de aceptación PX6.1. No solicitar aplicación todavía.


## Impl26 — Corte 3238 (iteraciones 3234–3238, base aplicada 3227)

- **Iter3234 (producción):** captura `requests.address` y `requests.amount_wei` junto con sus clases de almacenamiento SQLite dentro del writer epoch, antes de eliminar `broadcast_inflight`.
- **Iter3235 (producción y regresión):** revalida ambos campos después del DELETE y antes del COMMIT; triggers AFTER DELETE que alteren destinatario o importe fuerzan rollback completo. Agrega escenarios `claim-address` y `claim-amount` a `TestBroadcast3230RecoveryDeleteTriggerMutatesJournalOrClaim`.
- **Iter3236 (durabilidad):** comprueba destinatario e importe originales después del rollback y nuevamente tras cerrar/reabrir SQLite, antes de reintentar la transferencia.
- **Iter3237 (tipos adversos):** agrega escenarios `claim-address-type` y `claim-amount-type` (texto convertido en BLOB); el traspaso falla cerrado y preserva datos originales.
- **Iter3238 (verificación y documentación):** `go test` focalizado `TestBroadcast(3230|3226|3225|3218)` `-count=1` PASS inicial y `-count=3` PASS con 8 escenarios adversos; `go test -race -count=2` PASS antes de agregar las dos mutaciones de tipo; segundo intento `-race` tras agregarlas agotó el timeout de herramienta y **NO está certificado**; `go vet` había pasado antes de esas dos mutaciones, no se declara un nuevo vet posterior. No se corrieron suites integrales.
- **Límite:** este corte cierra la invariancia de identidad del payout durante DELETE trigger en el handoff RPC; no cierra todo el ciclo funcional RPC/ACK/reinicio/reconciliación ni los bloques PX6.1, PX1.1/PX1.2, PX1.3, EVM finality/reorg o los 46 E2E.
- **Base aplicada 3227; ZIP acumulativo 3228–3238**, únicamente archivos modificados desde esa base. **No aplicar todavía:** continuar hasta cierre funcional más amplio. Avance global histórico 82%/18% (sin recalibrar); X.5 sin porcentaje independiente verificable; 0/46 E2E certificados.
- **Próxima tarea:** integración RPC ambiguo→journal→ACK/reinicio→reconciliación y aceptación PX6.1; correr `-race` focalizado nuevamente antes del cierre general.


## Continuidad corte 3248 (base aplicada 3227)
Incremental acumulativo **3228–3248**, no aplicar todavía. Iteraciones 3244–3248: protección de identidad del activo (`token_id`, `token_type`, `token_address`) y versión de reserva del payout durante el DELETE trigger de `broadcast_inflight`, con rollback transaccional y test de crash real + sucesores independientes. Normal focal ×3 PASS; race focal ×2 PASS; vet SQLite PASS. No se corrieron suites integrales. Próxima iteración **3249**: avanzar cierre funcional RPC ambiguo→journal→ACK→reinicio→reconciliación y aceptación PX6.1. No confundir hardening de un subbloque con aceptación integral. Estado histórico 82%/18%; X.5 no verificable; 0/46 E2E. Mantener auditoría append-only.


## Impl26 — Corte 3252 (iteraciones 3249–3252, base aplicada 3227)

- **Iter3249 (integración):** ampliar `TestBroadcast3218StrictReleaseThenCanonicalReconciliation` para verificar que un recibo que pierde madurez *después* de liberar la barrera y reabrir SQLite no resuelva el journal ni ACK el reclamo.
- **Iter3250 (durabilidad):** después de una reconciliación canónica exitosa, cerrar/reabrir SQLite, comprobar journal resuelto y claim `confirmed`, y exigir idempotencia de la segunda reconciliación.
- **Iter3251 (fallos RPC):** simular desaparición del recibo y recibo revertido después del handoff; comprobar que el journal permanezca sin resolver.
- **Iter3252 (verificación y auditoría):** regresiones `TestBroadcast(3218|3230|3226|3225)` normales `-count=3` PASS; integración 3218 `-race -count=2` PASS; `go vet` SQLite PASS. No se ejecutó suite SQLite integral ni general.
- **Alcance real:** se amplió cobertura de integración en una prueba existente; no hubo cambio de producción en estas iteraciones ni cierre de PX6.1 o E2E real. No se considera cerrada la cadena funcional completa.
- **Contrato de entrega:** base aplicada 3227; acumulativo 3228–3252, únicamente delta respecto de 3227. No solicitar aplicar todavía. Estimación global histórica 82%/18% (no recalibrada), X.5 no medible independientemente, 0/46 E2E formalmente certificados.
- **Próximo bloque:** aceptación PX6.1 con camino real del operador fenced y su ACK, y pruebas de recuperación multiproceso con RPC ambiguo; luego evidencia PX1.1/PX1.2 y snapshots PX1.3.


## Corte 3255 — Iteraciones 3253–3255 (base aplicada 3227)

- **3253:** nueva prueba `TestBroadcast3253RestartFencedOperatorAck` en `broadcast_fenced_handoff_iter3253_test.go`: barrera RPC liberada con recibo canónico, SQLite cerrada/reabierta, lease de reconciliación explícita, exclusión de segundo operador, ACK fenced, liberación de lease, nuevo reinicio, rechazo de token viejo e idempotencia de sucesor. Verifica ausencia de retransmisiones y estado durable del journal.
- **3254:** ampliar el mismo ciclo con recibos inmaduros, ausentes y revertidos mientras el operador conserva una lease válida. Se exige que no se produzca ACK prematuro.
- **3255:** regresiones `TestBroadcast(3253|3218|3226|3230)` normales con `-count=3` PASS; `TestBroadcast3253` con `-race -count=2` PASS. No se ejecutaron suites SQLite/general integrales. Sin cambios de producción en estas iteraciones.
- **Alcance:** se integra el traspaso RPC→operador fenced→ACK durable y reinicios con RPC simulado; **no** certifica RPC EVM real, aceptación PX6.1 completa ni 46 contratos E2E.
- **Estado histórico sin recalibrar:** 82% global implementado, 18% pendiente; X.5 sin porcentaje independiente verificable; 0/46 E2E formalmente certificados.
- **Próxima tarea 3256:** ampliar pruebas de fallos de operador/reorg durante RPC, y continuar PX6.1, snapshots PX1.3 y evidencia PX1.1/PX1.2. No solicitar aplicación todavía; mantener acumulativo 3228–N desde base 3227.


## Impl26 — Corte 3258 (iteraciones 3256–3258; base aplicada 3227)
- **3256:** prueba nueva `TestBroadcast3256FencedOperatorTakeoverDuringReceipt`: un operador pierde su lease mientras espera `TransactionReceipt`; el sucesor adquiere una generación nueva y el operador revocado no puede emitir ACK ni resolver el journal. Se comprueba `sending`, journal pendiente y ausencia de retransmisión.
- **3257:** se amplía la prueba a pérdida de autoridad durante `HeaderByNumber`, y se verifica persistencia tras cerrar/reabrir SQLite, rechazo del token revocado y ACK único del sucesor. En la primera ampliación se detectó y corrigió un panic del *fixture* por callback nil antes de considerar la prueba terminada.
- **3258:** `go test` focalizado `TestBroadcast(3256|3253|3218|3230)` `-count=3` PASS; `TestBroadcast3256` `-race -count=2` PASS; `go vet` SQLite PASS. No se ejecutaron suites integrales. **Sin cambios de producción** en estas tres iteraciones.
- **Alcance:** se valida el relevo de generación del operador durante dos límites RPC con cliente simulado, pero no se certifica RPC EVM real, aceptación PX6.1 completa, snapshots PX1.3, evidencia PX1.1/PX1.2 ni 46 E2E.
- **Contrato:** base aplicada 3227; ZIP acumulativo 3228–3258 con solo delta respecto de 3227. No solicitar aplicación todavía. Avance histórico 82% implementado/18% pendiente (sin recalibrar); X.5 sin porcentaje independiente verificable; 0/46 E2E certificados. Próxima iteración 3259: estudiar fallos de renovación de lease y cancelación de RPC, y priorizar aceptación PX6.1.


## Impl26 — Corte 3263 (iteraciones 3259–3263; base aplicada 3227)
- **3259:** prueba integrada `TestBroadcast3259RenewalAndCancellationDuringRPC` en `broadcast_fenced_renew_cancel_iter3259_test.go`: renovación legítima de la misma generación mientras el operador consulta recibo o encabezado canónico. Comprueba ACK durable, misma identidad de lease y ausencia de retransmisiones.
- **3260:** cancelación de contexto durante ambos límites RPC, aun si el simulador devuelve evidencia canónica. No hay ACK ni resolución; tras reiniciar SQLite un operador sucesor recupera el journal.
- **3261:** revocación de lease y adquisición de nueva generación durante `TransactionReceipt`; renovación del token viejo rechazada, sin ACK del operador obsoleto; sucesor recupera tras reinicio.
- **3262:** regresiones focalizadas `TestBroadcast(3259|3256|3253|3218|3230)` `-count=3` PASS; `TestBroadcast(3259|3256)` `-race -count=2` PASS; `go vet` SQLite PASS. No se ejecutaron suites integrales.
- **3263:** auditoría append-only, continuidad y ZIP acumulativo desde la base aplicada 3227. Solo pruebas y documentación nuevas en este corte; sin cambios de producción.
- **Alcance:** se valida renovación, cancelación y pérdida de generación durante RPC con cliente simulado. NO certifica PX6.1 integral, RPC EVM real, snapshots PX1.3, evidencia PX1.1/PX1.2, 46 E2E ni suite SQLite/general integral.
- **Estado histórico no recalibrado:** global 82% implementado /18% pendiente; X.5 sin porcentaje independiente verificable; 0/46 E2E certificados. No solicitar aplicar todavía. Próxima iteración 3264: aceptación PX6.1 con recuperación de procesos y RPC ambiguo; avanzar luego evidencia semántica y snapshots históricos auténticos.

## Impl26 — Corte 3271 (iteraciones 3268–3271; base aplicada 3227)
- **3268:** nueva integración `TestWorker3268AmbiguousHTTPFencedRecoveryAcrossRestarts` en `worker_rpc_fenced_acceptance_iter3268_test.go`: envío por cliente HTTP RPC real del proyecto con resultado ambiguo, journal durable, reinicio SQLite, recibo ausente/inmaduro/no canónico, operador de reconciliación con generación explícita, sucesor y ACK durable sin retransmisión.
- **3269:** se exige que todos los resultados RPC negativos preserven estado `sending` y un único intento firmado pendiente antes de liberar la autoridad.
- **3270:** se exige rechazo de la generación revocada después de reabrir SQLite, y resolución única bajo nueva generación; se inspecciona el journal durable tras un reinicio adicional.
- **3271:** regresiones focalizadas `Test(Worker3268|Broadcast3264|Broadcast3259|Broadcast3256|Broadcast3253|Worker3215)` `-count=3` PASS; `Test(Worker3268|Broadcast3264)` `-race -count=2` PASS; `go vet` SQLite PASS. No se corrieron suites integrales.
- **Alcance y límite:** nuevo puente de aceptación entre HTTP RPC real (servidor httptest y cliente de producción) y reconciliación fenced con evidencia blockchain simulada. No es prueba multiproceso con SIGKILL ni RPC EVM real, ni cierra PX6.1 integral. Sin modificaciones de código de producción en estas iteraciones.
- **Pendientes:** PX6.1 aceptación completa y crash multiproceso, PX1.1/PX1.2 evidencia semántica, PX1.3 snapshots históricos, finality/reorg RPC EVM real, suites integrales y 46 E2E.
- **Contrato:** base aplicada 3227, acumulativo 3228–3271 solo delta desde 3227; no solicitar aplicación todavía. Avance histórico 82%/18% sin recalibrar; X.5 no verificable; E2E 0/46.


## Impl26 — Corte 3278 (iteraciones 3272–3278; base aplicada 3227)
- **3272:** nueva integración `TestWorker3272AmbiguousHTTPRecoveryAcrossProcesses`: cliente HTTP RPC de producción genera resultado ambiguo, journal SQLite durable y recuperación en procesos OS independientes con conexión propia.
- **3273:** cuatro procesos operadores compiten por lease de reconciliación; se exige ACK único, journal resuelto, cero retransmisiones y una sola llamada HTTP de envío.
- **3274:** el proceso con recibo ausente termina sin confirmar y la conexión sucesora comprueba `sending` y journal pendiente.
- **3275:** un proceso nuevo tras ACK no puede resolver por segunda vez; persistencia entre procesos comprobada.
- **3276:** ampliación con procesos independientes que devuelven recibo ausente, inmaduro, revertido y no canónico; ninguno puede confirmar.
- **3277:** la prueba inicialmente falló por una expectativa errónea: el recibo no canónico devuelve error fail-closed, no un resumen limpio sin resolución. Se corrigió la expectativa del test, sin modificar producción. Regresiones focalizadas `Test(Worker3272|Worker3268|Broadcast3264|Broadcast3259)` `-count=3` PASS.
- **3278:** `go vet` SQLite PASS. La repetición `-race` ampliada no se certifica: excedió el tiempo disponible; el pase `-race` anterior a 3276 no cubre los últimos escenarios. ZIP acumulativo desde 3227, auditoría append-only y tres documentos de continuidad.
- **Alcance:** prueba HTTP real local y múltiples procesos OS con evidencia EVM simulada. No se simula SIGKILL en este flujo, no se conecta a RPC EVM externo y no se cierra PX6.1 integral. Sin modificaciones de código de producción en esta tanda.
- **Pendientes:** PX6.1 aceptación completa incluyendo SIGKILL+HTTP, PX1.1/PX1.2 evidencia semántica, PX1.3 snapshots históricos auténticos, EVM finality/reorg real, suites SQLite/general y 46 contratos E2E.
- **Estado histórico sin recalibrar:** 82% global/18% pendiente; X.5 no verificable; 0/46 E2E. No solicitar aplicar todavía; siguiente iteración 3279.


## Impl26 — Corte 3283 (iteraciones 3279–3283; base aplicada 3227)
- **3279:** ampliación de `TestWorker3272AmbiguousHTTPRecoveryAcrossProcesses`: operador OS independiente recibe SIGKILL real durante `TransactionReceipt` con lease SQLite activa; se exige muerte por señal y marcador RPC alcanzado.
- **3280:** misma caída real durante `HeaderByNumber`, sin ejecución de limpieza diferida del proceso.
- **3281:** se espera vencimiento de lease y se ejecuta sucesor OS independiente con recibo ausente; no se produce ACK prematuro.
- **3282:** se comprueba desde una conexión SQLite fresca, antes del sucesor, `sending`, un journal pendiente y cero confirmaciones durables tras cada SIGKILL.
- **3283:** prueba integrada focalizada `TestWorker3272...` `-count=3` PASS, regresiones `Test(Worker3272|Worker3268|Broadcast3264)` `-count=3` PASS. `-race` ampliado agotó el timeout y NO está certificado; `go vet` de esta tanda no quedó ejecutado por el timeout encadenado. Suites integrales reservadas para el entorno del usuario.
- **Alcance:** se ejercita SIGKILL real del operador en consulta RPC, después de un envío ambiguo con cliente HTTP de producción contra servidor local. NO se ha probado aún SIGKILL del emisor durante el envío HTTP, ni EVM externa; PX6.1 NO se declara cerrada. Esta tanda modifica solo pruebas y documentación, no producción.
- **Contrato:** base 3227 aplicada; incremental acumulativo 3228–3283. No solicitar aplicación todavía. Avance global histórico 82%/18% sin recalibrar; X.5 no verificable; 0/46 E2E certificados.
- **Siguiente bloque 3284:** crash del proceso emisor en el límite HTTP RPC y sucesores multiproceso; aceptación PX6.1, evidencia PX1.1/PX1.2 y snapshots históricos PX1.3.


## Impl26 — Corte 3287 (iteraciones 3284–3287; base aplicada 3227)
- **3284:** prueba nueva `TestWorker3284SIGKILLHTTPSenderAndMultiprocessRecovery`: emisor en proceso OS independiente usa `chain.NewClient` HTTP y `EthSender` de producción; el servidor recibe la transacción firmada, valida journal y barrera durables, y el padre provoca SIGKILL antes de entregar la respuesta RPC.
- **3285:** verificación desde conexión SQLite nueva tras SIGKILL: `sending`, exactamente un journal pendiente, barrera viva y cero ACK.
- **3286:** recibo ausente no puede liberar la barrera; la evidencia canónica permite transferir autoridad; sucesores OS independientes verifican ausencia de ACK prematuro, confirmación única, journal resuelto y cero retransmisiones HTTP.
- **3287:** regresiones focalizadas `Test(Worker3284|Worker3272|Worker3268|Broadcast3264)` con `-count=3` PASS; nueva integración `-race -count=2` PASS. `go vet` SQLite se intentó pero agotó el timeout conjunto: no certificado en esta tanda. Suites integrales reservadas para el entorno del usuario.
- **Límites:** servidor HTTP local con evidencia EVM simulada; no EVM RPC externo, ni aceptación PX6.1 integral, ni PX1.1/PX1.2/PX1.3, ni 46 E2E certificados. Sin modificaciones de código de producción en estas iteraciones.
- **Contrato:** 3227 aplicado; ZIP acumulativo 3228–3287 contiene solo delta desde 3227; no solicitar aplicación todavía. Avance global histórico 82%/18% sin recalibrar; X.5 no verificable; 0/46 E2E. Próximo 3288: ampliar aceptación PX6.1 y revisar bloque PX1.3.


## Impl26 — Corte 3292 (iteraciones 3288–3292; base aplicada 3227)
- **3288:** la integración SIGKILL del emisor HTTP verifica con procesos de recuperación independientes los recibos inmaduros, revertidos y no canónicos DESPUÉS de liberar la barrera. Cada rechazo preserva `sending`, exactamente un journal pendiente y cero ACK, inspeccionados desde una conexión SQLite fresca.
- **3289:** después de la confirmación canónica, una conexión SQLite nueva verifica `confirmed`, cero journals pendientes, un journal resuelto y exactamente un ACK durable.
- **3290:** pruebas focalizadas `TestWorker3284...` -count=2 PASS y `TestWorker(3284|3272|3264)` -count=3 PASS; `TestWorker3284...` -race -count=2 PASS; `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS, con dependencias offline y Go 1.23.2.
- **3291:** tres procesos OS sucesores adicionales tras el ACK canónico deben devolver `RECOVERED=0`, sin duplicar la confirmación; prueba SIGKILL HTTP -count=3 PASS.
- **3292:** auditoría append-only, actualización de handoff y empaquetado acumulativo.
- **Límite:** no se modificó código de producción en esta tanda; servidor HTTP local y evidencia EVM simulada. No se certifica PX6.1 integral, EVM externo, PX1.1/PX1.2, PX1.3 ni 46 E2E. No se ejecutaron suites SQLite/general integrales.
- **Contrato:** 3227 aplicado; ZIP acumulativo 3228–3292 con solo delta desde 3227. No solicitar aplicación todavía. Avance histórico 82%/18% sin recalibrar; X.5 no verificable; 0/46 E2E. Próximo 3293: abordar PX1.3 snapshots históricos y cierre funcional PX6.1.

## Impl26 — Corte 3296 (iteraciones 3293–3296; base aplicada 3227)
- **3293:** nueva prueba de preservación de identidad económica de reserva histórica v0 durante liberación sin firma, reinicio físico SQLite y nueva reserva. Compara los doce campos de identidad en representación SQLite, incluidos importe, destinatario, activo y versión.
- **3294:** prueba de trigger AFTER UPDATE adverso que intenta cambiar importe y token durante liberación o retry. Ambas transiciones deben abortar; una conexión SQLite nueva verifica rollback íntegro y versión v0.
- **3295:** prueba de retry de reserva histórica ERC20 v0, reinicio físico y persistencia de identidad económica, versión y contador de reintentos, sin saltarse el deadline.
- **3296:** regresiones TestLegacy329[345] -count=3 PASS; mismas pruebas -race -count=2 PASS, Go 1.23.2, dependencias offline. Auditoría append-only y ZIP acumulativo desde 3227.
- **Alcance:** se agregaron pruebas reales; no hubo modificaciones de producción. Esta evidencia comprueba preservación de campos existentes, NO implementa todavía snapshots históricos auténticos PX1.3 ni certifica PX6.1, EVM real o E2E.
- **Contrato:** 3227 aplicado; incremental 3228–3296 no aplicar aún. Estimación global histórica 82% implementado/18% pendiente, X.5 no medible, E2E 0/46. Próximo 3297: investigar persistencia de snapshot histórico original de política y conexión con reservas v0, luego aceptación PX6.1.

## Impl26 — Corte 3299 (iteraciones 3297–3299; base aplicada 3227)
- **3297 (producción):** agregado `InspectHistoricalPolicyEvidence3297` con transacción de lectura SQLite; devuelve la identidad económica persistida de requests y separa explícitamente procedencia de política no registrada. No reconstruye la política original desde la campaña actual, que pudo modificarse.
- **3298:** regresión de reinicio físico SQLite y campaña histórica inexistente: identidad persistida estable, procedencia de política no inventada. Regresión adicional de campaña modificada después de aprobar un reclamo; no debe alterar evidencia histórica.
- **3299:** `TestHistorical329[78]` -count=3 PASS, `-race` -count=2 PASS, `go vet` SQLite PASS; Go 1.23.2 y dependencias offline. Auditoría append-only y ZIP acumulativo desde 3227.
- **Límite:** no se implementó aún la captura auténtica del snapshot de política al momento de nuevas aprobaciones, ni se reconstruye el snapshot inexistente de v0. No se certifica PX1.3 integral, PX6.1, EVM externo, PX1.1/PX1.2 ni 46 E2E.
- **Contrato:** 3227 aplicado; ZIP acumulativo 3228–3299 NO aplicar todavía. Estimación global histórica 82% implementado/18% pendiente, X.5 no medible, E2E 0/46. Próximo 3300: investigar y conectar persistencia auténtica de política al punto de aprobación, con migración compatible y pruebas; posteriormente PX6.1.

## Impl26 — Corte 3303 (iteraciones 3300–3303; base aplicada 3227)
- **3300 producción/migración:** migrations 034/035/036 agregan `claim_approval_policy_snapshots_3300`, tabla separada sin backfill, con triggers de inmutabilidad. En `createClaimWithBudgetsAndWallet` se captura bajo el mismo `BEGIN IMMEDIATE` el alcance y token de campaña validados, y los presupuestos diario y de campaña efectivamente resueltos; se escribe junto al claim, antes de COMMIT. Los registros v0 permanecen sin evidencia de política.
- **3301 pruebas:** `TestApproval3300SnapshotImmutableAcrossCampaignMutationAndRestart` comprueba captura, inmutabilidad, cambio posterior de campaña y persistencia tras reinicio; `TestApproval3301SnapshotRollbackAndIdempotency` exige rollback total si falla la captura y una sola evidencia ante reintentos idempotentes.
- **3302 validación:** `go test` focalizado (3300, 3301, 3297, 3298, presupuestos) `-count=3` PASS; `go test -race` 3300/3301 `-count=2` PASS; `go vet` SQLite PASS. No se ejecutó suite SQLite integral ni general.
- **3303 empaquetado:** ZIP acumulativo desde 3227, auditoría append-only y documentos de continuidad actualizados. Se verifican contenido y hash de cada entrada.
- **Alcance/límite:** es un snapshot parcial auténtico (scope, token de campaña y presupuestos efectivos), NO un snapshot integral de todas las reglas de aprobación. No certifica PX1.3 completo. Otros escritores de reclamos, especialmente `CreateClaim` directo, no crean esta evidencia y no se les atribuye procedencia. Pendientes: ampliación de políticas y cobertura de escritores, aceptación PX6.1, evidencia PX1.1/PX1.2, EVM RPC real, suites y 46 E2E.
- **Estado:** 3227 aplicado; acumulativo 3228–3303 NO aplicar todavía. Estimación global histórica 82% implementado/18% pendiente (no recalibrada), X.5 no medible, E2E 0/46. Próxima iteración 3304: ampliar captura a las decisiones de aprobación adicionales y evaluar garantías de inmutabilidad económica del snapshot sin romper v0.

## Impl26 — Corte 3308 (iteraciones 3304–3308; base aplicada 3227)
- **3304 producción:** migración 037 añade `eligibility_branch_3304`, `campaign_starts_at_3304` y `campaign_ends_at_3304` al snapshot de aprobación existente. El escritor transaccional captura la rama de elegibilidad (`public`, `invite`, `allowlist` o `none`) y las ventanas originales verificadas bajo el lock de escritura. El lector histórico expone estos campos sin consultar campañas mutables.
- **3305 pruebas:** `TestApproval3304CapturesEligibilityAndWindowAcrossRestart` valida captura de ventana, mutación posterior de campaña, reinicio SQLite e inmutabilidad.
- **3306 verificación:** regresiones focalizadas `TestApproval330` count=3 PASS, `-race` count=2 PASS, `go vet` SQLite PASS.
- **3307 regresión adicional:** `TestApproval3307NoCampaignAndLegacyEvidenceNotInvented` cubre ausencia de campaña y escritor legado sin snapshot; se corrigió un error de compilación en la prueba durante la iteración, seguido de pruebas focalizadas normales count=3 y race count=2 PASS.
- **3308 cierre incremental:** documentación append-only, tres handoffs y ZIP acumulativo desde la base aplicada 3227; no solicitar aplicación todavía.
- **Límite funcional:** snapshot de aprobación ampliado pero parcial; NO conserva todas las reglas de seguridad ni todos los orígenes de reclamos. La migración no reconstruye evidencia de reclamos v0; tampoco convierte la evidencia parcial en certificación integral PX1.3. Pendientes: política completa PX1.3, PX6.1, PX1.1/PX1.2, EVM RPC real, suites y 46 E2E.
- **Estado:** histórico 82% implementado / 18% pendiente (sin recalcular), X.5 no medible, E2E 0/46. Próxima iteración 3309: capturar y verificar más decisiones de política con pruebas de rollback y compatibilidad.

## Impl26 — Corte 3312 (iteraciones 3309–3312; base aplicada 3227)
- **3309 producción:** migración 038 y escritor/lector de evidencia histórica capturan la ventana de contabilización del presupuesto (`budget_window_start_3309`, `budget_window_end_3309`) y el indicador del camino de wallet challenge (`wallet_challenge_verified_3309`) en la misma transacción de aprobación. Sin reconstrucción desde política mutable; registros v0 sin snapshot siguen sin procedencia.
- **3310 pruebas:** `TestApproval3309PreservesAccountingWindowAndLegacyUnknown` valida persistencia, reinicio, legacy e inmutabilidad. `TestApproval3310SnapshotFailureRollsBackClaim` valida rollback si falla la escritura de evidencia y reintento exitoso.
- **3311 verificación focalizada:** `TestApproval(3309|3310|3307|3304|3300)` count=3 PASS, `TestApproval(3309|3310)` con `-race` count=2 PASS, `go vet` sqlite PASS. Go 1.23.2, GOMODCACHE offline.
- **3312 acumulativo:** ZIP solo archivos intervenidos desde base aplicada 3227; documentación append-only. No se solicita aplicación ni suites integrales todavía.
- **Límite:** `wallet_challenge_verified_3309` registra la rama del escritor, no la prueba criptográfica ni su payload. El snapshot sigue parcial: no certifica el conjunto completo de gates PX1.3 ni E2E. No afirmar cierre PX6.1, PX1.1/PX1.2 o EVM real.
- **Estado histórico sin recalcular:** 82% global, 18% pendiente; X.5 no medible; 0/46 E2E certificados. Próxima iteración 3313: cubrir más decisiones de aprobación y aceptación integrada, con pruebas focalizadas y rollback.

## Impl26 — Corte 3317 (iteraciones 3313–3317; base aplicada 3227)
- **3313 producción:** migración 039 agrega decisiones efectivas de enforcement de presupuesto diario, presupuesto de campaña y canje de invitación al snapshot transaccional de aprobación. El escritor las persiste en la misma transacción del reclamo.
- **3314 compatibilidad histórica:** `enforcement_evidence_version_3313=1` solo en nuevos snapshots; los previos a migración 039 quedan con 0 y no se atribuyen decisiones desconocidas. El lector expone `EnforcementBranchesAvailable` y evita interpretar el default de migración como evidencia auténtica.
- **3315 pruebas:** `TestApproval3313CapturesEnforcementBranchesAndLegacyUnknown` verifica rama efectiva, reinicio, legacy y protección contra UPDATE; `TestApproval3314EnforcementSnapshotFailureRollsBack` verifica atomicidad y reintento.
- **3316 verificaciones:** pruebas `TestApproval(3313|3314|3310|3309|3304)` con `-count=3` PASS; `TestApproval(3313|3314)` con `-race -count=2` PASS; `go vet` paquete SQLite PASS. No se ejecutaron suites integrales.
- **3317 empaquetado:** incremental acumulativo desde base aplicada 3227, auditoría append-only y tres documentos de continuidad.
- **Límite:** no equivale a snapshot integral de todos los gates PX1.3. Quedan aceptación PX6.1, evidencia PX1.1/PX1.2, EVM RPC real, suites integrales y 46 E2E. Avance histórico 82% global, 18% pendiente; X.5 no medible; 0/46 E2E certificados. No solicitar aplicación todavía.
- **Próxima tarea 3318:** inventariar las decisiones de aprobación restantes y verificar con pruebas reales la integridad del snapshot y las rutas de creación alternativas, antes de declarar PX1.3 cerrado.


## Corte 3319 — continuidad posterior al 3317

Base aplicada: 3227. Último incremental acumulativo de trabajo: 3228–3319 (NO aplicar todavía). Próxima iteración: 3320.
Hitos 3318–3319: migración 040 y persistencia transaccional de consumo previo diario/de campaña en snapshots de aprobación; distinción NULL vs 0; compatibilidad histórica por versión; regresiones normales x3, race x2, vet PASS.
Pendientes: completar PX1.3 en todas las rutas de aprobación, PX6.1 integral, PX1.1/PX1.2 semántica, finality/reorg EVM real, SQLite/general integral y 46 E2E.
Porcentajes históricos sin recalibrar: global 82% implementado / 18% pendiente; X.5 sin medición independiente verificable; 0/46 E2E certificados. Mantener auditoría append-only.


## Implementación 26 — iteraciones 3320–3322 (PX1.3, estados contabilizados)

- **3320:** Migración SQLite 041 para capturar `counted_statuses_json_3320` y marcador `status_evidence_version_3320`. El escritor registra en la misma transacción los estados de solicitudes incluidos en la suma de presupuesto. El lector histórico no infiere los estados para reclamos antiguos.
- **3321:** Prueba de persistencia del conjunto de estados tras reinicio, legacy sin procedencia y bloqueo de mutación; regresiones focalizadas x3 PASS. La primera compilación reveló que una estructura con slice rompía comparaciones históricas; se corrigió a JSON inmutable verificable y se repitieron pruebas.
- **3322:** `go test -race` focalizado x2 PASS; `go vet` SQLite PASS. No se ejecutaron suites generales ni se certificaron E2E.
- **Límites:** faltan caminos alternativos, integridad semántica PX1.3 integral, PX6.1, PX1.1/PX1.2, RPC EVM externo, 46 E2E. Porcentaje global histórico 82% / 18%; X.5 no verificado independientemente. Base aplicada 3227; NO aplicar este acumulativo aún.

Próxima iteración 3323: auditar caminos alternativos de creación y completar evidencia semántica de aprobación.


## Implementación 26 — iteraciones 3323–3325 (PX1.3, escritores alternativos e integridad)

- **3323:** Auditoría de `CreateClaim` y `CreateClaimWithIdempotency`: estos caminos directos no ejecutan la validación presupuestaria. Se añadió regresión de ausencia de procedencia ficticia e idempotencia. El lector expone `ApprovalWriterKind=budget_transaction` exclusivamente cuando existe snapshot auténtico.
- **3324:** El lector rechaza JSON de estados inválido, nulo, escalar o duplicado. Regresión de corrupción simulada, sin alterar los triggers de producción.
- **3325:** Corregido escritor presupuestario para serializar filtro nil como arreglo vacío `[]` (en lugar de `null`). Regresiones focalizadas x3 PASS. La ejecución de race excedió el timeout disponible; **NO** se certifica race. No se ejecutaron suites generales ni se certificaron E2E.
- **Límites:** escritor directo permanece sin snapshot porque no valida política; no inferir aprobación. Faltan PX1.3 integral, PX6.1, PX1.1/PX1.2, RPC EVM externo y 46 E2E. Porcentaje global histórico 82% / 18%; X.5 no verificado independientemente. Base aplicada 3227; NO aplicar este acumulativo aún.

Próxima iteración 3326: probar filtro vacío y compatibilidad de lectores históricos, continuar PX6.1.


## Implementación 26 — iteraciones 3326–3328 (PX1.3, estados presupuestarios)

- **3326:** Regresión real `TestApproval3326NilStatusesRoundTrip`: la ruta de creación presupuestaria persiste `[]` para filtro nil, sobrevive cierre/reapertura de SQLite y mantiene procedencia auténtica.
- **3327:** El lector histórico ahora valida cada estado con `domain.IsValidClaimStatus` y rechaza estados desconocidos, además de nulos, duplicados y JSON no arreglo. Extendida prueba de corrupción histórica. Regresiones focalizadas x3 PASS, `go vet` SQLite PASS.
- **3328:** Race focalizado de las dos regresiones x2 PASS; ZIP acumulativo verificado con CRC, unicidad de entradas y equivalencia byte a byte de archivos intervenidos. Sin ejecución de suites generales, sin RPC externo, sin certificación E2E.
- **Estado:** PX1.3 continúa parcial; PX6.1, PX1.1/PX1.2, EVM finality/reorg real y 46 E2E pendientes. Estimación global histórica 82% implementado / 18% pendiente, X.5 no verificable independientemente. Base aplicada 3227; NO aplicar todavía.

Próxima iteración 3329: priorizar aceptación integrada PX6.1 y ampliar las rutas de política faltantes.


## Implementación 26 — iteraciones 3329–3330 (PX1.3 y regresión PX6.1)

- **3329:** Corregido lector de evidencia histórica para aceptar un arreglo JSON vacío con espacios (`[ ]`) como equivalente semántico de `[]`. Añadida regresión `TestApproval3329WhitespaceEmptyArrayAccepted`.
- **3330:** Defensa explícita ante versiones desconocidas de evidencia de enforcement, uso y estados. Se verificó que SQLite ya rechaza versiones fuera de (0,1) mediante restricciones CHECK; la prueba se ajustó a ese contrato.
- **Pruebas reales:** `TestApproval3329|TestApproval3326|TestApproval3324` x3 PASS; aceptación preexistente `TestWorker3268AmbiguousHTTPFencedRecoveryAcrossRestarts` junto a 3329 x2 PASS; `go vet` SQLite PASS. No se ejecutó race ni suite general.
- **Alcance:** se verificó una ruta PX6.1 preexistente, sin nueva implementación integral PX6.1 ni RPC EVM externo. PX1.3 sigue parcial; PX1.1/PX1.2, finality/reorg real y 46 E2E siguen pendientes. Avance global histórico 82%/18%; X.5 no verificable. Base aplicada 3227; NO aplicar todavía.

Próxima iteración 3331: PX6.1 aceptación integrada y corrección de hallazgos funcionales; ampliar evidencia PX1.3 y PX1.1/PX1.2.


## Implementación 26 — iteraciones 3331–3332 (PX6.1 replay terminal)

- **3331:** Extendida la aceptación HTTP ambiguo -> journal -> fencing -> restart -> ACK para comprobar que la reconciliación repetida bajo la misma generación vigente produce `Resolved=0`, sin ACK duplicado.
- **3332:** Extendida la aceptación para verificar que un nuevo operador después de reiniciar SQLite tampoco re-confirma un intento ya resuelto. Se conserva la comprobación de un solo envío HTTP y ningún rebroadcast RPC.
- **Pruebas reales:** `TestWorker3268AmbiguousHTTPFencedRecoveryAcrossRestarts|TestWorker3215AmbiguousHTTPRPCReconcileAfterRestart` x3 PASS; `go vet` SQLite PASS. No se ejecutó race ni suite general.
- **Alcance:** se reforzó la aceptación de idempotencia PX6.1, pero no se certifica PX6.1 integral, EVM RPC externo, PX1.3 integral ni 46 E2E. Avance global histórico 82%/18%; X.5 no verificable. Base aplicada 3227; NO aplicar todavía.

Próxima iteración 3333: profundizar PX6.1 en recuperación multiproceso y anomalías de ACK; ampliar evidencia PX1.3.


## Implementación 26 — iteración 3333 (PX6.1 concurrent terminal replay)

- **3333:** La aceptación real HTTP ambiguo -> journal -> reinicio -> ACK se extendió con cuatro procesos independientes que intentan reconciliar simultáneamente un ACK terminal. Los titulares del fence deben obtener `RECOVERED=0`, sin segunda confirmación y sin intentos firmados pendientes. Los contendientes pueden devolver `FENCE_BUSY`.
- **Verificación ejecutada:** `TestWorker3272AmbiguousHTTPRecoveryAcrossProcesses` x2 PASS; misma prueba `-race` x1 PASS; `go vet` SQLite PASS. No se ejecutó suite SQLite completa ni suite general.
- **Alcance:** incremento verificable de cobertura PX6.1; NO equivale a certificación integral, ni valida RPC externo EVM, 46 E2E, o PX1.3 integral. Avance global histórico 82% implementado / 18% pendiente; X.5 no verificable. Base aplicada 3227; NO aplicar todavía.

Próxima iteración 3334: investigar anomalías funcionales de ACK y pérdida de autoridad entre RPC y commit; continuar PX6.1 y PX1.3.


## Implementación 26 — iteraciones 3334–3335 (PX6.1 terminal ACK anomalous RPC)

- **3334:** Se extendió la aceptación multiproceso con observaciones posteriores a ACK terminal de receipt missing, immature, reverted y noncanonical. Se exige RECOVERED=0 y conservación del estado confirmed. No simula una reorganización externa real.
- **3335:** Se agregó aserción explícita de que ninguna reconciliación posterior al ACK, incluida concurrencia y anomalías RPC, vuelve a emitir HTTP broadcast (exactamente una llamada original).
- **Pruebas reales:** aceptación multiproceso x2 PASS después de 3334, x3 PASS después de 3335. `-race`/`go vet` se intentaron, pero el comando agotó timeout; no se consideran aprobados. Suites completas pendientes.
- **Alcance:** pruebas de aceptación incrementales; no se declara cerrado PX6.1 ni los 46 contratos E2E. Avance global histórico 82% implementado / 18% pendiente, X.5 no verificable. Base aplicada 3227; NO aplicar todavía.

Próxima iteración 3336: pérdida de autoridad entre observación RPC y commit, pruebas focalizadas; luego PX1.3 y aceptación integral PX6.1.


## Implementación 26 — iteración 3336 (PX6.1 superseded fence before ACK)

- **3336:** Se amplió `TestWorker3268AmbiguousHTTPFencedRecoveryAcrossRestarts` para comprobar que una generación liberada no puede confirmar evidencia RPC canónica cuando un sucesor ya adquirió el fencing. Verifica ausencia de ACK prematuro, estado sending y journal unresolved, seguido de recuperación válida por el sucesor. Simula el gap observación/commit con generación superseded; no implementa barrera RPC concurrente ni acredita reorganización real de EVM.
- **Verificación real:** `go test` focalizado x3 PASS, `go test -race` focalizado x2 PASS, `go vet` SQLite PASS. Suites integrales y 46 contratos E2E pendientes.
- **Estado:** 82% global histórico / 18% pendiente; X.5 no verificable. Base aplicada 3227; NO aplicar todavía.

Próxima tarea 3337: pérdida de autoridad real entre callback RPC y commit, y ampliar aceptación PX6.1 sin confundir pruebas de simulación con E2E.


## Implementación 26 — iteración 3337 (PX6.1 RPC blocked during fence takeover)

- **3337:** Aceptación real de pérdida de autoridad durante `TransactionReceipt`: se bloquea el callback RPC, se libera la generación original, se adquiere una generación sucesora y se reanuda el RPC. El operador obsoleto no confirma ni resuelve el intento; `reconciliation_confirmations` permanece vacío. La recuperación válida posterior por sucesor continúa probada por el flujo existente.
- **Corrección interna:** se detectó panic por cierre repetido del canal de señalización en callbacks RPC múltiples; se corrigió con `sync.Once` y se repitió la prueba.
- **Verificación real:** `go test` focalizado x3 PASS, `go test -race` focalizado x2 PASS, `go vet` SQLite PASS. No se ejecutaron suites integrales ni E2E externos.
- **Estado:** 82% global histórico / 18% pendiente; X.5 no verificable; 0/46 E2E certificados. Base aplicada 3227; NO aplicar todavía.

Próxima tarea 3338: ampliar aceptación PX6.1 con cancelación y takeover durante RPC; revisar semántica y priorizar cierre funcional.


## Implementación 26 — iteraciones 3338–3339 (PX6.1 RPC cancellation/deadline)

- **3338:** Aceptación real de cancelación explícita mientras `TransactionReceipt` está bloqueado. La generación de fencing sigue siendo válida, pero el contexto cancelado debe impedir ACK y resolución del intento firmado. Se verifican journal unresolved y cero confirmaciones.
- **3339:** Aceptación de vencimiento real de `context.WithTimeout` durante receipt RPC, con las mismas invariantes de no-ACK/no-resolución. El flujo posterior de takeover por generación sucesora, recuperación válida y no-rebroadcast permanece cubierto por la aceptación integrada.
- **Verificación real:** `go test` focalizado x5 PASS, `go test -race` focalizado x2 PASS, `go vet` SQLite PASS. No se ejecutaron suites integrales ni E2E externos.
- **Limitación:** las iteraciones 3338–3339 son ampliaciones de aceptación, no correcciones de código productivo; no se declara cerrado PX6.1.
- **Estado:** 82% global histórico / 18% pendiente; X.5 no verificable; 0/46 E2E certificados. Base aplicada 3227; NO aplicar todavía.

Próxima tarea 3340: priorizar hallazgos funcionales de producción en PX6.1 y cierre de snapshot PX1.3, evitando ampliar únicamente pruebas aisladas.


## Implementación 26 — iteraciones 3340–3341 (PX1.3 consistencia de versiones de evidencia)

- **3340:** Corrección productiva del lector histórico: rechaza snapshots con payload de estados o consumo presupuestario mientras la versión de evidencia correspondiente es 0. No reconstruye procedencia histórica ni modifica snapshots legados. Regresión nueva con corrupción controlada y restauración.
- **3341:** Extiende el rechazo a decisiones de enforcement (presupuesto diario, campaña e invitación) presentes con versión de enforcement 0. Regresiones focalizadas x3 PASS, nueva regresión -race x2 PASS, go vet SQLite PASS.
- **Límites:** No se ejecutaron suites generales ni E2E externos; PX1.3 y PX6.1 continúan sin certificación integral.
- **Estado:** avance histórico 82% global / 18% pendiente; X.5 no verificable; 0/46 E2E certificados. Base aplicada 3227; NO aplicar todavía.

Próxima tarea 3342: auditoría de invariantes de reconciliación PX6.1 y aprobación PX1.3, priorizando defectos de producción; mantener incremental acumulativo desde 3227.


## Implementación 26 — iteración 3342 (integridad de booleanos históricos)

- **3342:** El lector de snapshots de aprobación rechaza explícitamente los indicadores SQLite fuera del dominio booleano 0/1, sin coerción silenciosa. Se agregó regresión con corrupción controlada y restauración para wallet_challenge_verified_3309, daily_budget_enforced_3313, campaign_budget_enforced_3313 e invitation_redeemed_3313.
- **Pruebas reales:** go test focalizado x2 PASS; go test -race focalizado x2 PASS; go vet SQLite PASS.
- **Límites:** No se ejecutaron suites generales ni E2E externos; PX1.3 y PX6.1 continúan sin certificación integral.
- **Estado:** avance histórico 82% global / 18% pendiente; X.5 no verificable; 0/46 E2E certificados. Base aplicada 3227; NO aplicar todavía.

Próxima tarea 3343: investigar invariantes de reconciliación PX6.1 y ampliar aprobación PX1.3, priorizando defectos productivos.


## Implementación 26 — iteración 3343 (identidad de campaña de aprobación)

- **3343:** Corregido el lector de evidencia histórica: una fila de snapshot existente cuyo campaign_id contradice requests.campaign_id deja de ocultarse como ausencia de procedencia. Se consulta por claim_id y se rechaza expresamente la discordancia antes de exponer evidencia. No se fabrican snapshots para reclamos v0.
- **Pruebas reales:** regresión de corrupción controlada y restauración x2 PASS; regresiones focalizadas x3 PASS; race focalizado x2 PASS; go vet SQLite PASS.
- **Límites:** No se ejecutaron suites generales ni E2E externos; PX1.3 y PX6.1 continúan sin certificación integral.
- **Estado:** avance histórico 82% global / 18% pendiente; X.5 no verificable; 0/46 E2E certificados. Base aplicada 3227; NO aplicar todavía.

Próxima tarea 3344: revisar invariantes de reconciliación PX6.1 y ampliar cobertura de rutas de aprobación PX1.3, priorizando defectos productivos.


## Implementación 26 — iteraciones 3344–3345 (integridad monetaria histórica)

- **3344:** Validación productiva de los importes monetarios persistidos en snapshots de aprobación: presupuestos y consumos deben ser enteros decimales no negativos en wei, con representación canónica. La lectura falla cerrada ante signo, decimales, caracteres inválidos o ceros iniciales.
- **3345:** Regresión de corrupción controlada y restauración para importes diarios y de campaña. Pruebas focalizadas 3343–3344 x2 PASS; race x2 PASS; go vet SQLite PASS.
- **Límites:** No se ejecutaron suites generales ni E2E externos. PX1.3 y PX6.1 continúan sin certificación integral.
- **Estado:** avance histórico 82% global / 18% pendiente; X.5 no verificable; 0/46 E2E certificados. Base aplicada 3227; NO aplicar todavía.

Próxima tarea 3346: priorizar cierre funcional de PX6.1 con fallos productivos, rutas alternativas PX1.3 y pruebas integradas.


## Implementación 26 — iteraciones 3346–3347 (fecha original de aprobación)

- **3346:** El lector histórico ahora expone `ApprovedAtOriginal` desde `approved_at` persistido al aprobar, valida fecha RFC3339Nano canónica UTC y falla cerrado ante fechas inválidas. Regresión de corrupción controlada y restauración.
- **3347:** Regresión de persistencia tras reinicio SQLite y compatibilidad con reclamos históricos sin snapshot, que no reciben fecha ni procedencia ficticias. Corregida incompatibilidad de firma de CreateClaim detectada durante compilación.
- **Validación:** pruebas focalizadas x3 PASS, pruebas nuevas `-race` x2 PASS, `go vet` SQLite PASS. No se ejecutaron suites generales ni E2E externos.
- **Estado:** avance histórico 82% global / 18% pendiente; X.5 no verificable; 0/46 E2E certificados. PX1.3 y PX6.1 continúan sin certificación integral. Base aplicada 3227; NO aplicar todavía.

Próxima tarea 3348: priorizar cierre funcional de PX6.1, rutas alternativas PX1.3 y pruebas integradas.


## Implementación 26 — iteraciones 3348–3349 (integridad de ventanas presupuestarias)

- **3348:** El lector de evidencia histórica rechaza ventanas presupuestarias incompletas, fechas malformadas, formatos UTC no canónicos y ventanas invertidas. Regresión de corrupción controlada y restauración en SQLite.
- **3349:** Regresión de persistencia exacta de la ventana presupuestaria tras reinicio SQLite.
- **Validación:** pruebas 3348–3349 x3 PASS, regresiones relacionadas x2 PASS, prueba 3348 con `-race` x2 PASS, `go vet` SQLite PASS. No se ejecutaron suites generales ni E2E externos.
- **Estado:** avance histórico 82% global / 18% pendiente; X.5 no verificable; 0/46 E2E certificados. PX1.3 y PX6.1 continúan sin certificación integral. Base aplicada 3227; NO aplicar todavía.

Próxima tarea 3350: priorizar defectos funcionales PX6.1 y aprobación PX1.3, buscando cierres de bloque completos.
