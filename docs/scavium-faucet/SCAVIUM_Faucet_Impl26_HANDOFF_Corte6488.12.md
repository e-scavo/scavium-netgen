# SCAVIUM Faucet - HANDOFF Corte6488.12

**Repositorio aplicado confirmado:** 6488.10. **VPS testing:** binario 6488.9, servicio detenido por el operador ante fallos reales de renovación del fence. `NTPSynchronized=yes`; tabla de fence libre al detenerse: generación 377, owner vacío, expiry epoch. No borrar SQLite ni modificar su fence. Logs observados: pérdida de lease durante inspección inicial y postflight, reinicios.

**Nuevo diferencial generado (pendiente de aplicación): `6488.11-6488.12` sobre 6488.10.** 6488.11: aumento localizado del TTL de la recuperación productiva a 30s para superar busy_timeout 5s, manteniendo comprobaciones y rechazo de autoridad obsoleta. 6488.12: migrador conserva estado detenido del servicio previo durante rollback, evitando reiniciar el binario antiguo problemático. Dos correcciones funcionales dirigidas, no hardening marginal.

Las pruebas focalizadas Go y Python se ejecutaron offline; `go vet` y build Faucet PASS. No se ha ejecutado EVM real tras el cambio. Este ajuste es una hipótesis técnica fundada, no prueba de causa única ni de solución definitiva en VPS.

**Acción:** aplicar ZIP en desarrollo, recompilar `bin/scavium-faucet`, revisar --plan y backup antes de actualizar la VPS. Si el deployment PASS, observar estabilidad del worker ANTES de claim, CAPTCHA, EVM. Si falla, dejar servicio detenido y enviar logs. Leer guía `phasex-impl26-testing-fence-incident-6488.12.md`. Mantener diferidas pruebas integrales. Histórico global 82% / 18%; cero hitos generales 100%. Política permanente de cierre funcional vigente.
