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

## Pendientes concretos

1. PX5.3: revocación extraordinaria de tokens verificados, con autorización independiente, evidencia, idempotencia, auditoría durable y transacción; no debilitar revocación ordinaria.
2. PX5.1: matriz restante de roles/métodos/endpoint/proxy, canonización y validación de despliegue. Los permisos de lectura ahora sólo cubren recursos GET explícitos; seguir revisando los cambios del router.
3. PX5.4: recuperación desplegada contra nodo EVM externo, multiproceso y ensayos previos sobre backups.
4. PX6.1: finality y reorg E2E con nodo EVM externo.
5. PX5.2: Flutter Wallet; PX1: aceptación/snapshots; PX5.5: SQLite integral/race general diferidos; ~46 E2E externos históricos.

**Decisión:** NO APLICAR, continuar desde 5318 sobre base 5225 y ZIP acumulativo 5226–N.
