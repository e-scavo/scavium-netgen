# HANDOFF — SCAVIUM Faucet Implementación 26 / PhaseX — Corte correctivo 6528.1

**Fecha**: 2026-12-06. **DEV aplicado por operador**: 6528; **TESTNET**: binario 6524, roles operador/visor no configurados. **Nuevo correctivo**: 6528.1, diferencial sobre ZIP completo `scavium-netgen-phaseX.impl26.iter6525-6528.implementado.zip` (ZIP 6528 proporcionado por el usuario). No aplicado todavía. Próxima numeración principal: 6529 cuando este correctivo sea validado.

## Incidencia comprobada

El runner `scripts/check-impl26-functional-6525-6528.sh` del usuario, ejecutado con usuario DEV no root, reportó `Resultado: 1`, con 16 tests, 5 errores y 1 fallo: `Refuse: environment must be root-owned and mode 0600`. El fixture temporal era propiedad del usuario normal y la función `read_secure()` exige UID0. Reproducción del fallo original como `nobody` coincide con salida. No hay evidencia de defecto en permisos de producción.

## Correctivo

- `scripts/prepare-impl26-px51-team-roles-6525.py` conserva el requisito de UID0 y modo restrictivo; extrae `is_root_owned(st)` para que el test offline pueda simular un propietario en su fixture temporal. No ofrece bypass por CLI ni variable de entorno.
- `scripts/test_prepare_impl26_px51_team_roles_6525.py` parchea únicamente ese predicado en cada test con cleanup, agrega tres pruebas de política root, UID ajeno, permisos demasiado abiertos y symlink; aumenta de 6 a 9 pruebas propias (roles 6520 añade otros 10).
- `scripts/check-impl26-corrective-6528.1.sh` reproduce dos rondas Python y Go. El runner original 6525–6528 continúa vigente sin modificaciones.

## Evidencia focalizada previa a la entrega

- Reproducción del ZIP 6528 original bajo `nobody`: FAILED, failures=1, errors=5.
- Módulo corregido: 9 PASS como root y `nobody`.
- Runner completo 6525–6528 corregido: PASS x2 (19 Python roles, Go httpapi/admin y 12 Python QBFT por pasada).
- Python roles + QBFT: PASS x2 en ejecución explícita como usuario sin privilegios.
- `py_compile` y `bash -n`: PASS. Sin VPS, SQL productiva, nuevas transferencias, suite integral ni race.

## Operativa y cierres

La consulta histórica web PX5.2 ya fue aceptada con navegador TESTNET y no hay motivo para repetirla. MetaMask requiere agregar la red de testnet. PX5.1 sigue pendiente de plan/preparación/activación real de operator/viewer bajo supervisión, depósito seguro y pruebas GET. PX6.1 espera dos proveedores RPC realmente independientes y evidencia de finalidad QBFT; PX1 DB legada; PX5.3 custodios/hardware; PX5.4 failover; PX5.5 integrales/race diferidas. **Cierres generales nuevos: 0. Global 82% / 18%; PX X.5 sin nueva cifra ponderada.**

**Aplicación**: sí, aplicar el diferencial 6528.1 únicamente en DEV sobre 6528, correr `bash scripts/check-impl26-functional-6525-6528.sh` y compartir log. No reconstruir ni desplegar binario 6524: no fue modificado código Go. No ejecutar `--prepare` ni `--activate` en TESTNET hasta aceptación del correctivo.
