# SCAVIUM Faucet - PROMPT MAESTRO Corte6488.14

**Base aplicada confirmada por usuario: 6488.13 en desarrollo; VPS testing: 6488.12 detenido.** Nuevo correctivo 6488.14 NO confirmado aplicado. Mantener subiteraciones 6488.N hasta aceptar testing, no iniciar 6489 aun. Politica obligatoria `SCAVIUM_Faucet_Impl26_POLITICA_CIERRE_HITOS.md`: cerrar funcionalidades generales antes del hardening marginal, sin relajar barreras de seguridad ni ejecutar suites integrales acordadas.

6488.14 mitiga `release reconciliation fence: context deadline exceeded`: limpieza renovable y one-shot con presupuesto independiente limitado al ultimo token (max 15s, menos margen de caducidad); retry solamente SQLite BUSY dentro del plazo. Un primer test fallo con retry anterior de 25 intentos; tras correccion, test de contencion real >5s PASS. Tests stale, expiracion, takeover, regresiones -count=2, go vet y builds PASS. Esto **NO demuestra estabilidad en VPS**; token vencido o reemplazado sigue siendo fatal, sin pagos ni rebroadcast automaticos.

El primer reclamo real sigue sin respuesta positiva: HTTP500 `claim_unavailable` a 10s; no hay filas en requests/abuse_signals para wallet test. Cloudflare responde por Go/curl en decenas de ms, causa del claim aun desconocida. 6488.13 agrego diagnostic_stage en logs, aun no desplegado en VPS. No repetir solicitudes hasta estabilizar worker y revisar evidence durable.

Mantener numeracion, diff desde ultima base aplicada confirmada, auditoria append-only, SHA256, tres documentos, reconstruccion, y SQL 001-101 intactos. SQLite integral, `go test ./...`, race general y E2E largos diferidos. Porcentaje global historico 82%, restante 18% (sin recalc), PX5 sin ponderacion independiente; cero hitos generales cerrados.
