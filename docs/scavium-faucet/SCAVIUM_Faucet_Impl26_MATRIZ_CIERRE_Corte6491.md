# Implementación 26 — Matriz de cierre general, corte 6491 (2026-12-06)

**Base efectiva DEV aportada y confirmada por el operador:** `6488.29` (`scavium-netgen-phaseX.impl26.iter6429-6488.29.implementado.zip`). El operador ejecutó `make clean && make build` PASS (16 ejecutables) y `check-impl26-px52-px54-6488.29.sh` PASS. **TESTNET: último binario confirmado 6488.24**; ninguna prueba o despliegue nueva de este corte en VPS.

| Hito | Evidencia/capacidad validada | Cierre pendiente (sin inventar prueba externa) |
| --- | --- | --- |
| PX1 | Rehearsal Go preexistente snapshot + migración + restore; 6491 orquestador que exige copia histórica, prefijo exacto, bundle verificado y hash fuente inalterado; 5 pruebas de orquestación x2 PASS | ejecutar sobre copia **representativa real** de SQLite histórico, revisar migraciones 069+ y restauración bajo operador. Pruebas Go focales adicionales iniciadas aquí pero excedieron tiempo de compilación, **NO PASS** |
| PX5.1 | Validación de nginx/systemd/TLS estática previa; 6489 sonda HTTPS read-only con chain ID, CSP/cabeceras y dos admin GET 401; 18 casos Python x2 PASS (incluye 12 preexistentes) | ejecutar desde red externa + revisar firewall, XFF, HTTPS real, roles con cuentas del operador, no compartir tokens |
| PX5.2 | TESTNET .24: 1 SCAV real confirmado y coherente SQLite/RPC/API; .29 historial y polling PASS en DEV; 6490 gate opt-in de paridad entre status/eligibility públicos, 25 pruebas x2 PASS | desplegar .29 controladamente con Phase30, aprobar historia/status/UX real, navegador/wallet/CAPTCHA y cliente Flutter externo |
| PX5.3 | Dual custodio y rollover simulados anteriormente | custodia/hardware independiente, promoción controlada y aceptación de clave retirada bajo operador |
| PX5.4 | Reinicio real systemd PASS (.24), simulación failover Watcher PASS (.29) | failover supervisado en VPS con barreras durables y sin reenvíos; preservar cuarentenas |
| PX5.5 | suites focalizadas nuevas PASS | pruebas integrales/race/E2E prolongados diferidas por acuerdo |
| PX6.1 | canonicalidad pago real PASS, verificador RPC doble disponible (.25) | segundo nodo/operador verdaderamente independiente y criterio de finalidad QBFT/reorg operativo |
| Transversal | auditoría append-only, protocolos de seguridad de envío inalterados | aceptación multiproceso larga, cierre documental final, hardening marginal después de hitos |

**Hitos generales nuevos cerrados: ninguno.** Hitos parciales aceptados: pago y publicación del hash SQLite/RPC/API en .24 y reinicio systemd; este corte prepara aceptación externa, no atribuye su ejecución. **Global histórico 82% cumplido / 18% pendiente**: no hay denominador fiable para recalcular. PX X.5 no ponderado ni extrapolado.

**Decisión:** continuar acumulando sin aplicar 6489–6491 inmediatamente, ya que las intervenciones nuevas son exclusivamente scripts de aceptación y pruebas, sin cambios en Go productivo, SQLite DDL, firma, worker, watchdog, frontend o configuración de VPS. La próxima implementación debe retomar capacidades principales desbloqueables; al alcanzar un bloque que necesite pruebas de DEV, aplicar el delta completo. Si se usa 6489–6491 antes, hacerlo **solo sobre 6488.29**; no requiere `make build` ni migración Phase30 por sí solo.
