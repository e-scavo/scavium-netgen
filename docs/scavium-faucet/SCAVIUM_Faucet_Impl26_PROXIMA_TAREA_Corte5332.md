# SCAVIUM Faucet — Implementación 26 — Corte 5332

**Última base aplicada:** 5225. **Incremental acumulativo NO APLICADO:** `scavium-netgen-phaseX.impl26.iter5226-5332.zip`. **Próxima iteración:** 5333.

## Iteraciones realizadas

- 5328: rechazo productivo de parámetros CLI repetidos con distintas formas de guiones y asignación.
- 5329: rechazo productivo de SQLite enlazada físicamente por múltiples nombres; validación inicial y posterior de inode (`nlink`) en Linux. Rechazo explícito fuera de Linux.
- 5330: reparación de fixtures históricos de mismatch EVM para sustituir, no duplicar, los parámetros; `recover` PASS.
- 5331: suite completa `recover` dos pasadas PASS; focal `admin`/`httpapi` dos pasadas PASS; `go vet` PASS en los tres paquetes.
- 5332: auditoría histórica, manifiesto interno y paquete acumulativo verificado.

**Hito parcial cerrado:** seguridad de parámetros e identidad hardlink de SQLite en el operador `recover`. **Hitos generales adicionales:** ninguno. Sin cambios de fallback ni de revocación verificada ordinaria.

**Pendientes reales:** PX5.3 revocación extraordinaria con autorización independiente, evidencia, auditoría durable, idempotencia y protección transaccional; PX5.1 roles/endpoints/proxies y despliegue; PX5.4 EVM externo y operación multiproceso desplegada; PX6.1 finality/reorg EVM E2E; PX5.2 Flutter Wallet; PX1 aceptación/snapshots; PX5.5 SQLite integral/race local diferidos; aproximadamente 46 E2E históricos por validar.

**Progreso histórico estimado:** 82% global, 18% pendiente. X.5 no recalculable sin ponderación verificable. **NO APLICAR**; continuar acumulando.

## Próximas acciones
Desde 5333 priorizar PX5.3 (contrato seguro de doble autorización y revocación extraordinaria durable), PX5.1 (roles, endpoints y proxies), PX5.4 (prueba con nodo EVM real y procesos operativos), PX6.1 (finality/reorg E2E). Flutter Wallet, aceptación PX1, SQLite integral/race del usuario y E2E históricos pendientes. Base aplicada 5225; acumular 5226–N; no activar fallback.
