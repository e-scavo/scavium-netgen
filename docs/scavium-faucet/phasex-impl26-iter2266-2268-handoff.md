# SCAVIUM Faucet — impl26 — corte incremental 2268

Base aplicada inmutable: 2242. Diferencial acumulativo: 2243–2268. No aplicar todavía.

## Cambios
- 2266: prueba real SIGKILL / takeover / rechazo de observación con generación stale.
- 2267: prueba real SIGKILL / trigger de extensión del lease / rollback / continuación.
- 2268: prueba real SIGKILL / preservación de evidencia sucesora / rechazo de replay stale.

## Validación
Pruebas focalizadas y -race PASS con módulos Go offline. No se ejecutó suite completa ni E2E blockchain/Wallet. Estas iteraciones amplían cobertura integrada; no incorporan código productivo.

## Próxima tarea (2269+)
Continuar con crash durante ACK/journal y finality/reorg, verificar escenarios de doble payout, evaluar costo O(N) de snapshots de solicitudes, journal e historial, paridad SQLite/in-memory y aceptación transversal X.1–X.7. Mantener implementación 26 y audit append-only; entregar ZIP diferencial acumulativo respecto a 2242 con solo archivos nuevos/modificados. No afirmar cierre X.7 sin suite integral.
