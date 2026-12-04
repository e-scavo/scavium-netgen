# SCAVIUM Faucet — Implementación 26 — PROMPT MAESTRO Corte6442

**Última base APLICADA confirmada por el usuario: 6428.** Último corte de código y documentos generado: 6442, **no aplicado**. Diferencial acumulativo desde la base aplicada: `6429–6442`. Próxima iteración **6443**; hasta confirmación expresa de nueva aplicación, cualquier paquete posterior debe ser **6429–N**. Nunca requerir aplicar 6434 por separado.

## Prioridad normativa

**Cerrar hitos funcionales generales e integraciones primero; hardening marginal después**, con garantías de seguridad inalteradas. Política obligatoria `SCAVIUM_Faucet_Impl26_POLITICA_CIERRE_HITOS.md`. Realizar múltiples ciclos reales de implementación/revisión/pruebas/corrección/paquete; si SQLite real, red, custodios, RPC o Flutter están bloqueados, continuar con trabajo autónomo. Nunca rebroadcast automático de pagos ambiguos ni liberación de fences; no relajar nonce, journal, proxy/XFF, roles y CAPTCHA.

Mantener SQL 001–101 intactas, auditoría estática **append-only**, DIFF, manifiesto SHA256, reconstrucción independiente desde última base aplicada, los tres archivos nuevos de continuidad, y aclarar resultados reales. Mantener diferidas SQLite integral concluyente, `go test ./...`, race general y E2E prolongados (usuario los ejecuta cuando corresponda).

## Avances locales efectivos 6435–6442

- **6435–6436:** nginx público incorpora fuentes reCAPTCHA y preflight por proveedor; soluciona diferencia de CSP entre HTTP Go y HTTPS nginx.
- **6437:** PX5.3 CLI `approver-rollover --standby-signature` verifica dos firmas Ed25519 del mismo digest por custodios/llaves independientes declaradas; sin clave privada, autorización de promoción ni revocación. Go focal PASS.
- **6438:** PX5.1 preflight `--probe-listeners` opt-in lee `ss -H -ltn` para detectar backend/RPC/metrics expuestos y ausencia de HTTPS; pruebas positivas/negativas Python PASS.
- **6439:** CSP Go y nginx incluyen `connect-src` de proveedores; se encontró y corrigió un caso hCaptcha faltante en regresión focal. Igualdad exacta de CSP backend/nginx bajo prueba.
- **6440:** guías de PX1, PX5.1/5.2, PX5.3 con procedimientos y aceptación externa faltante.
- **6441:** Go focal CLI x2, SQLite upgrade rehearsal focal, HTTPAPI focal, 10 pruebas Python, widget Node, go vet y 3 builds PASS. Un primer comando go vet apuntó por error a directorio sin Go: corregido; sin cambio de código.
- **6442:** audit/continuidad/manifiestos/ZIP y reconstrucción del snapshot 6428 más diferencial.

## Situación general

Avance histórico **82% global / 18% pendiente** (sin base auditada para recalcular, +0pp en este corte); PX5/X.5 no ponderado, **ningún hito general cerrado 100%**. Capacidades locales PX5.1/5.2/5.3 mejoradas, no aceptación en host real.

Pendientes: PX1 copia SQLite legada y recuperación real; PX5.1 firewall/nginx/TLS/roles/puertos en infraestructura; PX5.2 navegador wallet/CAPTCHA/Flutter externo; PX5.3 custodios/hardware y promoción; PX5.4 reconciliación operador con EVM real y barreras intactas; PX5.5 integrales diferidas; PX6.1 reorg/finality real; transversal contención sostenida/hardening posterior. Ver HANDOFF Corte6442 y PROXIMA_TAREA Corte6442 con criterios precisos.

**Decisión al cierre 6442: continuar acumulando (NO APLICAR todavía)** hasta cerrar más bloques funcionales. No solicitar pruebas largas ni ZIP nuevo del usuario; la base completa reconstruible 6428 está disponible en este contexto.
