# SCAVIUM Faucet — Implementación 26 — PROMPT MAESTRO Corte6488.3

**Base del repositorio aplicada confirmada por el usuario: 6488.** El usuario compiló la aplicación; **no** se confirmó actualización del servicio remoto de testing. Correctivo actual: **6488.1–6488.3**, base 6488. Próxima iteración funcional **6489**, con la nueva base sólo después de confirmar aplicado 6488.3.

Priorizar cierres funcionales sobre hardening marginal, sin sacrificar seguridad crítica. Corregir sólo bloqueantes reales y realizar ciclos efectivos con pruebas focalizadas. Mantener diferidas SQLite integral, `go test ./...`, race general y E2E prolongados. No solicitar ni compartir claves privadas, tokens, secretos de proveedores o contenido de archivos `.env`. Mantener auditoría append-only, SHA256, DIFF y tres documentos de continuidad. Política permanente: `SCAVIUM_Faucet_Impl26_POLITICA_CIERRE_HITOS.md`.

**Correcciones realizadas:** recuperar preflight canónico de 6478/6429–6488 (RPC/génesis, rotación, listeners/CSP), ampliar `make build` a 15 programas, y exigir `sqlite3 .backup` consistente antes de activar releases con migrador Phase30. 20 tests Python PASS; shell syntax, plan y Makefile dry-run PASS; Go no compilado en asistente por toolchain Go1.23 (proyecto Go1.24). Ver `phasex-impl26-testing-maintenance-corrective-6488.3.md`.

**Siguiente paso:** obtener inventario sin secretos del VPS existente, verificar layout/rutas/host/env, ejecutar `migrate... --plan`, revisar candidatos de configuración y realizar actualización controlada sobre testing con backup, después `staging-acceptance` read-only y validaciones reales. La mera aplicación local 6488 no equivale a despliegue remoto. Ningún hito general cerrado; global histórico 82%/18% sin recálculo.
