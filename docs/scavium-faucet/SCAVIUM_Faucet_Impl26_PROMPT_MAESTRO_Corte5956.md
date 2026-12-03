# SCAVIUM Faucet - Implementacion 26 - PROMPT MAESTRO corte 5956

**Última base APLICADA 5822. Último incremental GENERADO 5823-5956 NO aplicado; próxima iteración 5957.** Acumulativo siguiente `scavium-netgen-phaseX.impl26.iter5823-N.zip`, incluyendo TODA diferencia respecto del ZIP base aplicada 5822, no solamente el corte más reciente. Auditoría append-only, conservar prefijo 5944 byte por byte.

Corte 5945-5956: tres correcciones productivas en `AdminClaimControlWithAuditKey`: replays bloqueados si apareció historia de pago posterior; nuevos recibos con snapshot SHA256 completo de claim mediante migración 072 aditiva; timestamp de transición estrictamente mayor que la versión anterior. RED 4+12+2 escenarios, GREEN x3, compatibilidad de receipts antiguos y upgrade simulado con datos históricos PASS x2; regresión focal 114 resultados PASS x2, vet/build/gofmt PASS. El primer GREEN de snapshot reveló SELECT incompleto y se corrigió durante el mismo ciclo. No se tocó go.mod/go.sum, firma Wallet, autoridad de revocación verificada ni proxy/XFF.

Prioridades: (1) otros casos de claims/reconciliación/finality con RED focal reproducible; (2) proof-IP y adaptadores sin suponer cabeceras proxy confiables; (3) aceptación Flutter Wallet y migraciones 069-072 con datos reales cuando corresponda; (4) RPC EVM/finality externa y Ed25519 independiente. No convertir ausencia de entorno externo en bloqueo de tareas autónomas.

**Diferir SQLite integral concluyente, race general y E2E prolongados:** los ejecuta el usuario al aplicar. Global histórico 82%/18% +0pp; X.5 sin ponderación; no atribuir porcentajes falsos ni cerrar hitos generales sin aceptación. Tres docs Corte5956, auditoría, manifiesto SHA256, CRC y reconstrucción obligatorios. **NO APLICAR TODAVIA.**
