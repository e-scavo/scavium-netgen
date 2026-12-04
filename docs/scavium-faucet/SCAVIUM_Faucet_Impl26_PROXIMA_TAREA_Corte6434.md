# SCAVIUM Faucet — Implementación 26 — PRÓXIMA TAREA Corte6434

**Próxima iteración: 6435. Base aplicada expresamente confirmada: 6143. Corte fuente recibido 6428 (aplicación aún no confirmada).** Si el usuario confirma 6428 aplicado, siguiente diferencial desde 6429; de lo contrario continuar acumulativo desde 6144. Continuar con prioridad **cierres funcionales generales primero; hardening marginal después** según `SCAVIUM_Faucet_Impl26_POLITICA_CIERRE_HITOS.md` y PROMPT MAESTRO Corte6434.

## Trabajo autónomo recomendado desde 6435

1. **PX1:** completar integración reproducible de backup SQLite consistente, preflight upgrade 069–101, verificación rollback y restore usando una copia sintética y un runbook inequívoco para la copia de usuario; sin ejecutar migraciones sobre datos reales del usuario sin decisión explícita. Si surge diferencia real del legado, corregirla focalmente.
2. **PX5.1:** integrar despliegue nginx/systemd/TLS/proxy y preflight de firewall/roles/XFF en procedimiento final; detectar requisitos concretos no cubiertos y codificar scripts/validaciones locales autónomas. Despliegue real queda pendiente de infraestructura.
3. **PX5.3:** conectar CLI de rotación Ed25519 con procedimiento de aprobación/custodia y promoción segura, diferenciando qué se puede simular y qué requiere custodios independientes/hardware.
4. **PX5.4:** tener listo ensayo real de incidente/worker con `recovery-inspect` y `operator.code` del corte 6434, cadena y RPC independiente; no implementar rebroadcast ni liberar fences automáticos por resultado de inspección.
5. **PX5.2:** Web/HTTPAPI locales ya admiten reCAPTCHA v2 y proof-IP de proxy; validar navegador/proveedores reales y ampliar adaptadores disponibles. Flutter Web/Android no pertenece a este repositorio: registrar dependencia, avanzar otros módulos.
6. **PX5.5/PX6.1/transversal:** suites integrales SQLite, `go test ./...`, race general y E2E largos diferidas por acuerdo. Finality/reorg real y contención prolongada dependen de aceptación externa. Hardening marginal no bloqueante después de cierres funcionales.

Mantener múltiples ciclos reales por entrega, seguridad crítica, SQL 001–101 intactas, auditoría append-only, diff acumulativo, SHA256, tres documentos de continuidad y reconstrucción verificable. Reportar estado anterior/actual, código faltante, integración faltante, bloqueo externo, validación requerida y criterio de cierre por hito. **Global histórico 82% / 18%, PX5/X.5 sin denominador ponderado; ningún hito general cerrado 100%.**

**Decisión recomendada al 6434: continuar acumulando (NO solicitar aún suites integrales)**. El resultado sí contiene capacidades funcionales ensayadas localmente; el momento de aplicación queda condicionado a la base realmente aplicada.
