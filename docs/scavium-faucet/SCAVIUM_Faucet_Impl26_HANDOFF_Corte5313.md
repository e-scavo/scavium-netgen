# SCAVIUM Faucet — Implementación 26 — Corte 5313

**Última base aplicada:** 5225. **Incremental acumulativo NO APLICADO:** `scavium-netgen-phaseX.impl26.iter5226-5313.zip`. **Próxima iteración:** 5314.

## Implementación real 5310–5313

- 5310: se restringió el permiso `GET`/`HEAD` sobre `/api/v1/admin/queue/retry` y `/api/v1/admin/queue/cancel` para `viewer`/`operator`. Permisos de lectura sobre listado de cola y claim siguen intactos.
- 5311: regresión con `NewHandler` real: GET en acciones es `403` para roles inferiores, pero sigue `405` con `Allow: POST` para admin.
- 5312: corrección tras revisar compatibilidad de rutas con `405`: no restringir métodos globales de administrador, que alteraría contratos históricos. Regresión adicional de POST: viewer/operator `403`, admin llega al handler. Selección focal admin/httpapi 3 pasadas PASS y `go vet` PASS.
- 5313: auditoría histórica y ZIP acumulativo íntegro con continuidad y SHA256.

**Bloque parcial PX5.1:** protección de lectura de acciones de cola y preservación de compatibilidad HTTP. Ningún hito general cerrado. Global estimado 82% / 18% pendiente sin recalibración justificable; X.5 no recalculable. No se ejecutaron SQLite integral/race general ni EVM externo. **NO APLICAR TODAVÍA.**

## Transferencia

La base local de trabajo contiene cambios acumulados 5226–5313. La base **aplicada por el usuario** sigue siendo 5225. El ZIP de entrega reemplaza a 5226–5309; no aplicar incrementales anteriores adicionalmente. Mantener prefijo original de `phasex-impl26-static-implementation-audit.md` y anexar sólo al final. No modificar fallback sin decisión expresa. El usuario ejecuta SQLite integral y race general localmente al aplicar.
