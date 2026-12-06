# Implementación 26 — Matriz de cierre general, corte 6500 (2026-12-06)

**Base aplicada DEV:** 6495, confirmada por operador con ZIP acumulativo completo, build 16 ejecutables PASS y runner 6492–6495 PASS. **Delta nuevo:** 6496–6500 preparado sobre 6495, no asumido aplicado. **TESTNET:** último binario confirmado 6488.24; validación histórica SQLite+RPC+API del mismo pago PASS. No se ejecutaron aceptaciones externas ni operaciones del VPS en este corte.

| Hito | Capacidad disponible / evidencia | Lo que falta para cierre general |
| --- | --- | --- |
| PX1 | 6491 ensayo upgrade/restore sobre clon y regresiones sintéticas PASS | Copia SQLite legada representativa del operador, migración/rollback real en copia, cotejo registros 069–101 y evidencia |
| PX5.1 | 6489 sonda HTTPS pública, 6499 comando `--external` independiente | Ejecución desde red exterior no privilegiada, firewall/XFF y roles con credenciales bajo control operador |
| PX5.2 | TESTNET .24: pago/tx individuales reales PASS; .29 historial/polling; 6492–6494 aislamiento+idempotencia+singleflight; 6496–6498 firma tardía/2xx ambiguo/resultado de cuenta anterior; 6499 `--vps` acepta historia y elegibilidad | Aplicar 6496–6500, desplegar Phase30 con backup y validar historial real, browser Wallet/CAPTCHA, UI manual, UX y adaptadores Flutter/Android externos |
| PX5.3 | 6495 CLI de firmas Ed25519 desde archivos, tests con dos custodios sintéticos | Dos custodios independientes reales, promoción/revocación aprobada, hardware, responsabilidades y evidencia independiente |
| PX5.4 | Reinicio systemd real PASS; 6488.29 failover de watcher sintético PASS | Ensayo supervisado de caída primaria/restauración con estados durables y cero reenvío en VPS |
| PX5.5 | Suites focales, builds y regresiones locales | Integrales/race/E2E larga/carga diferidas por acuerdo |
| PX6.1 | Pago canónico real PASS; .25 doble RPC; 6500 observación QBFT doble RPC por anclas/validadores | Dos proveedores **independientes** reales, ejecución de las herramientas sobre ellos, criterios de finalidad real QBFT/reorg y decisión operativa |
| Transversal | Auditoría append-only, protocolos de continuidad, manifiestos, rollback Phase30 | Consolidación de evidencias externas y cierre documental por hito |

**Cierres generales nuevos 6496–6500: 0.** Capacidades funcionales locales nuevas: 5. **Global histórico: 82% cumplido y 18% pendiente. PX5/X.5: sin denominador ponderado auditado, no se inventa porcentaje.**

**Decisión:** aplicar delta 6496–6500 en DEV sobre 6495, ejecutar runner y build; no desplegar en TESTNET hasta plan Phase30 y respaldo verificado. La aceptación PX5.1 se ejecuta **fuera del VPS**, mientras PX5.2 sobre SQLite+RPC se ejecuta **en VPS**. Ambas son observaciones de solo lectura y no requieren una nueva transferencia.
