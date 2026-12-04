# SCAVIUM Faucet — Implementación 26 — HANDOFF Corte6434

**Base última aplicada confirmada: 6143; snapshot fuente recibido: corte 6428; última iteración de código: 6433; cierre documental/validación: 6434; siguiente: 6435.** El usuario no escribió confirmación expresa de aplicación de 6428 en esta conversación. Por ello, el ZIP **6144–6434** sigue siendo el diferencial acumulativo principal respecto de 6143. También se ofrece ZIP **6429–6434** para instalaciones donde el usuario confirme haber aplicado 6428. No mezclar rutas ni interpretar un ZIP como autorización para pruebas de emisión o cambios de SQLite.

## Política de continuidad entre conversaciones

Prevalece `SCAVIUM_Faucet_Impl26_POLITICA_CIERRE_HITOS.md`: **prioridad absoluta al cierre funcional de hitos generales**, corrigiendo bloqueantes de seguridad/correctitud durante el desarrollo; posponer hardening marginal no bloqueante. Continuar con múltiples ciclos reales y pruebas focales. No solicitar al usuario suites integrales hasta el cierre pertinente; Flutter/EVM real/infraestructura externa no bloquean tareas autónomas.

## Cambios implementados

| Iteración | Entrega concreta | Evidencia |
|---|---|---|
| 6429 | CLI `operator` con decisiones seguras para ausencia de recibo, ejecución fallida, no-canonicidad, corroboración, drift y RPC contradictorio; siempre `payout_authorized:false`/`fence_release_authorized:false` | Tests Go focales y CLI completo x2 PASS |
| 6430 | Widget recaptcha v2 en Web embebida, token callback, expiración y reset, actualización CSP | Node Web con POST captcha PASS |
| 6431 | HTTPAPI + SQLite + CAPTCHA verifier por HTTP: pruebas de IP con proxy confiable, IPv4/IPv6, XFF engañoso y fallback seguro | Go integration x2 PASS |
| 6432 | Runbooks PX5.4/PX5.2 con matriz operativa y contrato de validación externa | Dos guías nuevas |
| 6433 | HTTP CAPTCHA verifier ahora rechaza respuestas HTTP no-2xx aunque traigan éxito JSON | Regresión Go x2 PASS |
| 6434 | Regresiones Node, Go focal, vet, builds, auditoría append-only y paquetes de continuidad | Logs del corte y verificación de archivos |

**Regresión focal ejecutada:** 9 scripts Node Web/wallet; CLI Go completo `-count=2`; frontend y captcha Go completos `-count=2`; HTTPAPI tests seleccionados `-count=2`; `go vet` de CLI/frontend/httpapi/captcha/app; compilación binaria de faucet y CLI: PASS. **No ejecutado:** pruebas reales en EVM, SQLite del usuario, navegador/hCaptcha/Turnstile/reCAPTCHA reales, Flutter, red, custodios, hardware, suites integrales y race general.

## Estado de hitos generales

| Hito | Previo 6428 | Actual 6434 (local) | Código/integración aún pendiente | Externo / validación para cierre |
|---|---|---|---|---|
| PX1 | Ensayo sintético upgrade/restore | Sin cambio | Adaptar runbook/rollback según datos legados observados | Copia SQLite real 069–101, backup/restore/rollback |
| PX5.1 | Preflight nginx/systemd/TLS/proxy | Sin cambio | Integrar ajustes que revele preflight del entorno | Firewall, roles, XFF y TLS reales |
| PX5.2 | Web wallet, captcha parcial, resume | reCAPTCHA v2 y proof-IP/captcha HTTP local integrado y ensayado | Flutter Web/Android no está en este repo; adaptadores externos, E2E browser | Navegador/wallet, proveedores CAPTCHA y proxy HTTPS reales |
| PX5.3 | CLI rotación Ed25519 | Sin cambio | Protocolo de promoción/aprobación con custodios | Custodios independientes, hardware y rotación real |
| PX5.4 | RPC dual read-only y marker firmado | CLI añade matriz operativa estructurada y runbook de recuperación | Asegurar reconciliación humana autorizada sin rebroadcast ambiguo ni failover de emisión | Worker/sender, EVM RPC real y consenso/finality |
| PX5.5 | Regresiones focales | Nuevas suites focales PASS | Integración final de flujos autónomos | SQLite integral, `go test ./...`, race general, E2E largos diferidos |
| PX6.1 | Anclaje/recibos sintéticos | Matriz operativa sobre reorg no canónico | Evidencia de reorg/finality en integración | Reorg/finality con EVM real |
| Transversal | ACK/SQLite/linaje | Sin cambios de rutas de escritura | Contención restante y hardening residual posterior al cierre | Carga multiproceso sostenida |

**Global histórico 82% → 82% (+0 puntos), pendiente 18%. PX5/X.5 no ponderado. Cero hitos generales cerrados adicionalmente.** Integraciones locales nuevas NO equivalen a aceptación productiva.

## Restricciones de seguridad e integridad

- SQL 001–101 sin modificaciones; worker/sender/nonce manager/fences no modificados por recuperación.
- `recovery-inspect` no habilita broadcast ni eliminación de barreras, aun con observación dual confirmada; se exige revisión manual.
- Proxy/XFF solo de peer expresamente confiable, verificación CAPTCHA por servidor, no en navegador.
- Auditoría append-only; preservar íntegros PROMPT, HANDOFF y PRÓXIMA_TAREA anteriores.
- El snapshot completo 6428 está disponible en este diálogo, pero **no se adjuntó ZIP completo 6143**; la reconstrucción contra base 6143 no debe darse por comprobada aquí. Sí se puede comprobar la superposición diferencial sobre snapshot 6428 y la correspondencia de todos los archivos modificados.

## Próxima acción autónoma

Retomar en **6435**, priorizando entrega de cierre funcional en PX1/PX5.1/PX5.3 que no dependa de nuevas suites integrales ni del Flutter ausente. Mantener PX5.4 preparado para prueba controlada con EVM real y PX5.2 para prueba navegador/CAPTCHA reales, pero avanzar las integraciones independientes restantes. Si se confirma explícitamente «apliqué 6428», fijar la base a 6428 y usar diferenciales `6429–N` en adelante. Si no, conservar base 6143 y acumulativos `6144–N`.
