# SCAVIUM Faucet — Implementación 26 — Corte 4004

## Continuidad
Base aplicada por usuario: **3974**. ZIP nuevo **3975–4004**, acumulativo solo de cambios desde esa base. **No aplicar todavía**. Próxima iteración **4005**. No correr SQLite integral ni race general: diferidos para el usuario.

## Iteraciones verificadas
- 4003: se detectaron retornos exitosos posteriores a cancelación tardía en `InMemoryAdminService.ListClaims`, `GetClaim` y `BlocklistList`; corregidos los puntos de retorno, incluidas páginas vacías.
- 4004: regresión `TestAdmin4003ClaimReadCancellationAtReturnBoundary`, incluyendo listados, búsqueda inexistente y blocklist. Paquete Admin completo PASS x2; go vet Admin PASS; sin suites integrales.

## Pendientes concretos
- PX1.1/PX1.2: aceptación documental formal; PX1.3: snapshots históricos originales.
- PX5.1/PX5.2: aceptación API integral y Wallet externa.
- PX5.3: matriz de roles y paridad restante SQLite/fallback; PX5.4: auditorías y rollback integral; PX5.5: concurrencia, transacciones y multiproceso.
- PX6.1: RPC/EVM real, finality y reorganizaciones.
- 46 E2E externos, SQLite integral y race general sin certificar.

Avance global estimado histórico **82%**, restante **18%**. X.5 **5/5** criterios con evidencia focal, **0/5** integralmente certificados. No se asigna porcentaje de X.5 sin evidencia cuantitativa.

## Próxima tarea
Priorizar auditoría de consistencia de mutaciones y persistencia SQLite/fallback, con pruebas focales y sin cerrar hitos generales prematuramente.


## Continuidad 4007 (base aplicada 3974)
- Acumulativo sin aplicar 3975-4007; próxima iteración 4008.
- Iter4005: contrato de cancelación para lectura RuntimePolicy del fallback, con test de contexto nil/cancelado/vigente.
- Iter4006: focal x3 PASS, paquete Admin PASS, vet Admin PASS. SQLite integral y race general diferidos para usuario.
- Global 82% estimado histórico, 18% pendiente. X.5: 5/5 evidencias focales, 0/5 certificación integral; porcentaje X.5 no medido.
- PX1.1/PX1.2: aceptación formal; PX1.3: snapshots históricos; PX5.1/PX5.2: API/Wallet externos; PX5.3: roles y paridad; PX5.4/PX5.5: auditoría, rollback, concurrencia/multiproceso; PX6.1: RPC/EVM, finality/reorg; 46 E2E externos pendientes.
- No aplicar todavía. Siguiente tarea: paridad transaccional de SQLite/fallback y cierre de criterios funcionales completos, evitando pequeñas regresiones aisladas.
