# SCAVIUM Faucet — Implementación 26 — Corte 5309

**Última base aplicada:** 5225. **Último incremental acumulativo NO APLICADO:** `scavium-netgen-phaseX.impl26.iter5226-5309.zip`. **Próxima iteración:** 5310.

## Implementación real 5305–5309

- 5305: autorización administrativa vinculada a un inventario explícito de rutas registradas, incluyendo acciones dinámicas; no delegar permisos automáticamente a nuevos endpoints. Preservado el alias lógico de compatibilidad `/api/v1/admin/registrations`.
- 5306: rechazo de bytes de control ASCII/DEL en canonicalización y en `RoleAllowsRequest` para todos los roles.
- 5307: pruebas con el router HTTP real, rutas registradas y accesos no declarados.
- 5308: revisión/corrección por alias histórico; tres pasadas focales PASS y `go vet` admin/httpapi PASS (Go 1.23.2, offline).
- 5309: auditoría histórica y ZIP acumulativo con continuidad y SHA256.

**Hito parcial PX5.1:** inventario explícito de recursos autorizables y control de paths adversariales. Ningún hito general cerrado. Global estimado 82% / 18% pendiente; X.5 no recalculable. No se ejecutaron SQLite integral/race general ni EVM externo. **NO APLICAR TODAVÍA.**

## Protocolo siguiente

Continuar desde la iteración 5310 sobre el ZIP acumulativo 5226–5309 y base realmente aplicada 5225. Realizar varias iteraciones **efectivas** con cambios productivos, regresiones focales, revisiones y correcciones; no entregar una sola tarea aislada. Priorizar cierres funcionales PX5.1 (matriz roles/proxies), PX5.3 (revocación extraordinaria con autorización independiente, auditable, transaccional, idempotente), PX5.4 recuperación operativa, PX6.1 EVM finality/reorg, PX5.2 Flutter y PX1 aceptación. No ejecutar SQLite integral ni race general. Conservar todo el ZIP acumulado previo, la auditoría histórica íntegra y tres documentos de continuidad. No afirmar validación con EVM externo o cierre si no se realizó.
