# SCAVIUM Faucet — HANDOFF Impl26 PhaseX — Corte 6545 (2026-12-06)

## Base y cronología

- Base DEV confirmada por el operador: ZIP completo **6541** (`scavium-netgen-phaseX.impl26.iter6539-6541.implementado.zip`), runner PX5.4 15+12 tests ×2 PASS, exit 0.
- TESTNET: **binario 6524** activo, tres roles admin/operator/viewer habilitados y autenticados, `health`/`ready` PASS. No cambio en binario Faucet ni env por 6542–6545.
- Evidencia real PX5.4: captura online SQLite consistente de 23 reclamos, SHA256 `d0a504abe2ca919b8858b0719895f8d42d9053069a87438b92ddb1889f5a1df9`, 2 pausados históricos, preflight `REVIEW_REQUIRED` solo por pausados, 0 unresolved, 0 signed unresolved, 0 broadcast inflight y fence liberado. Revisión histórica de ambos reclamos **aceptada** anteriormente por el operador; mantener cuarentenas, no reabrir su investigación ni reintentar.
- Infraestructura confirmada: **DOS RPC YA OPERATIVOS Y CONFIGURADOS**; segunda VPS del **Faucet** no disponible todavía (posible en algunos días). No confundir RPC con segunda instancia Faucet.
- NUEVO incremento 6542–6545 aún **NO aplicado por el operador**. Diferencial sobre 6541. Próxima numeración **6546**.

## Implementación real 6542–6545

- 6542: `scripts/impl26/accept_px61_configured_rpc_6542.py`: puente entre configuración root-only existente y el verificador QBFT histórico; selecciona primary + secondary index, `--plan` sin red, `--execute` solo RPC allowlisted de lectura (HTTP POST es transporte JSON-RPC).
- 6543: tests offline: URLs privadas, quoting de EnvironmentFile, duplicados, permisos, no exposición de secretos, rechazo de endpoints HTTP públicos, observación sintética de dos nodos y evidencia 0600 con no-overwrite, errores de cadena.
- 6544: `inspect_px1_legacy_source_6544.py`: inspección de candidata SQLite legada OFFLINE, prefijo de migrations, tablas base, integridad, hashes estables, archivos privados, exclusión de DB viva y WAL. No hace migración ni demuestra procedencia.
- 6545: corrección del módulo para instalación conjunta en directorio protegido del VPS, ruta de evidencia 0700 root-only, tests negativos y runner focal x2, documentos y auditoría.

## QA y bloqueos

- Runner `scripts/check-impl26-functional-6542-6545.sh`: PX6.1 bridge 12 tests (más negativos de evidencia), regresiones QBFT históricas 18, PX1 inspector 10 por pasada, `ResourceWarning` como error, sintaxis Python/Bash. No suite general, race, VPS ni RPC externo durante elaboración.
- **PX6.1**: dos endpoints ya disponibles, falta ejecutar la observación real, constancia de operadores independientes y criterio de finalidad QBFT. NO marcar finality ni independencia por URL distinta.
- **PX1**: falta copia legada auténtica independiente del estado actual para rehearsal offline.
- **PX5.1**: autenticación y matriz Go PASS, bóveda/custodia segregada pendiente confirmación.
- **PX5.2**: historial web PASS, MetaMask requiere alta de SCAVIUM Testnet.
- **PX5.3**: custodios/hardware; **PX5.4**: failover 2da VPS Faucet; **PX5.5**: integral/race diferidas.

## Protocolo

Priorizar cierres funcionales, seguridad crítica, iteraciones reales, pruebas focales, ZIP incremental acumulativo. Mantener el histórico append-only y tres documentos. No exponer URLs RPC, env, claves ni SQLite privada. No tocar TESTNET sin plan/aceptación y preservar respaldos. Históricos **82% global / 18% pendiente**; X.5 no recalculado por falta de ponderación. Nuevos hitos generales cerrados en 6542–6545: **0**.
