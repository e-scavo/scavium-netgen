# SCAVIUM Faucet — Implementación 26 — PRÓXIMA TAREA Corte6488.3

**Base confirmada en desarrollo: 6488. Correctivo disponible 6488.1–6488.3 pendiente de aplicar;** cambiar la base a 6488.3 sólo tras confirmación. Próximo código funcional 6489.

1. Aplicar correctivo sólo al árbol local 6488. Repetir `make build` con Go 1.24 para crear `bin/staging-acceptance`, `bin/recovery-inspect`, etc. No iniciar suites integrales.
2. Desde VPS testing obtener inventario **sin valores secretos** de systemd/layout/paths/env, nginx -t, sqlite3 CLI y host público real. No borrar instalación funcional.
3. Configurar migrador Phase30 a paths reales; ejecutar `--plan` desde equipo de operador. Comprobar que SQLite está fuera de releases, respaldo consistente y ruta correcta. Revisar candidatos de env/nginx sin aplicar automáticamente; ejecución sólo tras revisión y autorización.
4. Después del upgrade en testing, ejecutar `staging-acceptance` de solo lectura y preflight de configuración real. Con aprobación expresa y wallet descartable probar reclamos/captcha/finality. No enviar claves privadas ni tokens.
5. Mantener cierre prioritario PX1, PX5.1–PX5.5, PX6.1/transversal; bloqueos externos se registran y se continúa lo autónomo. Suites SQLite integral, general Go, race y E2E prolongado diferidas. Global histórico 82%/18%, cero hitos generales 100%.

Manual corto: `phasex-impl26-testing-maintenance-corrective-6488.3.md`; política: `SCAVIUM_Faucet_Impl26_POLITICA_CIERRE_HITOS.md`. Auditoría estática append-only y tres documentos de continuidad presentes.
