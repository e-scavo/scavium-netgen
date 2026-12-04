# SCAVIUM Faucet — Implementación 26 — PRÓXIMA TAREA Corte6488.5

**Objetivo inmediato:** desplegar sin reinstalación el Faucet 6488.3+correctivo 6488.4–6488.5 sobre VPS **testing** anterior, conservando SQLite, env y nginx; empezar aceptación operativa real. No avanzar a hardening marginal.

1. Aplicar delta `6488.4–6488.5` sobre 6488.3 local; `bash -n scripts/migrate-scavium-faucet-phase30.sh`, opcional `python3 -m unittest -q scripts.test_scavium_faucet_migration_6488_4`. Builds Go del usuario ya PASS; correctivo solo scripts/docs/tests.
2. Repetir `--plan` con `DEPLOY_HOST=faucet.testnet.scavium.network`, `DEPLOY_USER=usuario`, `APP_PATH=/opt/scavium-faucet`, `LOCAL_BINARY=bin/scavium-faucet`, `SMOKE_BASE_URL=https://faucet.testnet.scavium.network`.
3. Si SSH/sudo y HTTP GET básicos funcionan, correr `--execute` con `MIGRATION_CONFIRM=yes`, `APPLY_ENV_CANDIDATE=no`, `APPLY_NGINX_CANDIDATE=no`; guardar salida sin tokens. Comprobar backup+hash+service/health/ready. Ante fallo, inspeccionar rollback y no restaurar SQLite automáticamente.
4. Desde dev: `bin/staging-acceptance --base-url https://faucet.testnet.scavium.network --expect-host faucet.testnet.scavium.network --expect-chain-id 1987374788`. Enviar salida sin secretos.
5. Después del PASS read-only, planificar pruebas con wallet descartable y consentimiento explícito; en testing actual CAPTCHA=disabled y DRY_RUN=false, no realizar todavía el claim activo. Revisar roles, firewall y CAPTCHA para cerrar PX5.1/PX5.2.

**No ejecutar:** suites SQLite integral, `go test ./...`, race general, E2E largo; no crear cuentas/llaves reales ni modificar prod. Pendientes PX1/PX5.1–PX5.5/PX6.1/transversal según HANDOFF. Hitos generales cerrados: 0; histórico 82% / 18% sin recálculo. Diferencial futuro después de base aplicada confirmada 6488.5: iteración 6489.
