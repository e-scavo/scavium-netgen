# SCAVIUM Faucet — Implementación 26 — HANDOFF Corte6442

**Base aplicada confirmada expresamente: 6428.** Incremental anterior 6429–6434 generado, NO aplicado; actual **6429–6442** incremental acumulativo sobre 6428, NO aplicado. Próxima iteración 6443. **No aplicar 6434 y 6442 por separado.** Política permanente `SCAVIUM_Faucet_Impl26_POLITICA_CIERRE_HITOS.md`: cerrar hitos funcionales primero, seguridad crítica durante el cierre, hardening no bloqueante al final.

## Cambios locales efectivos (6435–6442)

| Iteración | Trabajo real | Resultado |
|---|---|---|
| 6435 | CSP nginx público para reCAPTCHA Web ya incorporado en el 6430 | Preflight y test positivos |
| 6436 | Verificación de CSP por proveedor en preflight (script/frame) | Pruebas de rechazo/aceptación |
| 6437 | CLI approver-rollover en modo de **dos firmas** del mismo digest, sin promoción | Go focal PASS, casos positivos/negativos |
| 6438 | `--probe-listeners` opt-in en preflight; verifica local backend/RPC/metrics/TLS | Python focal PASS, capturas simuladas |
| 6439 | Añadido connect-src CSP en Go y nginx, corrección js.hcaptcha.com omitido | Python PASS (10) y HTTPAPI focal PASS |
| 6440 | Procedimientos operativos PX1, PX5.1/2 y PX5.3 | Docs y criterios de aceptación |
| 6441 | Go focal, Node, Python, vet y builds de 3 comandos | PASS tras corregir error en comando vet original |
| 6442 | Auditoría append-only, manifiestos, CRC, paquete incremental, continuidad | Ver INTEGRIDAD_Corte6442.log |

**SQL migraciones 001–101 intactas; worker/sender/fences/nonce sin cambios.** No se emitieron transacciones ni se ejecutaron scripts de firewall ni modificación de servicios. El modo doble firma **no autoriza revocación ni promoción**; el CLI muestra `deployment_authorized=false`, `revocation_authorized=false`.

## Pendientes por hito

| Hito | Capacidad local anterior→actual | Código/integración pendiente | Validación externa/cierre |
|---|---|---|---|
| PX1 | ensayos SQLite 068→101 y restore → focal revalidado, procedimiento completo | Resolver sólo incompatibilidades que aparezcan en SQLite legada real | copia real, upgrade y rollback/restore verificados |
| PX5.1 | preflight proxy/TLS → CSP nginx y listener check opt-in | Adaptar topología distinta si preflight la detecta | nginx real, TLS, firewall cloud/host, IPv4/IPv6, roles y accesos |
| PX5.2 | Web CAPTCHA/proof-IP → CSP HTTPS alineado | Flutter Web/Android no está en este repo; ajustes tras navegador E2E | wallet, CAPTCHA, XFF y navegador reales |
| PX5.3 | ensayo firma individual → ensayo dos firmas de distinto custodio | Promoción sigue manual/autorizada; no guardar privados | custodios independientes/hardware, promoción/rechazo clave vieja, nonce auditado |
| PX5.4 | CLI recovery-inspect RPC dual operador → sin cambio de código | validación de flujo worker/reconciliación humana sin rebroadcast | RPC EVM/worker real y decisiones autorizadas |
| PX5.5 | suites focalizadas → nuevas PASS | integración autónoma restante | SQLite integral, general, race, E2E largos diferidos |
| PX6.1 | reorg/finality sintéticos → sin cambio | integración con consenso real | reorg/finality real |
| Transversal | ACK/SQLite/linaje → sin cambios productivos | contención y hardening residual posterior | cargas multiproceso sostenidas |

**Global histórico 82% → 82% (+0pp), 18% pendiente; X.5 no ponderado. Cero hitos generales cerrados al 100%.** Nada externo se ha certificado por tests locales. No ejecutado: SQLite integral, `go test ./...`, race general, E2E prolongados, ni pruebas sobre EVM, SQLite, nginx, firewall, custodios, CAPTCHA y Flutter reales.

## Siguiente intervención

Empezar **6443** usando el árbol completo al corte 6442. Priorizar tareas autónomas reales de cierre de PX5.4/PX5.2 y validadores de promoción/restore si aparece un hueco funcional; mantener el progreso en PX1/PX5.1/PX5.3 preparado para aceptación real. Si un bloque depende de usuario o hardware, pasar inmediatamente al siguiente. En cada entrega, ZIP diferencial acumulativo **6429–N** desde la base aplicada 6428, reconstrucción y audit append-only, tres documentos de continuidad nuevos, hashes y DIFF. **Decisión actual NO APLICAR** y continuar acumulando; no pedir suites largas todavía.
