# SCAVIUM Faucet — Corte operativo y continuidad — impl26 / iter421

## Estado de entrega

- **Implementación 26**, sin cambio.
- **Base completa del usuario:** `scavium-netgen-phaseX.impl26.iter420.zip`, incremental 420 aplicado.
- **Incremental 421:** solo tres documentos Markdown nuevos: `impl26-iter421-master-prompt.md`, `impl26-iter421-original-prompt-and-history.md` e `impl26-iter421-handoff.md`. No cambia código, migraciones, tests ni configuración.
- **Próxima numeración:** 422, sobre el próximo ZIP completo del usuario con 421 aplicado.
- **Validación:** usuario declara PASS normal y race después de 420; sin log adjunto en este turno. No se ejecutaron tests Go para 421 documental.

## Resumen del problema race resuelto según usuario

El log de iter419 mostraba tests normales PASS y timeout a 300s bajo `-race` en paquete SQLite durante `openTempStore`/`Migrate`; iter420 sustituyó migraciones repetidas por plantilla SQLite reutilizable por test, aislada. El usuario declara que tras aplicar 420 todos los tests pasaron. **No afirmar que se detectó una data race**: el log mostraba solo timeout.

## Trabajo inmediato (P0)

1. Leer y trazar `internal/worker/worker.go`, `internal/chain/*sender*`, `internal/chain/*watcher*`, `internal/store/sqlite/reconciliation_batch_fenced_iter321.go`, `reconciliation_batch_renewing_iter348.go`, `reconciliation_fence_iter255.go`, `signed_reconciliation_resolution_iter83.go`, `exclusive_payout_reservation_iter95.go` y tests.
2. Determinar qué transiciones de `sending` tienen evidencia criptográfica/on-chain suficiente para recuperación sin doble pago, y cuáles requieren intervención manual.
3. Implementar **un bloque P0 completo** con tests adversariales (restart, cancelación, pérdida de lease, concurrencia, reorg, RPC ambiguo, nonce y persistencia) y documentación operativa. No reenviar por timeout ni reencolar automáticamente reservas sin prueba.
4. Mantener una única reserva firmada pendiente por base SQLite, fencing y atomicidad. No debilitar invariantes para hacer pasar tests.
5. Repetir pruebas normales/race y reportar resultados reales. Si falta Go >=1.24 en el entorno, indicar limitación y pedir salida del usuario.

## Reglas de trabajo

- El ZIP completo nuevo del usuario es la única fuente de verdad.
- No mezclar otros proyectos.
- No renumerar implementación 26.
- Entregar ZIP parcial **solo de archivos modificados/creados** contra el ZIP completo de entrada; indicar lista exacta.
- Iterar internamente con profundidad, no presentar microparches como cierre integral.
- No dar comandos Git hasta terminar implementación 26.
- No inflar porcentajes: referencia previa PhaseX 70%, X.5 88% (estimaciones, no aceptación).
- Documentar decisiones y próximo corte en `docs/scavium-faucet/`.

## Archivos de contexto

- `impl26-iter421-master-prompt.md`: instrucciones autocontenidas para el siguiente chat.
- `impl26-iter421-original-prompt-and-history.md`: fuentes históricas recuperables, preservadas textualmente.
- `impl26-iter113-master-prompt.md`, `impl26-iter113-handoff.md`, `phasex-impl26-static-implementation-audit.md`, `phasex-extensions-roadmap.md` y `.agent/*`: referencia adicional, no reemplazan código real.


Corte de trabajo interno 1531 (NO APLICADO): cancelacion en fronteras persistentes; PASS focalizadas y race de cuatro paquetes; acceptance 1396 pendiente. Base acumulativa diferencial desde 1471. Dependencias offline Go 1.23.2 en ZIP separado.
