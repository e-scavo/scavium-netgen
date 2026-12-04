# SCAVIUM Faucet Implementación 26 — PRÓXIMA TAREA Corte6488.9

1. **Dev:** aplicar `6488.8–6488.9` sobre 6488.7, comprobar `bash -n scripts/migrate-scavium-faucet-phase30.sh`; no hace falta recompilar Go. No añadir cambios 6489 todavía.
2. **VPS testing:** confirmar que el rollback anterior dejó servicio activo, `/health` local OK, HOME y permisos válidos. Sin restaurar SQLite ni borrar instalación.
3. **Actualización:** repetir migrador con comando ya utilizado, `MIGRATION_CONFIRM=yes`, sin aplicar candidatos nginx/env. Verificar `[migrate] startup: local /health ready`, smoke público PASS y `[migrate] migration completed`. La espera puede tardar hasta 90s por diseño.
4. **Si falla:** no reintentar a ciegas; entregar logs del intento. Si readiness expira, investigar la fase exacta de RPC/SQLite/reconciliación con evidencia concreta, corregir mediante 6488.10+. No desactivar worker ni lock para hacer que pase.
5. **Si pasa:** ejecutar `staging-acceptance` solo lectura, revisar TLS, proxy, cadena y estado. Habilitar ensayos firmados únicamente después de revisar CAPTCHA, roles y test funds. Continuar cierres funcionales reales y luego iteración 6489.

Global histórico **82% / 18%**, ningún hito general completado 100%. Integrales SQLite/race/general/E2E largos diferidos. Política `SCAVIUM_Faucet_Impl26_POLITICA_CIERRE_HITOS.md` prioritaria.
