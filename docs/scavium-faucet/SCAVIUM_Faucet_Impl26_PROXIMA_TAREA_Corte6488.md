# SCAVIUM Faucet — Implementación 26 — PRÓXIMA TAREA Corte6488

**Última base APLICADA: 6428. Generado acumulativo: 6429–6488, aún NO confirmado aplicado. Siguiente iteración 6489.** Mantener 6429–N salvo confirmación explícita de nueva base. Leer `SCAVIUM_Faucet_Impl26_POLITICA_CIERRE_HITOS.md`, PROMPT/HANDOFF Corte6488, auditoría estática append-only y guía de testing 6488.

**Prioridad obligatoria:** cierre funcional general primero, seguridad crítica intacta, hardening no bloqueante después. **Se recomienda ahora el despliegue en testing aislado** para destrabar aceptación real. No pedir jamás que el usuario envíe claves privadas por chat, ZIP ni documentación; usar wallet descartable local 0600 si se autoriza el modo firmado.

1. **PX5.1/PX5.2:** aplicar acumulativo 6429–6488 únicamente sobre testing con backup previo; ejecutar `staging-acceptance` read-only con host y chain ID esperados, preflight de nginx/firewall/RPC público con pin de génesis, y navegador/wallet/CAPTCHA reales. Solo con autorización explícita ejecutar el modo firmado para un reclamo de test con token CAPTCHA legítimo, clave de test local, doble confirmación y `--expect-dry-run`. Conservar claim ID y evidencia. Si no está disponible testing, seguir tareas independientes.
2. **PX1:** realizar inspección sin escritura de copia histórica con migraciones exactas 001–068, luego ensayo 069–101 y `--verify-bundle`; nunca alterar SQLite de producción. Registrar problemas reales para corregir código si corresponde.
3. **PX5.3:** ensayar custodios separados, fases overlap→promoted y rechazo del custodio viejo en testing real; no incluir claves privadas.
4. **PX5.4/PX6.1:** contrastar journal/receipt/finality con RPC EVM testing real; toda decisión de recuperación permanece manual y bajo fences. La prueba signed-claim del nuevo CLI NO autoriza rebroadcast ni implica confirmación/finality.
5. **PX5.5/transversal:** pruebas focalizadas para nuevas correcciones, integrales SQLite/general/race/E2E prolongados siguen diferidos. No abrir hardening marginal mientras existan cierres autónomos pendientes.

Para cada hito indicar código/integración/external/criterio de cierre. Global histórico 82% / pendiente 18%, PX5/X.5 sin ponderación; cero hitos generales cerrados. Continuidad incremental: auditoría append-only, SHA256, DIFF, tres docs de corte, CRC y reconstrucción independiente desde base aplicada 6428; SQL 001–101 y dependencias sin cambios. **Decisión Corte6488: APLICAR en testing aislado, NO en producción; confirmar aplicación antes de modificar base histórica.**
