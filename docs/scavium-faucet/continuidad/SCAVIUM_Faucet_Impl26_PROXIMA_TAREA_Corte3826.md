# Próxima tarea — Implementación 26 — desde iteración 3827

## Objetivo prioritario: PX6.1, cierre funcional
1. Inspeccionar código real de `cmd/scavium-faucet/internal/worker/`, `cmd/scavium-faucet/internal/store/sqlite/` y pruebas de recuperación multiproceso existentes, especialmente `worker_rpc_multiprocess_iter3272_test.go`, `worker_rpc_endtoend_iter2986_test.go` y `worker_canonical_sender_iter3821_test.go`.
2. Trazar con precisión el flujo **reserva -> firma/broadcast -> journal persistido -> ACK -> restart/reconcile**, identificando las ventanas de fallo entre Commit y retorno RPC. Evitar duplicar pruebas ya existentes; corregir comportamiento productivo solo ante defecto demostrable.
3. Iterar con regresiones focales (crash, ACK incierto, reorg, fencing, doble envío) y vet del paquete tocado. NO correr SQLite integral ni race general: usuario acordó diferirlos a su entorno.
4. Inspeccionar después criterios abiertos PX1.1/PX1.2 y preparar cierre funcional general; distinguir implementaciones faltantes de mera aceptación pendiente.
5. Actualizar auditoría y los tres documentos de continuidad, entregar ZIP acumulativo 3827+ relativo a base aplicada 3616, informar hito cerrado, pendientes y porcentajes respaldados. **No pedir aplicación todavía sin cierre general.**

## Certificación pendiente en servidor usuario
SQLite integral, race general, Go general y los 46 E2E externos no están certificados. EVM/RPC real requiere entorno externo. 82% global estimado; X.5 sin medición propia.


## Actualización acumulativa iter3830 (2026-11-28)

Base aplicada 3616; último incremental acumulativo 3830 **no aplicado**. Iter3828 agrega regresión de ACK incierto después de broadcast con hash en worker canonical-only: detiene lote, no reencola ni difunde un segundo pago. Regresiones focales PASS x3. Iter3829 repite pruebas de integración RPC/SQLite y recuperación multiproceso 2986/3272 PASS x2; go vet worker PASS. **No hubo cambio productivo en 3828–3830**. SQLite integral y race general diferidos para el servidor del usuario. PX6.1 externo, PX1.1/PX1.2, PX1.3 y X.5 siguen abiertos. Global estimado 82%; X.5 sin medición. Próxima tarea: identificar defecto real en journal/ACK ante interrupción de Commit o finality/reorg; no reiterar únicamente regresiones. Conservar estos tres archivos dentro del ZIP incremental.

### Actualizacion iter3833 (2026-11-28)
- Base aplicada: 3616. Incremental acumulativo actual: 3833, **no aplicado**.
- Iter3831: cambio productivo en worker.go para preservar cancelacion del contexto junto a errores de evidencia posbroadcast (hash ausente, evidencia contradictoria, hash repetido); evita ocultar el estado de shutdown en rutas fail-closed.
- Iter3832: regresiones nuevas para sender que cancela el contexto y devuelve hash ausente o estado contradictorio; focal PASS x2, paquete worker PASS, go vet worker PASS.
- Iter3833: auditoria y empaquetado. SQLite integral y race general diferidos para el usuario. PX1.1/PX1.2/PX1.3/PX6.1/X.5 generales abiertos; 46 E2E externos pendientes. Global 82% estimado, X.5 no medido.
- Proxima prioridad: cambios funcionales verificables de PX6.1 en puntos de interrupcion de Commit y recuperacion RPC -> journal -> ACK; evitar iteraciones dedicadas solo a herramientas de test. Conservar los tres documentos de continuidad dentro del ZIP incremental.
