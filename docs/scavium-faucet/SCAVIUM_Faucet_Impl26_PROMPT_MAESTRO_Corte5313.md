# SCAVIUM Faucet — Implementación 26 — Corte 5313

**Última base aplicada:** 5225. **Incremental acumulativo NO APLICADO:** `scavium-netgen-phaseX.impl26.iter5226-5313.zip`. **Próxima iteración:** 5314.

## Implementación real 5310–5313

- 5310: se restringió el permiso `GET`/`HEAD` sobre `/api/v1/admin/queue/retry` y `/api/v1/admin/queue/cancel` para `viewer`/`operator`. Permisos de lectura sobre listado de cola y claim siguen intactos.
- 5311: regresión con `NewHandler` real: GET en acciones es `403` para roles inferiores, pero sigue `405` con `Allow: POST` para admin.
- 5312: corrección tras revisar compatibilidad de rutas con `405`: no restringir métodos globales de administrador, que alteraría contratos históricos. Regresión adicional de POST: viewer/operator `403`, admin llega al handler. Selección focal admin/httpapi 3 pasadas PASS y `go vet` PASS.
- 5313: auditoría histórica y ZIP acumulativo íntegro con continuidad y SHA256.

**Bloque parcial PX5.1:** protección de lectura de acciones de cola y preservación de compatibilidad HTTP. Ningún hito general cerrado. Global estimado 82% / 18% pendiente sin recalibración justificable; X.5 no recalculable. No se ejecutaron SQLite integral/race general ni EVM externo. **NO APLICAR TODAVÍA.**

## Protocolo siguiente

Continuar desde la iteración 5314 sobre ZIP acumulativo 5226–5313 y base realmente aplicada 5225. Realizar varias iteraciones reales de código productivo, regresión focal, corrección y consolidación antes de entregar. Priorizar cierre de PX5.3 (revocación extraordinaria sólo mediante autorización independiente verificable con auditoría durable y transacción), PX5.1 permisos y proxies restantes, PX5.4 recuperación externa, PX6.1 EVM finality/reorg, PX5.2 Flutter y PX1 aceptación. No ejecutar SQLite integral ni race general; mantener verificación focal. Conservar todo el ZIP acumulado, auditoría histórica íntegra y tres documentos de continuidad. No afirmar cierre sin pruebas reales.
