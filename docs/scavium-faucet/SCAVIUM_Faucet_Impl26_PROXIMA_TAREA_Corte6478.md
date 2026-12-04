# SCAVIUM Faucet — Implementación 26 — PRÓXIMA TAREA Corte6478

**Última base aplicada 6428; último generado 6429–6478 NO aplicado; próxima 6479.** Acumulativos `6429–N` hasta nueva base expresamente confirmada. Leer política `SCAVIUM_Faucet_Impl26_POLITICA_CIERRE_HITOS.md`, PROMPT/HANDOFF Corte6478 y auditoría append-only.

**Cierres funcionales primero, seguridad crítica intacta; hardening marginal después.** Seguir ciclos reales de implementación y pruebas focales; al bloquearse una integración externa avanzar con otras capacidades autónomas. Mantener diferidos SQLite integral, `go test ./...`, race general y E2E prolongados.

1. PX1: usar `sqlite-upgrade-rehearsal --inspect-only --expect-before-migrations 68` en copia representativa del usuario y luego ensayo 069–101/rollback y restore, sin tocar producción. Sin copia real no fingir cierre.
2. PX5.1/PX5.2: probar `--probe-wallet-rpc --expect-wallet-genesis` contra HTTPS RPC público real, navegador/wallet y CAPTCHA. Flutter Web/Android está fuera de este repositorio; registrar dependencia. Validar firewall, roles, confianza XFF y certificados reales.
3. PX5.3: custodios reales y promoción operacional, usando verificador de firma independiente y `--rollover-phase promoted --expected-active-key-sha256 ... --retired-key-sha256 ...`; probar rechazo de clave antigua en HTTPAPI real bajo aprobación, sin exponer claves privadas.
4. PX5.4/PX6.1: recovery y finality EVM real con autorización humana y fences intactos. Si bloqueados, seguir tareas de integración autónomas de otros hitos; no volver a bucles de hardening marginal.
5. PX5.5/transversal: recopilar aceptación final con suites largas ejecutadas por usuario cuando se acuerde; contención multiproceso y hardening profundo después de cierres funcionales salvo fallos críticos.

Para cada hito informar capacidad local, código faltante, integración, validación externa y bloqueo. Global histórico 82%/18% y ningún hito general 100% cerrado (sin recálculo ponderado); X.5 no ponderado. Entregar ZIP acumulativo con 3 documentos nuevos, DIFF/manifest/SHA256, auditoría append-only, CRC y reconstrucción desde base aplicada 6428. **Corte6478: NO APLICAR, continuar acumulando.**
