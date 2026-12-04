# SCAVIUM Faucet - PROMPT MAESTRO Corte6488.12

**Base repo aplicada confirmada por usuario: 6488.10.** En VPS testing el binario 6488.9 fue instalado. La aceptación read-only y endpoints admin 401/401 pasaron, pero luego el worker cayó por expiración de fence. El usuario detuvo el servicio; `generation=377`, owner libre, expiración epoch, NTP sincronizado. No declarar resuelto sin nueva evidencia real.

**Corte actual generado: 6488.11-6488.12; NO confirmado aplicado.**

Prioridad normativa: cerrar hitos funcionales generales y sus integraciones, sin sacrificar seguridad crítica. Véase `SCAVIUM_Faucet_Impl26_POLITICA_CIERRE_HITOS.md`. No insertar nuevas tareas de hardening marginal antes de estabilizar testing. Mantener numeración 6488.x hasta aceptar puesta en marcha, después 6489.

6488.11 amplía el lease de reconciliación del callback productivo de 3s a 30s por incompatibilidad con busy_timeout SQLite de 5s, sin modificar pruebas de autoridad ni emisión. 6488.12 modifica rollback del migrador para preservar servicio inicialmente detenido. Tests focales reales PASS en laboratorio; ninguna prueba nueva en EVM real.

ZIP diferencial exclusivo desde 6488.10. Exigir auditoría append-only, 3 documentos de corte, DIFF/manifest/SHA256 y reconstrucción. Estado histórico global 82%/18% sin recálculo; PX5/X.5 sin ponderación independiente; 0 hitos generales cerrados.

NO reactivar worker en VPS antes de aplicar correctivo y comprobar respaldos. CAPTCHA y claim firmado siguen sin validación real. Suites integrales diferidas.
