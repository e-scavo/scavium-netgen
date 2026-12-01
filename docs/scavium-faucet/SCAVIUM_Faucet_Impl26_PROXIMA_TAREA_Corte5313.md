# SCAVIUM Faucet — Implementación 26 — Corte 5313

**Última base aplicada:** 5225. **Incremental acumulativo NO APLICADO:** `scavium-netgen-phaseX.impl26.iter5226-5313.zip`. **Próxima iteración:** 5314.

## Implementación real 5310–5313

- 5310: se restringió el permiso `GET`/`HEAD` sobre `/api/v1/admin/queue/retry` y `/api/v1/admin/queue/cancel` para `viewer`/`operator`. Permisos de lectura sobre listado de cola y claim siguen intactos.
- 5311: regresión con `NewHandler` real: GET en acciones es `403` para roles inferiores, pero sigue `405` con `Allow: POST` para admin.
- 5312: corrección tras revisar compatibilidad de rutas con `405`: no restringir métodos globales de administrador, que alteraría contratos históricos. Regresión adicional de POST: viewer/operator `403`, admin llega al handler. Selección focal admin/httpapi 3 pasadas PASS y `go vet` PASS.
- 5313: auditoría histórica y ZIP acumulativo íntegro con continuidad y SHA256.

**Bloque parcial PX5.1:** protección de lectura de acciones de cola y preservación de compatibilidad HTTP. Ningún hito general cerrado. Global estimado 82% / 18% pendiente sin recalibración justificable; X.5 no recalculable. No se ejecutaron SQLite integral/race general ni EVM externo. **NO APLICAR TODAVÍA.**

## Pendientes concretos

1. PX5.3: revocación extraordinaria de tokens verificados, con autorización independiente, evidencia del autorizante, idempotencia, auditoría durable y consistencia transaccional. No debilitar el rechazo de revocación ordinaria.
2. PX5.1: matriz restante de roles/métodos/endpoint/proxy, semántica de rutas, documentación y pruebas con despliegue real.
3. PX5.4: recuperación desplegada de SQLite contra nodo EVM externo, prueba multiproceso y ensayos previos sobre backups.
4. PX6.1: aceptación finality y reorg E2E con nodo EVM externo.
5. PX5.2: Flutter Wallet; PX1: aceptación y snapshots; PX5.5: SQLite integral/race general diferidos al usuario; ~46 E2E externos históricos pendientes.

**Decisión:** NO APLICAR, continuar desde 5314 con ZIP acumulativo 5226–N y base aplicada 5225.
