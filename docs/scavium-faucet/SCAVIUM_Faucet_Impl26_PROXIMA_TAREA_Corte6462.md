# SCAVIUM Faucet — Implementación 26 — PRÓXIMA TAREA Corte6462

**Base aplicada 6428; generado último 6429–6462 NO aplicado; próximo 6463; ZIP acumulativo 6429–N.** Política permanente `SCAVIUM_Faucet_Impl26_POLITICA_CIERRE_HITOS.md`: prioridad a cierres funcionales generales, seguridad crítica intacta, hardening marginal luego. Tres documentos de continuidad, auditoría append-only y reconstrucción obligatorios.

## Siguientes trabajos autónomos ordenados

1. **PX5.4:** evaluar si faltan funciones operativas en reconciliación supervisada *con autoridad separada* (las rutas de worker y Store ya superan E2E sintético de journal detached en 6458 y 6460). Reforzar procedimiento de incidentes ambiguos sin automatizar pago ni liberar fences. Si solo resta RPC real, marcarlo bloqueado y avanzar.
2. **PX5.2/PX5.1:** verificar integración de Web/hCaptcha/Turnstile/reCAPTCHA sobre navegador real cuando esté disponible; Flutter Web/Android no está en este repositorio. Localmente explorar únicamente pendientes de código demostrables, evitar hardening exploratorio.
3. **PX5.3:** ensayo completo de doble custodio con configuración/roles independientes y validación de promoción; hardware/operación real ajenos al entorno. La prueba HTTPAPI overlap/promoción/rechazo y el CLI están implementados.
4. **PX1:** utilizar una COPIA consistente del SQLite representativo cuando usuario la proporcione; ejecutar `sqlite-upgrade-rehearsal` y `--verify-bundle`, comprobar rollback real, sin modificar SQL 001–101 preventivamente.
5. **PX6.1/PX5.5/transversal:** reorg/finality con EVM real cuando disponible; suites generales/race/SQLite integral/E2E prolongados diferidas por acuerdo. Contención sostenida y hardening no bloqueante después de cierres funcionales.

Informar por hito qué falta de código, integración, aceptación externa y seguridad; continuar con bloque autónomo si otro depende de infraestructura. Global histórico **82% / 18%**, sin recálculo ponderado ni hito general 100% cerrado. Próxima entrega ZIP diferencial acumulativo desde la base 6428, CRC/SHA256, auditoría y tres documentos nuevos. **Decisión actual: continuar acumulando, NO APLICAR**.
