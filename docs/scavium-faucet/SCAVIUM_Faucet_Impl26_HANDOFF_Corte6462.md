# SCAVIUM Faucet — Implementación 26 — HANDOFF Corte6462

**Última base APLICADA confirmada: 6428.** Último anterior generado `6429–6457` NO aplicado; actual `6429–6462` NO confirmado aplicado. Siguiente 6463, siempre `6429–N`. Directiva normativa `SCAVIUM_Faucet_Impl26_POLITICA_CIERRE_HITOS.md`: cerrar funcionalidad general antes del hardening marginal, sin sacrificar seguridad crítica. No atribuir validaciones externas.

## Iteraciones efectivamente realizadas

| Iter. | Resultado efectivo | Verificación |
|---|---|---|
| 6458 | Prueba conjunta inspector detached RPC dual + Store reconciliador fenced: falta receipt/confirmaciones o fork no ACK; canónico confirmado un solo ACK; reinicio sin doble pago | Primer compile FAIL por métodos ambiguos de fake RPC; corregido, Go focal PASS |
| 6459 | `sending_claim_id` y `sending_updated_at_utc` en JSON de inspector para reserva huérfana; sin modificar DB ni exponer firma/clave | Test contrato actualizado PASS |
| 6460 | Camino de arranque real `liveStartupRecovery475` sobre journal detached firmado: recibo ausente/fallido/fork bloquea; canon aceptado una sola vez; reapertura estable | Go focal PASS |
| 6461 | Regresión doble de inspector+app, HTTPAPI/rollover, PX1 rehearsal, go vet y compilaciones | PASS; `VALIDACIONES_Corte6462.log` |
| 6462 | Guía funcional, auditoría append-only, documentos de continuidad, manifest y ZIP acumulativo | `INTEGRIDAD_Corte6462.log` |

## Cierres e integraciones pendientes

| Hito | Capacidad local actual | Código/integración pendiente | Validación externa |
|---|---|---|---|
| PX1 | Rehearsal upgrade/restore + verificación de bundle; focal PASS | Ajustes solo si datos legados revelan problema | Migrar copia real 069–101, backup/rollback |
| PX5.1 | nginx, TLS y proxy local, CSP CAPTCHA, preflight | Ajustes para topología real si aparecen diferencias | Firewall, TLS, IP/XFF, roles en despliegue |
| PX5.2 | Web wallet/CAPTCHA/claim HTTPAPI local | Flutter Web/Android NO está en este repo; adaptadores en Flutter y ajustes browser | Wallet/CAPTCHA real, navegador, Flutter E2E |
| PX5.3 | CLI prueba de doble firma, HTTPAPI overlap/promoción/rechazo viejo en focal | Despliegue operacional, custodia/promoción | Custodios independientes y hardware, aceptación real |
| PX5.4 | Inspector read-only y Store/worker reconcilian journal detached en E2E local, ACK singular comprobado | Runbook supervisado sobre infraestructura y RPC real; decidir incidentes ambiguos sin rebroadcast | RPC EVM/worker real, auditoría, permisos humanos |
| PX5.5 | Suites focales PASS | Integración y aceptación final de los hitos | SQLite integral, `go test ./...`, race, E2E largos diferidos |
| PX6.1 | fork/finality/reorg sintéticos al inspeccionar y en worker | Integración con consenso real | Reorg/finality EVM real |
| Transversal | ACK/signed journal/fences en pruebas de reinicio | Contención sostenida/hardening posterior | Carga multiproceso real |

**Ningún hito general 100% cerrado.** Global histórico **82%**, pendiente **18%**; variación 0pp sin recálculo auditable; PX5/X.5 sin ponderación independiente. No probar en este turno EVM real, custodios, SQLite legada real, Flutter o red productiva. Migraciones SQL 001–101 intactas y rutas productivas de emisión no alteradas. La mejora productiva 6459 es observacional.

**Decisión: NO APLICAR todavía.** Continuar acumulando funcionalidades y registrar bloqueos externos; no solicitar integrales todavía.
