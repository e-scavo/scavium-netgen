# PROMPT MAESTRO - SCAVIUM Faucet Impl26, corte6515.1

## Base y continuacion obligatoria

- **Base efectivamente aplicada en DEV: 6515** (operador entrego ZIP actualizado y `make clean && make build` PASS con 16 ejecutables). Sus runners 6505-6509 y 6513-6515 fallaron solo al llegar al modulo de pruebas PX1 legacy; no afirmar PASS original de esos runners.
- **Correctivo generado, pendiente de aplicar: 6515.1 sobre 6515**. No avanzar a 6516 hasta aplicar este correctivo y comprobar el runner PX1 en DEV; posteriormente retomar la numeracion principal 6516+.
- TESTNET: ultimo binario confirmado **6488.24**; pago historico ya aceptado mediante SQLite/RPC/API, sin transferencia adicional. No se toca VPS ni DB productiva para este correctivo.
- Seguir el protocolo incremental: implementaciones reales, revisiones y pruebas focales, QA sin suites integrales/race durante desarrollo, auditoria estatica append-only, tres documentos de continuidad, manifiesto/integridad, historial de numeracion.
- Objetivo estrategico: cierre real de hitos generales. No prolongar indefinidamente el frontend; donde dependan de operadores/infraestructura continuar otros pendientes. Evitar pagos de prueba innecesarios.

## Correctivo 6515.1: regresion PX1

El control introducido en 6510 valida que una copia SQLite offline sea real, integre y sin WAL/SHM separado mediante `PRAGMA quick_check`. El archivo de test canonico `scripts/test_accept_impl26_px1_legacy_upgrade_6491.py` seguia construyendo el fixture `b'old database content'`, que NO es una base SQLite. Habia un archivo `..._6491 copy.py` con fixture valido, pero los runners importan exclusivamente el nombre canonico.

Se traslado la creacion de una base SQLite **real descartable** y ocho pruebas al archivo canonico. Conserva pruebas anteriores de prefijo de migraciones, restauracion, inmovilidad de fuente y binario; agrega corrupcion, sidecars WAL/SHM y WAL surgido durante la operacion. **No se relajo ni modifico el validador productivo**. No cambios de binarios, RPC, envio, journal, DDL, watcher o systemd.

## QA y aceptacion del operador

- Reproduccion pre-parche: 5 casos del archivo canonico, 2 fallos y 2 errores; coincide con logs DEV.
- Post-parche: archivo canonico 8/8 PASS x2; runner nuevo `scripts/check-impl26-px1-6515.1.sh` PASS x2 (8 PX1 + 6 PX5.1 por ronda).
- Runner historico `scripts/check-impl26-functional-6505-6509.sh` PASS x2.
- Runner `scripts/check-impl26-functional-6513-6515.sh` PASS x2, incluidos 22 tests del migrador por ronda.
- El intento extra del runner 6510-6512 alcanzo timeout de herramienta en el segundo grupo; no se marca PASS integral de ese comando. Los grupos esenciales quedaron cubiertos por el runner 6513-6515 completo y el nuevo runner 6515.1.
- No ejecutar suites integrales/race ni desplegar TESTNET para este correctivo. `make build` no es necesario por cambios solo de tests/scripts/docs (el operador ya reporto PASS en 6515).

**Estado:** global 82% historico / 18% pendiente. PX X.5 no recalculado sin ponderacion auditada. Hitos generales nuevos cerrados: 0. Aplicar 6515.1 DEV para resolver el bloqueo de los runners y luego continuar 6516.
