# HANDOFF - SCAVIUM Faucet Impl26 / PhaseX - corte6515.1

**Fecha:** 2026-12-06. **Base aplicada DEV:** 6515 (operador). **Delta preparado:** 6515.1 sobre 6515, sin asumir aplicacion. **TESTNET:** binario 6488.24 ultimo confirmado. Sin operaciones VPS, pagos o SQLite productiva en este correctivo.

## Evidencia del operador

- `make clean && make build` termino PASS, 16 ejecutables.
- Runner 6505-6509: prueba PX1 legado interrumpio su primer ciclo: `file is not a database`, 2 errores y 2 fallos.
- Runner 6513-6515: gate pago historico 11 PASS; migrador remoto simulado 22 PASS; PX1 vuelve a producir identicas 4 incidencias.

## Causa y resolucion

`accept-impl26-px1-legacy-upgrade-6491.py` reforzado en 6510 ahora rechaza correctamente archivos que no son SQLite mediante `PRAGMA quick_check` en modo lectura inmutable. El modulo de test canonico seguia creando un archivo de bytes arbitrarios. En el ZIP de DEV existia una copia corregida (`test_accept_impl26_px1_legacy_upgrade_6491 copy.py`), pero no era importada por los runners. Se corrigio **solo** `scripts/test_accept_impl26_px1_legacy_upgrade_6491.py` para generar un fichero SQLite integro descartable y ampliar a 8 escenarios. No se cambio el control 6510 ni se suprimio validacion de seguridad.

## QA del correctivo

- Reproduccion pre-fix del mismo conjunto: `Ran 5 tests`, `FAILED (failures=2, errors=2)`.
- Modulo PX1 canonico: `Ran 8 tests`, PASS por dos ejecuciones.
- Nuevo runner `bash scripts/check-impl26-px1-6515.1.sh`: 8 PX1 + 6 PX5.1 PASS por dos rondas.
- `bash scripts/check-impl26-functional-6505-6509.sh`: PASS dos rondas (23 Python cada una + JS historico).
- `bash scripts/check-impl26-functional-6513-6515.sh`: PASS dos rondas (11 gate + 22 migrador + 14 PX1/PX5.1 por ronda).
- Un intento adicional de `check-impl26-functional-6510-6512.sh` fue truncado por timeout en el segundo grupo remoto; no se contabiliza como PASS completo. Sus grupos relevantes quedaron ejecutados en las otras dos suites.
- Sin suite integral/race, sin cambios de codigo Go productivo ni recompilacion local de 16 ejecutables.

## Estado y ruta

**Recomendacion: aplicar 6515.1 en DEV sobre 6515** (fix focal necesario para restaurar los runners, no despliegue TESTNET). Ejecutar `bash scripts/check-impl26-px1-6515.1.sh` y, si se desea, repetir uno de los dos runners antes fallidos; no hace falta `make clean && make build` por este cambio. Una vez confirmado PASS, continuar numeracion principal 6516 sobre base DEV 6515.1.

Pendientes generales sin nuevos cierres: PX1 copia SQLite historica real; PX5.1 roles/firewall/XFF y proxy externos; PX5.2 desplegar acumulativo y aceptar Wallet/CAPTCHA/historial/elegibilidad navegador; PX5.3 custodios/hardware; PX5.4 failover vivo; PX5.5 integrales/race diferidas; PX6.1 RPC independiente y finalidad QBFT. **Global 82% / 18%, PX X.5 sin denominador ponderado.**
