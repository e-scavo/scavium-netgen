# SCAVIUM Faucet — HANDOFF / CORTE OPERATIVO — implementación 26 / iteración 1004

**Fecha:** 2026-11-18. **Base completa de entrada:** `scavium-netgen-phaseX.impl26.iter1003.zip`, SHA256 `88cff76667e9cb8ab1f3def94a5ff55a8a6762b40eb9bcca570668adbef2c15f`. **Último incremental aplicado por el usuario:** 1003. **Entrega:** 1004 documental, diferencial respecto de 1003. **Siguiente incremental:** 1005. **Implementación:** 26, inmutable.

## Evidencia real — resultados comunicados por el usuario

| Comando | Estado | Detalle |
|---|---|---|
| `bash scripts/verify-impl26-iter1003.sh` | PASS usuario | SQLite normal 11.601 s; SQLite race 22.530 s |
| `go test -count=1 -timeout 900s ./...` | PASS usuario | Todos los paquetes PASS / sin tests; SQLite 201.676 s |
| `go test -race -count=1 -timeout 900s ./...` | PASS usuario | Todos los paquetes PASS / sin tests; SQLite 440.072 s |
| Suite global Go ejecutada por asistente en este corte | NO EJECUTADA | No atribuir PASS local |
| Pruebas EVM reales | DIFERIDAS | Decisión del usuario hasta cerrar implementación |
| Aceptación integral PhaseX.1–X.7 | PENDIENTE | PASS de suites existentes no equivale a cierre funcional |

## Historial inmediato de fallos y reparación

- Con 1000: suite normal falló en `TestRecovery908CanonicalReplayAcrossRestarts`; race falló en `TestRecovery910CrossHandleFenceAndResolution`. Errores `context canceled`, fence stale/expired, sin reporte de data race.
- 1001: ajuste de TTL de lease de tests de recuperación canónica exitosa de 1 a 15 s. Normal PASS; race falló en tests 906 y 888, con síntomas equivalentes.
- 1002: ajuste de TTL en rutas exitosas de 906 y 888. Normal PASS; race falló en 909.
- 1003: ajuste de TTL en ruta exitosa de 909; preservada prueba de lease breve adversarial. **Normal y race global PASS según usuario**. Esto respalda la hipótesis de sensibilidad temporal de fixtures, pero NO descarta bug de heartbeat ni garantiza ausencia de flakiness en stress repetido.
- 1004: corte documental; no se introduce cambio de producción ni se cambia el TTL adicionalmente.

## Entorno Go 1.23.2 y dependencias offline del proyecto

El proyecto tiene `go 1.23.2` en `go.mod`. En Fuentes compartidas del proyecto SCAVIUM Faucet figura `scavium-go123-dependencies-impl26-v2.zip`, con **166 módulos y metadatos**, incluidos `.mod` históricos, según información suministrada por el usuario. En este corte se verificó que el archivo era legible y que contiene estructura `cache/download/...` además de `go.mod` y `go.sum`; **esto no certifica que todos los módulos hayan sido extraídos ni que una suite Go local haya pasado**. El siguiente chat debe buscar primero la fuente compartida, abrir los bytes reales, comprobar integridad, extraer y preparar un proxy local `file://.../cache/download` o cache offline y después ejecutar con `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`. Si no puede acceder a los bytes, pedir adjuntar el ZIP, sin regenerar los 166 módulos ni inventar PASS. No actualizar `go.mod`, `go.sum`, toolchain ni dependencias innecesariamente. Mantener dependencias ZIP separado del ZIP de implementación.

## Reglas permanentes

1. Solo SCAVIUM Faucet; implementación 26 hasta cierre, ZIP completo más reciente del usuario es única fuente de verdad.
2. Numeración estrictamente creciente; 1004 es corte documental, 1005 es próxima iteración.
3. Iterar internamente varias veces de verdad sobre código, pruebas y auditoría; un solo ZIP parcial diferencial contra base completa del usuario, no acumulativo desde 945 si 1003 ya está aplicado.
4. Conservar `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md`, actualizar por cambios comprobables; scripts de verificación reproducibles sin romper verificadores históricos.
5. Preservar fail-closed, idempotencia, no doble payout, journal durable, no rebroadcast incierto, fencing, recuperación, finality, rollback, límites y auditoría.
6. No Git, despliegue, transacciones EVM reales ni cambios de secretos. Distinguir PASS usuario / PASS local / FAIL / pendiente.
7. Preservar material histórico recuperable del prompt original, sin presentarlo como transcripción literal del primer mensaje.

## Próxima tarea precisa — iteración 1005

Auditar transversalmente el mecanismo productivo de renovación del reconciliation fence bajo contención SQLite, timeout/cancelación, lease transfer y reinicios. Revisar tests 888, 906, 908, 909, 910 y heartbeat real; crear pruebas de estrés deterministas y de exclusión multiproceso sin diluir invariantes. Si se demuestra un defecto productivo, corregirlo y cubrirlo con regresiones. Después continuar cierre de SQLite/worker/finality y X.7; iterar internamente múltiples veces antes de un único incremental parcial 1005+.

## Pendientes y avance histórico no certificado

| Área | Avance | Pendiente |
|---|---:|---:|
| Persistencia y journal | 97% | 3% |
| Recuperación y concurrencia | 96% | 4% |
| Reorg/finality | 95% | 5% |
| PhaseX.5 | 97% | 3% |
| PhaseX global | 82% | 18% |

**Recomendación:** aplicar el 1004 documental en desarrollo como corte de continuidad, no como cierre funcional ni autorización productiva. Después proporcionar ZIP completo con 1004 aplicado en el nuevo chat. Leer prompt maestro 1004, material histórico recuperado y auditoría antes de cualquier edición.


Corte de trabajo interno 1531 (NO APLICADO): cancelacion en fronteras persistentes; PASS focalizadas y race de cuatro paquetes; acceptance 1396 pendiente. Base acumulativa diferencial desde 1471. Dependencias offline Go 1.23.2 en ZIP separado.
