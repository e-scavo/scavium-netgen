# SCAVIUM Faucet — Implementación 26 — PROMPT MAESTRO Corte6488.7

**Base repo aplicada confirmada:** 6488.5 (ZIP completo entregado por usuario). **VPS testing:** despliegue nuevo 6488.5 falló durante inicio, migrador restauró binario previo. Diferencial correctivo **6488.6–6488.7** exclusivamente sobre 6488.5. **No asumir** que ya se aplicó en desarrollo ni que hay un servicio nuevo activo. Próxima iteración funcional 6489 tras reintento de testing y aceptación.

Prioridad normativa: cerrar hitos funcionales con pruebas operativas reales, luego hardening marginal; mantener protecciones de pago, fences, ACK, signer lock e identidad. `SCAVIUM_Faucet_Impl26_POLITICA_CIERRE_HITOS.md` y guía `phasex-impl26-staging-signer-lock-home-6488.7.md`.

Hallazgo: la cuenta de servicio con passwd HOME `/nonexistent` no permite `filepath.EvalSymlinks(os.UserHomeDir())`. Error real `resolve signer lock home: lstat /nonexistent` produjo 502. El migrador 6488.5 realizó rollback del ejecutable; no realizó rollback SQLite. Corregir con drop-in systemd `Environment=HOME=/var/lib/scavium-faucet`, **sin desactivar lock**. Unit template, preflight y migrador pre-activación ajustados; tests locales PASS. No code Go modificado, SQL 001–101 y go.mod/go.sum intactos.

Verificar drop-in en VPS, aplicar correctivo en repo, repetir `--plan`, luego `--execute` bajo control con backup; solo después correr `staging-acceptance` read-only. No publicar secretos ni claves y no hacer reclamos reales todavía (`DRY_RUN=false`, CAPTCHA=disabled). Diferir SQLite integral, `go test ./...`, race general y E2E prolongados. Global histórico 82% / 18%, PX5 sin ponderación separada; cero hitos generales cerrados.
