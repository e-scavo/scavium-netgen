# SCAVIUM Faucet Implementación 26 — HANDOFF Corte6488.9

## Estado aplicado y generado

- **Repo aplicado confirmado:** ZIP completo 6488.7 entregado por usuario.
- **ZIP generado:** subiteraciones 6488.8–6488.9, diferencia sobre ese ZIP. No asumir aplicado hasta confirmación.
- **VPS:** fase30 intentó actualizar el servicio el 2026-12-04 22:45 UTC; `/health`, `/ready`, status, tokens y admin devolvieron 502. Systemd reportó inicio, sin error ni `listening` del nuevo proceso antes del rollback; luego el binario anterior volvió a escuchar. El preflight de HOME ya pasó. Backup SQLite verificado y **no restaurado automáticamente**.

## Implementación

- Migrador: espera acotada (90s predeterminado, parámetro `STARTUP_READY_TIMEOUT_SECONDS`) de `/health` local antes de comprobar HTTPS, con verificación de servicio activo, estado y journal en fallo, más rollback intacto.
- Pruebas focales del script remoto real emulado: startup diferido, timeout, exit durante espera, smoke failure, restart failure, inactive, nginx reload, éxito y HOME inválido; preflight desplegable y sintaxis Bash. Sin suite integral.
- Archivos de continuidad, runbook, auditoría append-only, diff y SHA256 incluidos en ZIP.

## Riesgos y pendientes

No afirmar que se haya resuelto la causa interna de la demora: la app requiere RPC validado y recuperación fenced antes de escuchar. Si supera 90s sin local health, capturar journal/estado, revisar RPC y SQLite, no desactivar locks ni reiniciar repetidamente. No se probó con RPC/infraestructura real tras este correctivo. `DRY_RUN=false` y CAPTCHA deshabilitado: no enviar reclamos ni claves.

**Avance:** histórico 82%/18%; cero hitos generales 100% cerrados; pruebas integrales diferidas. Seguir `SCAVIUM_Faucet_Impl26_POLITICA_CIERRE_HITOS.md` y guía `phasex-impl26-staging-startup-readiness-6488.9.md`.
