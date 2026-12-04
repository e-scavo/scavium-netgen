# SCAVIUM Faucet — Impl26 — HANDOFF Corte6457

**Base APLICADA confirmada: 6428.** Anterior generado `6429–6451`, NO aplicado. Actual acumulativo `6429–6457`, NO confirmado aplicado. Próxima iteración **6458**. Política permanente de cierre: `SCAVIUM_Faucet_Impl26_POLITICA_CIERRE_HITOS.md`. Priorizar funcionalidades generales y seguridad imprescindible, hardening marginal después. Migraciones SQL 001–101 y go.mod/go.sum intactos.

## Iteraciones reales 6452–6457

| Iteración | Entrega concreta | Prueba/corrección |
|---|---|---|
| 6452 | PX5.4: inventario sending del inspector antes de declarar ausencia de marker/journal; `stranded_sending_without_journal` y `operator.code` manual | Primera prueba encontró URI SQLite mal construido en fixture; corregida y PASS |
| 6453 | PX5.4: `--report-file` crea JSON exclusivo 0600, idéntico a stdout y también ante retorno de revisión manual | Prueba de sobrescritura y reproducción PASS; después se añadió limpieza de reporte parcial ante error de escritura |
| 6454 | PX5.4: integración test real SQLite del mismo estado huérfano con worker startup habilitado/deshabilitado y poll preflight; nadie modifica status, journal o marker | Go app focal x2 PASS |
| 6455 | PX5.4/PX6.1: relectura de recibo y header canónico para journal detached antes de resultado positivo; reorg misma altura no corroborada | Go CLI: fork, cambio de status, cambio de recibo PASS |
| 6456 | Regresión de CLI completo, app focal x2, rotación Ed25519 focal; go vet y compilaciones | PASS, ver VALIDACIONES/BUILD_VET_Corte6457.log |
| 6457 | Guía operativa, auditoría append-only, tres documentos de continuidad, manifiesto, DIFF y ZIP con reconstrucción | ver INTEGRIDAD_Corte6457.log |

## Hitos (antes → ahora → faltantes)

| Hito | Capacidad 6451 | Integración hasta 6457 | Código/integración pendiente | Dependencia externa y cierre |
|---|---|---|---|---|
| PX1 | Rehearsal upgrade/restore sintético | Sin cambio | Adaptar únicamente errores reales en datos legados | Probar migraciones 069–101 y rollback/restore en copia SQLite real |
| PX5.1 | nginx/TLS local y CSP + proxy | Sin cambio | Ajustes topología tras aceptación host | Firewall/CA/TLS/roles/XFF reales |
| PX5.2 | Web CAPTCHA/proof-IP/claim local | Sin cambio | Flutter Web/Android no está en repo, ajustes por navegador real | Wallet, CAPTCHA, navegador/Flutter y E2E real |
| PX5.3 | CLI dual firma Ed25519 | Regresión focal PASS | Operación de promoción manual y aceptación con claves públicas de despliegue | Dos custodios independientes/hardware, overlap y exclusión vieja |
| PX5.4 | Inspector journal detached RPC dual; reconciliador worker con fence | **Inspector ya detecta sending sin journal y conserva evidencia**, prueba conjunta del preflight del worker | Recorrido de reconciliación supervisada con EVM real y autoridad humana | RPC/worker reales, no doble emisión, auditoría y continuidad operativa |
| PX5.5 | Focales PASS | Nuevos tests focales PASS | Cerrar integraciones en entornos reales | SQLite integral/general/race/E2E largos diferidos |
| PX6.1 | Receipts fork sintéticos | Reorg entre lecturas no produce corroboración falsa | Validación de consenso/finality en integración real | Reorg/finality EVM real |
| Transversal | ACK/nonce/fences | Ninguna ruta de pago/SQL tocada | Contención real e inspección de linaje pendiente | Multiproceso sostenido y hardening posterior |

**82% global histórico / 18% pendiente (+0pp)**, sin ponderación X.5. Ningún hito general cerrado 100%; sí cerrados dos contratos locales del diagnóstico y la prevención de un reporte RPC falso. No fingir validación externa. Se diferieron por acuerdo `go test ./...`, SQLite integral, race general y E2E prolongados.

**Decisión: NO APLICAR todavía**, seguir acumulando 6429–N desde 6428. Próxima iteración 6458: ensayos de reconciliación worker/chain mediante estado y RPC simulados, manteniendo operaciones no automáticas; si requiere EVM real continuar con otros pendientes autónomos.
