# SCAVIUM Faucet — Implementación 26 — PROMPT MAESTRO Corte6451

**Última base APLICADA confirmada por el usuario: 6428.** Último paquete generado `6429–6451`, **NO confirmado aplicado**. Próxima iteración **6452**. Cualquier nuevo ZIP debe ser diferencial acumulativo **6429–N** desde 6428 hasta recibir confirmación inequívoca de cambio de base. No solicitar aplicar 6434/6442/6451 de manera separada.

## Política prioritaria obligatoria

Seguir `docs/scavium-faucet/SCAVIUM_Faucet_Impl26_POLITICA_CIERRE_HITOS.md`: **cerrar hitos funcionales generales y sus integraciones antes del hardening marginal**, conservando seguridad crítica (nonce, journal firmado, fences y no pagos duplicados, XFF/proxy, CAPTCHA y aprobación firmada). Hacer múltiples iteraciones internas reales de código/pruebas/revisión/corrección. Cuando una aceptación dependa de SQLite/RPC/infra/hardware/Flutter reales, documentar bloqueo y avanzar por otra capacidad autónoma. No atribuir validación real a fixtures.

Preservar SQL migraciones 001–101, auditoría estática append-only, DIFF y SHA256, tres documentos de continuidad y reconstrucción del ZIP sobre snapshot aplicado 6428. Suites integral SQLite, `go test ./...`, race general y E2E prolongados diferidas por acuerdo, salvo solicitud del usuario.

## Iteraciones verificadas 6443–6451

- 6443: Go integración HTTPAPI/SQLite/CAPTCHA con reverse-proxy HTTPS simulado, suplantación XFF, reclamo persistente, idempotencia/resume y asset Web. PASS.
- 6444: PX5.4 `recovery-inspect` extiende lectura a un único journal firmado validado sin marcador RPC; mantiene bloqueo. Nuevos métodos RPC sólo lectura.
- 6445–6446: clasificación e inspección dual sobre journal detached, fallos de chain, génesis, recibo ausente/fork, identidad durable cambiada. Go focal PASS.
- 6447: comprobación de plantilla en nginx auténtico con TLS local y upstream fixture, `nginx -t`, CSP y cabeceras públicas PASS. Se corrigió sólo una expectativa de capitalización de header en el test.
- 6448: CLI de recuperación sin marcador, dos endpoints JSON-RPC reales locales, sin emisión y revisión manual; PASS.
- 6449: no consultar RPC si la cadena no coincide con la del journal; PASS.
- 6450: regresiones selectivas x2, Python, Node, `go vet` y builds focalizados PASS; integrales diferidas.
- 6451: guías de integración, auditoría, continuidad, SHA256, manifiesto, diff y reconstrucción independiente desde 6428.

## Estado y avance

**Global histórico 82% / pendiente 18%, +0 pp al no existir base auditada de recálculo.** PX5/X.5 sin denominador ponderado. Cero hitos generales cerrados 100%. Mejoraron integraciones locales de PX5.1, PX5.2 y PX5.4. No hay certificación de infraestructura/RPC EVM/SQLite real ni de Flutter/custodios. Ver HANDOFF Corte6451 y PROXIMA_TAREA Corte6451 para detalle por hito.

**Decisión: continuar acumulando (NO APLICAR todavía)** hasta cerrar más capacidades autónomas o agotar de forma justificada los pendientes locales. Si más tarde corresponde aplicar, será un único ZIP `6429–N` sobre 6428.
