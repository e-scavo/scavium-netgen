# SCAVIUM Faucet — Implementación 26 — PRÓXIMA TAREA Corte6488.7

1. **VPS:** asegurar que la ejecución anterior ya volvió a la versión vieja y crear drop-in `Environment=HOME=/var/lib/scavium-faucet` (no modificar `/nonexistent` en passwd ni deshabilitar lock). `systemctl daemon-reload`, comprobar estado, permisos y `GET /health`. No reiniciar manualmente si no se necesita.
2. **Dev:** aplicar incremental 6488.6–6488.7 sobre el 6488.5 confirmado, ejecutar `bash -n scripts/migrate-scavium-faucet-phase30.sh`, pruebas focales Python y `--plan`.
3. **VPS testing:** ejecutar migración con `MIGRATION_CONFIRM=yes`, `APPLY_ENV_CANDIDATE=no`, `APPLY_NGINX_CANDIDATE=no`; exigir preflight de HOME antes del backup, backup verificado y smoke PASS. No en producción.
4. **Aceptación:** `bin/staging-acceptance --base-url https://faucet.testnet.scavium.network --expect-host faucet.testnet.scavium.network --expect-chain-id 1987374788` sin wallet; revisar TLS, cadena y configuración. Sólo después preparar prueba firmada opt-in con wallet de test y CAPTCHA/roles pertinentes.
5. **Funcional 6489:** retomar pendientes y cierres generales sobre base APLICADA confirmada del repo (6488.7 sólo si confirmado), sin hardening marginal nuevo. Suites integrales SQLite/Go general/race/E2E prolongados diferidas. Cero hitos generales 100%, global histórico 82/18.

**Prioridad permanente:** cierre efectivo de hitos con seguridad crítica; política `SCAVIUM_Faucet_Impl26_POLITICA_CIERRE_HITOS.md`. No asumir que VPS está actualizada.
