# SCAVIUM Faucet — Implementación 26 — Corte 5309

**Última base aplicada:** 5225. **Último incremental acumulativo NO APLICADO:** `scavium-netgen-phaseX.impl26.iter5226-5309.zip`. **Próxima iteración:** 5310.

## Implementación real 5305–5309

- 5305: autorización administrativa vinculada a un inventario explícito de rutas registradas, incluyendo acciones dinámicas; no delegar permisos automáticamente a nuevos endpoints. Preservado el alias lógico de compatibilidad `/api/v1/admin/registrations`.
- 5306: rechazo de bytes de control ASCII/DEL en canonicalización y en `RoleAllowsRequest` para todos los roles.
- 5307: pruebas con el router HTTP real, rutas registradas y accesos no declarados.
- 5308: revisión/corrección por alias histórico; tres pasadas focales PASS y `go vet` admin/httpapi PASS (Go 1.23.2, offline).
- 5309: auditoría histórica y ZIP acumulativo con continuidad y SHA256.

**Hito parcial PX5.1:** inventario explícito de recursos autorizables y control de paths adversariales. Ningún hito general cerrado. Global estimado 82% / 18% pendiente; X.5 no recalculable. No se ejecutaron SQLite integral/race general ni EVM externo. **NO APLICAR TODAVÍA.**

## Pendientes concretos

1. PX5.1: ampliar matriz efectiva de roles/endpoint/método, cabeceras de proxy confiable/no confiable, ruteo ambiguo y configuración, y contrastar el inventario de recursos con cada nueva ruta registrada.
2. PX5.3: revocación extraordinaria de tokens verificados con autorización fuera de la ruta ordinaria, evidencia del autorizante, idempotencia, audit durable y reactivación segura; cerrar la paridad requerida. No relajar bloqueo de revocación ordinaria.
3. PX5.4: recuperación desplegada de SQLite con un nodo EVM real, prueba multiproceso y ensayos previos sobre backups.
4. PX6.1: aceptación finality y reorg E2E con nodo EVM externo.
5. PX5.2: Wallet Flutter; PX1: aceptación y snapshots; PX5.5: SQLite integral/race general diferidos al usuario; ~46 E2E externos históricos pendientes.

**Decisión:** NO APLICAR, continuar desde 5310 con ZIP acumulativo 5226–N y base aplicada 5225.
