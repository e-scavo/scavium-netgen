# SCAVIUM Faucet — Implementación 26 — PROMPT MAESTRO Corte6488

**Última base APLICADA confirmada: 6428.** Anterior generado acumulativo 6429–6478, NO aplicado. **Actual generado 6429–6488, no confirmado aplicado. Próxima iteración 6489.** Hasta nueva confirmación expresa, diferencial acumulativo desde 6428: `6429–N`; nunca asumir aplicación a producción o testing.

## Norma permanente

Prioridad 1: **cerrar hitos funcionales e integraciones en testing**, conservando seguridad crítica (una sola emisión, fences, ACK, recibos canónicos, IP XFF/proxy, CAPTCHA, custodia). Prioridad 2: hardening profundo no bloqueante una vez cerrados. Ver `SCAVIUM_Faucet_Impl26_POLITICA_CIERRE_HITOS.md`. Realizar iteraciones internas reales, pruebas focalizadas y correcciones por cada corte. No ejecutar `go test ./...`, SQLite integral concluyente, race general ni E2E prolongados por acuerdo. No declarar pruebas EVM, browser, red, custodios o SQL legacy reales si no se ejecutan.

## Cambios 6479–6488

Nuevo CLI `cmd/scavium-faucet/maintenance/staging-acceptance` para pruebas seguras del Faucet en testing. Por defecto **solo consulta 6 rutas HTTP públicas**, exige coincidencia de host/chain ID y TLS confiable. Modo **opt-in** con doble autorización: test wallet desde archivo protegido 0600, `personal_sign` únicamente de challenge canónico, token CAPTCHA de testing, verificación de chain/dry-run/CAPTCHA/token, POST firmado, idempotencia y GET por claim ID. No firma ni emite transacciones EVM. Incluye generador local de wallet descartable y tests focales de integración HTTPAPI+SQLite, CAPTCHA simulado, TLS, seguridad de key-file y firma. Guía: `phasex-impl26-staging-acceptance-6488.md`. `SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6488.log` registra resultados PASS.

## Decisión y prioridades nuevas

**Recomendación: APLICAR 6429–6488 únicamente en TESTING AISLADO**, con respaldo consistente y sin claves/SQLite productivas; la aceptación de testing se vuelve el principal desbloqueante, no otra secuencia marginal de hardening. Hasta que el usuario confirme el nuevo aplicado, no cambiar la base de 6428. En paralelo continuar lo autónomo, sin uso de la clave en chat.

PX1: upgrade/restore 069–101 en copia legada real. PX5.1: TLS/firewall/XFF/roles/red desplegados. PX5.2: browser/wallet/CAPTCHA E2E real y Flutter fuera de repo. PX5.3: custodios reales, hardware, promoción. PX5.4: reconciliación supervisada worker/EVM reales. PX5.5: integrales diferidas. PX6.1: finality/reorg bajo consenso real. Transversal: contención sostenida/hardening posterior. **Hitos generales cerrados: cero. Global 82%/18% histórico sin recálculo ponderado; PX5/X.5 sin denominador.** Mantener auditoría append-only, 3 documentos de continuidad, CRC/manifest SHA256/DIFF y reconstrucción independiente desde 6428, SQL 001–101 y go.mod/go.sum intactos.
