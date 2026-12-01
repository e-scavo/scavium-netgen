# SCAVIUM Faucet — Implementación 26 — Corte 5317

**Última base aplicada:** 5225. **Incremental acumulativo NO APLICADO:** `scavium-netgen-phaseX.impl26.iter5226-5317.zip`. **Próxima iteración:** 5318.

## Implementación real 5310–5317

- 5310: se retiraron permisos de lectura en acciones de cola `retry/cancel` para viewer/operator; se conserva `GET /queue` y `GET /claim/{id}`.
- 5311: prueba HTTP real verifica 403 para viewer/operator y 405+Allow POST para admin al consultar acciones de cola por GET.
- 5312: se descartó una restricción general por método del rol admin que habría alterado respuestas HTTP 405. Regresión POST: sólo admin llega al handler.
- 5313: consolidación interna del corte 5226–5313.
- 5314: se restringió la lectura a recursos dinámicos que realmente aceptan GET. Token, registro y campaña por ID son rutas de mutación; viewer/operator dejan de obtener permiso de lectura sobre ellas.
- 5315: prueba en router HTTP real certifica 403 en los roles inferiores y 405+Allow original para administrador, sin modificar los handlers.
- 5316: tres pasadas de regresiones focales combinadas PASS; `go vet` admin/httpapi PASS; Go 1.23.2 offline.
- 5317: auditoría histórica y ZIP acumulativo íntegro con continuidad y SHA256.

**Bloques parciales PX5.1:** protección de lectura de controles de cola y de detalles mutables, con compatibilidad HTTP preservada. Ningún hito general cerrado. Global estimado 82% / 18% pendiente sin recalibración verificable; X.5 no recalculable. No se ejecutaron SQLite integral/race general ni EVM externo. **NO APLICAR TODAVÍA.**

## Transferencia

La base local de trabajo contiene cambios acumulados 5226–5317. La base **aplicada por el usuario** sigue siendo 5225. El ZIP de entrega reemplaza a 5226–5309 y 5226–5313, no deben aplicarse por separado. Mantener el comienzo original de `phasex-impl26-static-implementation-audit.md` y agregar secciones sólo al final. No modificar fallback sin decisión expresa. El usuario ejecuta SQLite integral y race general localmente al aplicar.
