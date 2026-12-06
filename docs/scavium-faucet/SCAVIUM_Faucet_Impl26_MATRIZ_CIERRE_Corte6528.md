# Matriz de cierre — SCAVIUM Faucet Impl26 — Corte 6528

**Base operativa aplicada**: DEV+TESTNET **6524**, confirmada por el operador el 2026-12-06. Nueva entrega **6525–6528 local no aplicada**. Avance general histórico 82%, pendiente 18%, denominador específico X.5 no publicado de forma ponderada.

| Hito | Evidencia aceptada | Entrega 6525–6528 | Para cierre completo |
| --- | --- | --- | --- |
| PX1 | fixtures/ensayo CLI offline | sin DB legada real | copia histórica legada SQLite realmente consistente, rehearsal + restore sin afectar producción |
| PX5.1 | borde HTTPS/HSTS, aislamiento, XFF y admin PASS; `whoami` admin HTTP 200 / anon 401; operator/viewer no configurados (PARTIAL) | staging+activación de tokens independientes con rollback y pruebas de denegación Go en router | activación real supervisada de operador+visor; tres identidades PASS y matriz operativa documentada |
| PX5.2 | **consulta histórica web por ID, historial y Check this claim: PASS navegador TESTNET 6524**, TX, dirección, monto y estado coinciden; CAPTCHA visual positivo | sin cambios funcionales web | configurar red SCAVIUM en MetaMask (causa conocida de conexión no exitosa), validar wallet sin generar nuevo pago; reconciliar restantes criterios de su matriz |
| PX5.3 | tests software | sin cambio | custodios + hardware independiente, evidencia operativa |
| PX5.4 | reinicio real systemd PASS | sin cambio | failover supervisado y no rebroadcast |
| PX5.5 | múltiples focales+build usuario PASS | nuevos focales x2 PASS | suite integral/race diferidas por acuerdo |
| PX6.1 | comprobación sintética dual QBFT+recibo en 6524 | etiquetas de procedencia, archivo JSON privado sin RPC URL, tests negativos | dos operadores realmente independientes; observación real y evidencia de finalidad QBFT bajo política formal |

**Nuevos hitos generales cerrados en 6525–6528**: 0. **Criterio PX5.2 cerrado por aceptación previa**: consulta histórica de reclamos en navegador TESTNET. **Global**: 82% completo, 18% pendiente (no aumentar por tests ni archivos). **PX X.5**: no hay ponderación defendible disponible para actualizarlo.
