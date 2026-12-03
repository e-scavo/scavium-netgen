# SCAVIUM Faucet - Implementacion 26 - PROXIMA TAREA corte 5956

**Última base APLICADA 5822. Último incremental GENERADO 5823-5956 NO aplicado; próxima iteración 5957.** Continuar en 5957 sobre estado generado 5956, acumulando 5823-N contra base aplicada 5822. Preservar cada modificación histórica y la auditoría append-only. No pedir aplicación hasta cierre general suficiente.

## Pendientes autónomos

1. Revisar recibos de otros writers administrativos y de claims con pruebas RED de estados silenciosos, payout history y versiones futuras, sin relajar controles de autoridad ni idempotencia. Priorizar discrepancias que puedan demostrar un fallo real.
2. Pruebas focales de claims/reconciliación/finality/reorg con evidencia canónica simulada y procesos separados; no declarar RPC real validado.
3. Revisar proof-IP y wrappers internos de forma segura: no asumir confianza de XFF/proxy externo.
4. Inspeccionar costo de fallback de IPv6 antiguo y planes de consulta con lotes grandes sin correr la suite integral.

## Pendientes externos y diferidos

PX1 aceptación histórica y migraciones SQLite 069,070,071,072 sobre datos reales. PX5.1 proxy/firewall/XFF/roles desplegados. PX5.2 Flutter Wallet Web/Android, captcha/riesgo, E2E. PX5.3 Ed25519, custodia y rotación independientes. PX5.4/PX6.1 RPC EVM externo y finality/reorg. PX5.5 pruebas SQLite integral, `go test -race` general y E2E largos **DIFERIDOS POR ACUERDO**. Recibos de control claims previos a 072 carecen de snapshot; no inventar reconstrucción histórica.

**Global 82%/18% sin cambio, X.5 sin ponderación verificable, 0 hitos generales nuevos cerrados. NO APLICAR TODAVIA.**
