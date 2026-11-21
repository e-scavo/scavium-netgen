# SCAVIUM Faucet — Handoff operativo, implementación 26, iteración 827

## Corte validado

- Fecha: 2026-11-17. Repositorio: `scavium-netgen`; PhaseX; implementación **26 fija**.
- Último ZIP completo del usuario: `scavium-netgen-phaseX.impl26.iter827.zip`; SHA256 `498e2ab8dfa5522eb25d5df26bdbf46cad1e49f2b173a46eb8bc899c38220471`.
- Último incremental **aplicado**: 827. **Siguiente incremento: 828**. No reutilizar 827 para código.
- Integridad del ZIP aportado: PASS. Script `scripts/verify-impl26-iter827.sh` presente.
- **Pruebas dirigidas:** PASS de `TestFencedRecovery818RejectsChainIDDriftAcrossInspections`, `TestFencedRecovery818CancellationBetweenCanonicalReads`, `TestCancellationFaultCounter820CountsOnlyChainID`, `TestConfirmedPreflight446FenceExcludesOtherProcess`, `TestWatcher648RejectsMalformedJournalBeyondPageAndAfterRestart` (incluidas tres subpruebas).
- **Suite completa normal:** PASS reportado por usuario, SQLite 232.135 s.
- **Suite completa `-race`:** PASS reportado por usuario, SQLite 308.644 s.
- El script usa `-timeout 900s`; el anterior `-timeout 300s` agotaba el tiempo del paquete SQLite durante la prueba 648. El mayor timeout no equivale a prueba de ausencia de contención.

## Problemas 827 resueltos

1. Pruebas 818: inyección de fallo `ChainID` ya no depende de una cantidad fija de llamadas RPC; espera primera observación durable.
2. Prueba 820: verificación del contador coherente con nueva inyección.
3. Prueba multiproceso 446: TTL de fixture elevado a 15 segundos, sin cambio de producción.
4. Prueba 648: ejecución aislada pasó; suites normal y race pasaron con límite adecuado.
5. El incremental 827 intervino tests, documentación y script; no cambió lógica productiva.

## Historial 800–826 (consolidado)

- 800–807: inspección de journal y entradas de reconciliación SQLite, nulos tipados, cancelaciones y payloads anómalos.
- 808: comprobación productiva de hash completo de evidencia de receipt y estado entre dos inspecciones RPC.
- 809–817: restart, RPC ambiguo, reorg, generaciones de fence, múltiples procesos, caída abrupta, commit y finality regression; 811 agregó guardas Store/context.
- 818–820: cambio de ChainID y cancelación entre inspecciones; corrección de mocks que inicialmente dependían de una sexta llamada.
- 821–825: priorización de cancelación durante ChainID, receipt, altura, headers canónicos y validación de identidad.
- 826: pruebas de recibo ausente y segunda verificación de ChainID con cancelación; deadline.
- 827: corrección de fixtures/tests y script de aceptación; ejecución real del usuario PASS.

## Pendientes verificables

- **X.5:** cadena EVM local/controlada con transacciones reales y pruebas reproducibles de reorg/finality, receipt/log drift, nonce, RPC ambiguo, interrupciones durante commit y crash/restart, concurrencia multiproceso, fencing y no doble payout; runbook de operación y reconciliación manual.
- **PhaseX:** auditoría y aceptación de X.1 trazabilidad; X.2 autorización admin; X.3 catálogo dinámico y paridad stores; X.4 challenge/replay Wallet; X.5 campañas/presupuestos/rollback; X.6 API/OpenAPI; X.7 autoridad on-chain. Revisar roadmap real antes de asumir alcance cerrado.
- **Porcentajes:** PhaseX 82%, X.5 97% como estimaciones históricas no certificadas. No inflar.

## Próxima tarea / primer bloque 828

1. Tomar ZIP completo 827 como única base; no reutilizar ZIPs 799–826 como base de diff.
2. Inspeccionar `chain` y `store/sqlite`, fence/heartbeat/lease, `InspectRecordAndResolveConfirmedFenced`, `ResolveConfirmedSignedAttemptFenced`, batch renewing, watcher, worker y migraciones; comprobar invariantes en código real.
3. Seleccionar un bloque **amplio** de aceptación E2E y multiproceso, realizar varias pasadas internas, reparar defectos reales y agregar tests adversariales sin relajar garantías.
4. Validar con Go >=1.24 `go test -count=1 ./... -timeout 900s` y `go test -race -count=1 ./... -timeout 900s`; ejecutar E2E solo en devnet controlada. Si no se pueden ejecutar, indicar expresamente qué queda sin certificar.
5. Actualizar `phasex-impl26-static-implementation-audit.md` y `phasex-impl26-evm-recovery-acceptance-810.md`; entregar **un único ZIP incremental 828** con solo archivos cambiados respecto del ZIP completo 827, pendientes, porcentajes y recomendación de aplicación.

## Invariantes de trabajo

Implementación siempre 26; ZIP usuario fuente de verdad; cambios acumulativos dentro del bloque; seguridad fail-closed, no doble payout, no rebroadcast de transacción incierta, SQLite atómico, fencing durable; no ocultar errores; no Git ni producción; no mezclar con otros proyectos.


Corte de trabajo interno 1531 (NO APLICADO): cancelacion en fronteras persistentes; PASS focalizadas y race de cuatro paquetes; acceptance 1396 pendiente. Base acumulativa diferencial desde 1471. Dependencias offline Go 1.23.2 en ZIP separado.
