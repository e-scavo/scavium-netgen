# AUDITORÍA — Impl26 PhaseX Corte6488.23.1 (2026-12-05)

**Fuente efectiva:** ZIP completo del operador `scavium-netgen-phaseX.impl26.iter6429-6488.23.implementado.zip` con corte .23 aplicado. **Objetivo:** reparar exclusivamente la flake histórica notificada por el operador en `bash scripts/check-impl26-px54-px61-6488.23.sh` antes de seguir con los hitos.

## Incidente real de QA

El operador obtuvo `--- FAIL: TestBroadcast2915SIGKILLRetainsDurableBarrierAcrossProcesses (10.07s)` con `child did not begin signed RPC window`. En esa ejecución el test 3002 registró warnings de canonicalidad/reorg y cancelaciones por deadline durante su simulación, pero el runner falló explícitamente por el timeout del hijo 2915. **No se ha demostrado una regresión de pago ni pérdida de marker.** El test histórico 2915 no mostraba stderr del hijo y usaba una espera ciega de 10 segundos.

## Ciclos reales

1. Inspección de ZIP, protocolo, test 2915 y matriz .23. Test 2915 aislado `-count=20` PASS; matriz .23 completa local PASS. Por tanto el fallo del operador es intermitente y no puede diagnosticarse como un bug funcional con la evidencia actual.
2. Implementación exclusivamente en `broadcast_sigkill_multiprocess_iter2915_test.go`: espera acotada de 30s por el marker de readiness posterior al commit, monitorización de salida prematura del hijo, captura de stdout/stderr, recolección (`Wait`) exactamente una vez, y limpieza SIGKILL incluso en fallo. El límite sigue siendo estricto; no se ignora un timeout.
3. Test nuevo `TestBroadcast2915SIGKILLChildStartupFailure6488_23_1`: inyección SOLO DE TEST de salida temprana; exige que el padre informe la salida inmediatamente y conserve el error original en vez de esperar el deadline.
4. Después del cambio, 30 repeticiones de las pruebas SIGKILL y diagnóstico PASS. Selección histórica de siete escenarios (incluidos nuevo test, ACK, reorg, ciclo 3002) `-count=8` PASS. Primera pasada integral de la matriz FOCAL .23 con `GOMAXPROCS=2` PASS. Segunda pasada de la matriz llegó hasta la última fase Python pero se agotó el presupuesto de ejecución del entorno: **NO se marca PASS**. Tests Python 17 ejecutados por separado PASS y `go vet` focal PASS. No se corrieron suites integrales ni race general.

## Seguridad y alcance

Ningún código Go de producción cambió: no se modificaron firma, sender, worker, watcher, journal, fences, reglas de reconciliación, migraciones, RPC productivo, `go.mod`, `go.sum`, ni servicio de testing. Solo se modificó un archivo `_test.go`, se añadió runner reproducible y documentación. La flake queda mitigada y diagnósticamente observable; **si vuelve a fallar con salida del hijo, esa evidencia debe analizarse antes de atribuirlo a lentitud**.

## Decisión y continuidad

Aplicar 6488.23.1 SOLO en desarrollo sobre .23. No despliegue VPS ni nuevo envío de SCAV. Repetir `bash scripts/check-impl26-px54-px61-6488.23.1.sh` en el entorno del operador; si falla, conservar salida íntegra. Reanudar luego criterios operativos PX5.4, RPC independiente PX6.1 y matriz Web/API PX5.2. Dos cuarentenas originales permanecen intocables; pago E2E real confirmado sigue en cadena y SQLite. Global histórico 82%/18%; porcentaje X.5 sin nueva estimación.

**Ciclo 5 — aceptación del runner 6488.23.1:** `bash scripts/check-impl26-px54-px61-6488.23.1.sh` terminó con código 0 y PASS completo en el entorno de esta intervención, incluyendo SIGKILL inicial -count=5, matriz .23 y Python (17), además de matriz .22. El intento anterior incompleto permanece auditado y no se sustituye retroactivamente por PASS.
