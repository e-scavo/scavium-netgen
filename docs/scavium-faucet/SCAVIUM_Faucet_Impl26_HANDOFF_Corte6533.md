# SCAVIUM Faucet — Implementación 26 / PhaseX — HANDOFF corte 6533

**Fecha de trabajo** 2026-12-06. **Base real de operador**: último ZIP completo `scavium-netgen-phaseX.impl26.iter6525-6528.1.implementado.zip` (DEV 6528.1 PASS; TESTNET binario 6524 con roles 6525 activados). Nueva entrega local **6529–6533** diferencial acumulativa sobre 6528.1, **sin aplicar aún**. Próxima iteración **6534**.

## Evidencia operativa de PX5.1 reportada por operador

- `--plan` PASS: admin CONFIGURED; operator/viewer NOT_CONFIGURED.
- `--prepare` PASS: admin UNCHANGED; operator/viewer STAGED, secretos sólo en candidato root-only; no servicio reiniciado en esa fase.
- `--activate` PASS, mode `ACTIVE_VERIFIED`, admin/operator/viewer AUTHENTICATED, backup raíz `/etc/scavium-faucet/scavium-faucet.env.pre-px51-6525-af38f83400814ec3.bak`, exit 0. No secretos fueron compartidos.
- Verificación independiente `accept-impl26-px51-roles-readonly-6520.py`: PASS, `separation_of_roles=IDENTITY_VERIFIED_READ_ONLY`, `mutation_authorization=NOT_TESTED_LIVE`; systemd `active`, health y ready PASS; exit 0.
- Tests Go de rutas y denegaciones efectivos en router embebido PASS local. **Criterio técnico de separación de identidades cerrado**; para cierre de hito general registrar custodia de tokens operator/viewer en bóveda y aprobación de responsable. No solicitar POST en vivo para acreditar denegación.

## 6529–6533 implementaciones reales

- **6529 — Consolidación PX5.1:** dictamen de matriz con evidencia real de 3 roles, frontera clara entre identificación probada en vivo y autorización validada offline. No se toca código productivo de roles.
- **6530 — PX1 identidad de datos:** nuevo verificador `scripts/impl26/verify_px1_row_identity_6530.py`, confirma campos de identidad y material firmado por fila sobre backup/migrado/restaurado; rechaza cambios con conteos iguales, corruptos, symlinks, sidecars y hashes alterados.
- **6531 — PX1 integración obligatoria y regresión Go:** wrapper 6491 usa el verificador de identidad después del bundle Go; extiende pruebas 6491 y añade nueve pruebas SQLite reales de equivalencia/alteración. Dos tests Go de 6475/6335 tenían `101` embebido pese a existir **111 migraciones**: se sustituye por `len(migrationNames6330())`, conservando exigencia del corte histórico inicial 68. No se modifican archivos SQL ni reglas del migrador.
- **6532 — PX5.4:** `compare_px54_failover_copies_6532.py` compara en dos copias SQLite consistentes los registros completos y journals, con siete tests negativos/positivos. No accede a base productiva ni a nodos RPC.
- **6533 — PX6.1:** dos RPC deben coincidir también en identidad y `to/value` de `eth_getTransactionByHash` del pago histórico nativo (1 SCAV), antes de declarar PASS de observación; se prueba con servidores JSON-RPC locales y datos adulterados. Actualización del mock de observación y nuevos tests, sin cambio Go productivo.

## QA real

- Python PX1/PX5.4: **24 tests PASS** por pasada, dos pasadas de runner.
- Python PX6.1: **16 tests PASS** por pasada, dos pasadas, servidores mock localhost, sin RPC real.
- Go `httpapi` / `admin` matriz 5418 + whoami 6519 + permisos 4695: PASS en ambas pasadas.
- Go mantenimiento `sqlite-upgrade-rehearsal`: primera corrida detectó **dos expectativas históricas desactualizadas**, resultado FAIL; corregidas basándose en el catálogo real embebido. Repetición posterior PASS en dos pasadas. Ejecución aislada adicional PASS.
- `py_compile` y `bash -n`: PASS por separado. Runner combinado alcanzó límite de la herramienta **después** de imprimir PASS de todos los bloques de ambas pasadas; **no atribuir salida final del runner que no se observó**. Runner anterior 6529–6532 completo emitió PASS ×2. Suite integral/race no ejecutada por acuerdo.
- Sin cambio en TESTNET, servicio, entorno, DB productiva ni sender. Sin nuevos pagos, reinicios, RPC externos ni pruebas integrales.

## Hitos y límites

PX5.1 identidad y roles técnicos validados; falta respaldo organizativo de bóveda. PX5.2 consulta histórica web aceptada; wallet pendiente de agregar red SCAVIUM Testnet. PX1 exige copia SQLite legada auténtica. PX5.4 exige failover supervisado + cadena/RPC. PX6.1 exige dos operadores RPC reales y política de finality QBFT. PX5.3 custodios/hardware; PX5.5 integrales/race diferidas. **Nuevos hitos generales cerrados: 0. Global histórico 82% / pendiente 18%; PX X.5 no recalculado sin ponderación.**

**Aplicación**: puede continuar acumulándose sobre DEV 6528.1; antes de ejecutar sobre copia legada real o preparar drill failover, aplicar 6529–6533 en DEV, runner focal, compilar `bin/sqlite-upgrade-rehearsal` si corresponde. No requiere migración Phase30 ni despliegue de binario Faucet (no hay cambio productivo del servicio). ZIP siguiente debe usar base aplicada confirmada por el operador.
