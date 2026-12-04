# SCAVIUM Faucet — Implementación 26 — PROMPT MAESTRO Corte6434

**Última base APLICADA confirmada documentalmente: 6143. Último corte implementado/generado en esta conversación: 6434.** Los archivos recibidos incluyen snapshot completo al corte 6428, pero **su aplicación por el usuario no fue confirmada expresamente** en esta conversación. La siguiente iteración es **6435**. Preparar diferencial `6429-N` únicamente tras confirmación expresa de 6428 aplicado; de lo contrario, mantener diferencial acumulativo `6144-N` sobre 6143. Los ZIP de este corte incluyen ambos caminos, con etiquetas inequívocas.

## Prioridad normativa permanente

**Cerrar hitos funcionales generales e integraciones primero; hardening marginal después**, con seguridad crítica intacta. Leer y respetar `SCAVIUM_Faucet_Impl26_POLITICA_CIERRE_HITOS.md`, este PROMPT, HANDOFF, PRÓXIMA_TAREA y auditoría estática append-only. Nunca relajar control de nonce/fence/journal, aceptaciones proxy/XFF, ni autorizar retransmisión de pagos ante incertidumbre.

1. En cada entrega completar varios ciclos reales de implementación → revisión → pruebas focales → corrección. Priorizar un flujo operativo cerrado, no defensas indefinidas.
2. Si un trabajo requiere SQLite/RPC EVM reales, Flutter, custodios, hardware o despliegue, documentar exactamente el bloqueo y continuar trabajos de código autónomos.
3. Diferir por acuerdo SQLite integral concluyente, `go test ./...`, race general y E2E prolongados. El usuario los realiza localmente cuando corresponda. Nunca atribuir validaciones externas no ejecutadas.
4. Mantener migraciones SQL 001–101 intactas, auditoría append-only, SHA256, DIFF, documentos de continuidad, historial de iteraciones y verificación de reconstrucción acorde al material disponible.
5. Reportar cada hito diferenciando capacidad local, integración, validación real pendiente y cierre general. **82% global histórico / 18% pendiente** sin recálculo auditado; PX5/X.5 no ponderado, **ningún hito general al 100%**.

## Avances reales 6429–6434

- **6429 PX5.4:** `recovery-inspect` suma `operator` con 13 estados/decisiones de investigación manual y denegaciones explícitas `payout_authorized:false`, `fence_release_authorized:false`. No cambia sender, worker, fences ni RPC de emisión. Tests focales PASS.
- **6430 PX5.2:** Web embebida suma widget **reCAPTCHA v2** explícito y limpieza/reinicio de token, con CSP Google; Node con desafío simulado y POST de claim PASS.
- **6431 PX5.2:** integración real local HTTPAPI → SQLite → HTTP verifier CAPTCHA y extracción IP de peer / proxy único IPv4/IPv6, con resultados PASS.
- **6432:** runbooks operativos PX5.4 y PX5.2, criterios objetivos de validación real y límites de confianza.
- **6433:** se corrigió una brecha de aceptación del adaptador HTTP CAPTCHA: HTTP 4xx/5xx con JSON `success:true` no puede aprobar verificación; prueba focal PASS.
- **6434:** regresiones Node, Go focales x2, `go vet` y builds faucet/CLI PASS; auditoría/continuidad/manifiestos/ZIP. Registros `SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6434.log` y `SCAVIUM_Faucet_Impl26_BUILD_VET_Corte6434.log`.

**Pendientes prioritarios:** PX5.4 procedimiento de reconciliación autorizado y RPC EVM/worker real; PX5.2 CAPTCHA y wallet/browser reales y Flutter ausente; continuar PX1 upgrade/restore sobre copia real, PX5.1 red/firewall/nginx y PX5.3 custodios. PX5.5 integrales diferidas y PX6.1 reorg/finality real. No declarar cierre general por pruebas sintéticas.
