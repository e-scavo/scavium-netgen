# SCAVIUM Faucet — Implementación 26 — PRÓXIMA TAREA Corte6457

**Última base APLICADA confirmada: 6428; último ZIP generado: 6429–6457, NO aplicado; próxima iteración 6458.** Mantener incremental acumulativo `6429–N`, política normativa `SCAVIUM_Faucet_Impl26_POLITICA_CIERRE_HITOS.md` y tres archivos de continuidad. Priorizar cierre de hitos generales e integraciones, hardening marginal posterior.

## Próximos cierres técnicamente ejecutables

1. **PX5.4 y PX6.1:** integrar prueba local del reconciliador de journales detached frente a recibos canónicos/fork y reinicio, demostrando separación entre inspector read-only y transición fenced autorizada; ni rebroadcast, ni liberación ambigua. El diagnóstico ya se cruza con inventario worker (6452–6455). EVM real es dependencia externa.
2. **PX5.2/PX5.1:** usar aceptación Web y proxy real de laboratorio previos para identificar sólo código faltante al ejecutar navegador/wallet/CAPTCHA/host real. Flutter Web/Android no está en repo, no detener otros trabajos.
3. **PX5.3:** comprobar aceptación de overlap→promoción→rechazo público de clave antigua con custodios reales, sin manipular claves privadas desde el repo; CLI de dos firmas disponible.
4. **PX1:** cuando haya copia legada consistente del usuario, ejecutar rehearsal 069–101/rollback/restore con verificación de bundle y adaptar errores concretos, sin cambiar SQL preventivamente.
5. **PX5.5/transversal:** no ejecutar suite SQLite integral, `go test ./...`, race general ni E2E prolongados aún; contención y auditoría profunda al final, salvo bloqueantes.

**Estado:** PX1/PX5.1/PX5.2/PX5.3/PX5.4/PX5.5/PX6.1/transversal sin cierre general 100%. Código local se pudo ampliar en PX5.4 y PX6.1; externos siguen pendientes en todos. Global histórico **82% / 18%**, +0 puntos por falta de recálculo ponderado auditado, PX5/X.5 no ponderado.

**Al entregar:** auditar diff desde snapshot 6428 y preservación de 6429–6457, append-only, SQL 001–101/deps intactos, CRC, SHA256, DIFF, tres docs y reconstrucción independiente exacta. Avisar APLICAR o NO APLICAR.
