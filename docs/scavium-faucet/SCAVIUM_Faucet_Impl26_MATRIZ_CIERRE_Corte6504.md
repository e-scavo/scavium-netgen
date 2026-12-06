# Implementación 26 — Matriz de cierre general, corte 6504 (2026-12-06)

**Base aplicada DEV:** 6500, verificada por operador con ZIP full, 16 builds y runner focal x2. **Delta preparado:** 6501–6504 sobre esa base; no aplicado hasta confirmación. **TESTNET:** última versión confirmada 6488.24; verificador SQLite+RPC+API histórica PASS. No se accedió a producción ni se emitieron fondos.

| Hito | Capacidad y evidencia disponible | Pendiente verificable para cierre general |
| --- | --- | --- |
| PX1 | 6491 ensayo upgrade + restore sobre copia y pruebas sintéticas PASS | Copia SQLite histórica representativa; comprobar migraciones, igualdad lógica y restore con evidencia operatoria |
| PX5.1 | 6489 y 6499 red exterior y delimitación de privilegios | Test de firewall, XFF, HTTPS, roles y admin desde red realmente no privilegiada, más evidencias |
| PX5.2 | Pago real confirmado por 6488.24; historial 6488.27; aislamiento y antifraude UI 6492–6498; **6501–6504 fail-closed status/config, identidad de lectura, CAPTCHA idempotente y pausa en firma Wallet**, pruebas locales PASS | Aplicar 6501–6504, desplegar Phase30 con backup/rollback y aceptar historial del pago histórico, UI Wallet/Manual, CAPTCHA, reintentos, casos ambiguos y clientes Flutter/Android externos |
| PX5.3 | CLI 6495 acepta dos firmas Ed25519 desde archivos, tests criptográficos | Custodios independientes y hardware, procedimiento de rotación/revocación con evidencia formal |
| PX5.4 | Reinicio systemd real PASS; 6488.29 failover sintético watcher PASS | Caída y recuperación real de RPC primaria, recuperación durable y ausencia de rebroadcast en VPS controlado |
| PX5.5 | Builds/tests focales reiterados | Integrales, race y E2E larga diferidas por acuerdo |
| PX6.1 | Pago canónico TESTNET PASS; segundo RPC 6488.25; observación QBFT doble 6500 sintética PASS | Dos RPC operativamente independientes, verificación dual real y criterio de finalidad QBFT soportado por evidencia independiente |
| Transversal | Auditoría append-only, matriz, ZIP diferencial, hash manifest, scripts de despliegue seguro | Formalización final por criterios externos/hito y pruebas de cierre de integración |

**Cierre del bloque 6501–6504:** 4 capacidades funcionales completadas con pruebas focales, **ningún hito general nuevo cerrado (0)**. Progreso global histórico **82% / 18%** sin recálculo y **X.5 sin denominador ponderado auditable**. No inventar porcentaje.

**Decisión:** APLICAR en DEV sobre 6500 y ejecutar runner focal y build. NO desplegar en VPS sin supervisión, aceptación local y migración Phase30 con backup/rollback; NO emitir nuevo reclamo.
