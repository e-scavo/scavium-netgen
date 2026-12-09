# PROMPT MAESTRO — SCAVIUM Faucet Impl26 PhaseX corte DEV 6562

Usar el último ZIP completo del operador como fuente de verdad: **6561.1** para aplicar el diferencial 6562. No mezclar repositorios Wallet/Faucet, ni regenerar aprobaciones, SCTEST1 o `sctest1-pilot-1`. Conservar toda numeración histórica y auditoría append-only, manifest SHA256, tres archivos de continuidad y verificador robusto cross-filesystem. Prioridad: **cierre funcional** de financiación owner SCTEST1 + SCV, panel financiero desde Wallet, activación controlada y primer claim real seguro. No avances inerciales de endurecimiento no bloqueante. Pruebas focales x2, no suite integral/race salvo orden expresa. No movimiento de fondos ni despliegue sin autorización explícita.

## Corte 6562

Backend incorpora ledger depósitos finales, protección de reservas ante claims nativos/legacy, sender/watcher de pagos ERC20, endpoints GET/POST firmado por propietario y guardia de activación PUT. Fuente de contrato Wallet: `docs/scavium-faucet/SCAVIUM_Faucet_Impl26_FUNDING_WALLET_API_Corte6562.md`. La UI Flutter **no se modifica** en este corte; requiere aplicación independiente Wallet Phase10. Consultar HANDOFF y PROXIMA_TAREA del corte 6562 antes de cualquier despliegue.

## Aceptación y bloqueo

La existencia de código, compilación y pruebas de DEV NO implica que TESTNET esté actualizado ni que el usuario haya autorizado transferencia, activación o claims. Requerir operador DEV PASS, verificar base de datos actual y saldos de distribución, ejecutar migración Phase30 con plan+respaldo+rollback; verificar POST y GET owner con depósitos firmados solo después de autorización de fondos. Campaña existente `sctest1-pilot-1` debe permanecer deshabilitada hasta entonces. Históricos 82/18, X.5 sin nueva ponderación.
