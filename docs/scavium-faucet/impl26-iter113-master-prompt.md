# SCAVIUM Faucet — PROMPT MAESTRO AUTOCONTENIDO — Implementación 26, corte iter113

**Fecha del corte:** 2026-11-14. **Próxima iteración de código: 114.** Este archivo es el punto de entrada obligatorio para el próximo chat. El ZIP completo del usuario `scavium-netgen-phaseX.impl26.iter112.zip` contiene el código fuente de verdad hasta 112; el incremental 113 de este corte solo añade documentación. En el siguiente chat el usuario debe aportar el ZIP completo actualizado, que prevalecerá sobre cualquier resumen.

## Mensaje para iniciar el siguiente chat

Continuamos EXCLUSIVAMENTE SCAVIUM Faucet, repositorio `scavium-netgen`, PhaseX, **implementación 26 inmutable**. No cambiar la implementación hasta terminar todos los pendientes. Último ZIP completo recibido: `scavium-netgen-phaseX.impl26.iter112.zip`; incremental documental 113 ya aplicado o por aplicar. Próxima iteración de código: **114**. Leer obligatoriamente `docs/scavium-faucet/impl26-iter113-master-prompt.md`, `impl26-iter113-handoff.md`, `impl26-iter113-original-prompt-and-history.md`, `phasex-impl26-static-implementation-audit.md`, `phasex-extensions-roadmap.md`, `phasex7-onchain-authority.md`, las reglas `.agent/rules.md` y `.agent/commands.md`, y código/tests reales antes de decidir cambios. El ZIP más reciente que adjunte el usuario es la única fuente de verdad. No mezclar SCAVIUM Wallet ni GERYON.

**Contrato de trabajo:** iterar internamente varias veces y resolver bloques coherentes; entregar ZIP incremental parcial con solo archivos intervenidos/nuevos y rutas exactas, nunca el repositorio entero. Mantener compatibilidad de APIs, transacciones y seguridad fail-closed; actualizar tests y docs, no cambiar producción ni afirmar aceptación sin evidencia. Antes de editar, identificar archivos leídos, cambios previstos y plan. Informar tests ejecutados realmente y limitaciones. **NO PROPORCIONAR COMANDOS GIT** hasta que el usuario declare terminada la implementación 26; esta instrucción posterior prevalece sobre el texto histórico de `.agent/rules.md` y los prompts anteriores. Sí se permiten comandos Go de test/build. No renumerar 113 como 11: el usuario corrigió expresamente ese error.

## Evidencia de validación en el corte

El usuario ejecutó con Go 1.24.13 (según traza previa) sobre el ZIP completo de iter112:

- `go test -count=1 ./... -timeout 300s` — **PASS en todos los paquetes con tests**, sin FAIL.
- `go test -race -count=1 ./... -timeout 300s` — **PASS en todos los paquetes con tests**, sin FAIL.
- No se adjuntó salida de `go build ./cmd/scavium-faucet` en este turno; no afirmar que se ejecutó.
- Esto certifica la suite actual y el detector de carreras en el entorno del usuario; **no** certifica por sí mismo integración EVM real, recuperación de procesos ni producción.

## Historial incremental y puntos de seguridad

- Iter1–35: admin, tokens dinámicos, Wallet proof, campañas/invitaciones, idempotencia, presupuestos y escrituras SQLite atómicas. El maestro histórico completo se reproduce sin alterar en el documento `impl26-iter113-original-prompt-and-history.md`.
- Iter36–52: endurecimiento de paginación, claims, idempotencia, preflight, token Wallet y transacciones; iter52 fue base de los ZIP acumulativos posteriores.
- Iter53–68: validaciones de claim, idempotencia y cola SQLite, transiciones y recuperación fail-stop.
- Iter69–76: broadcast incierto, validaciones EVM (chain, nonce, gas, monto, destinatario, firma y remitente).
- Iter77–94: journal persistente de transacción firmada antes de broadcast, inspección RPC read-only, conciliación canónica, confirmación atómica, índice único de intento pendiente, validación criptográfica de escritura y lectura del journal.
- Iter95–104: reserva exclusiva SQLite entre conexiones, bloqueo ante `sending`, serialización del camino legado, inventario de reservas abandonadas, barreras ante historial firmado resuelto y reintentos inseguros.
- Iter105–110: confirmaciones también para recibos revertidos, verificación de bloque canónico, doble consulta de recibo/cabecera, watcher no reencola reservas abandonadas.
- Iter111: correcciones de fixtures y compilación de tests; el usuario aclaró que el número correcto era **111**, no 11.
- Iter112: corrección del parser SQL de migraciones que omitía DDL precedido de comentarios; migración `013_repair_single_unresolved_signed_attempt.sql` repara el índice único para bases ya migradas; correcciones de fixtures de token/presupuesto/idempotencia/cola. Suite normal y race PASS según usuario.
- Iter113: **corte documental únicamente**, sin cambios de runtime; entrega de archivos Markdown y ZIP parcial.

## Riesgos y pendientes reales, no declarar cerrados

**P0 / X.5 pagos:** recuperación controlada y auditada de reservas `sending` abandonadas sin doble pago; coordinación de workers entre procesos y otras bases, leases/fencing y nonces; política de reorg posterior a confirmación; auditoría de firma/broadcast y validación con RPC/testchain; validar migración 013 en base actual y base histórica con duplicados (debe fallar cerrada). Una reserva sin journal NO demuestra ausencia de broadcast. No habilitar retransmisión automática por timeout. No confundir doble chequeo canónico con finalidad absoluta.

**X.7 on-chain:** autorización privilegiada, roles/AccessControl, proxies/EIP-1271, evidencia y revalidación tras transferencias; no activar autoaprobación sin evidencia actual, políticas y pruebas. **X.4 Wallet:** pruebas transversales de challenge de un uso, campaña/invitación y auditoría atómica. **X.6 HTTP:** matriz handlers/OpenAPI/docs/errores/auth. **X.3 catálogo:** stores alternativos, consistencia snapshot, precedencia. **X.1–X.2 admin:** matriz final de aceptación, frontend/observabilidad. **Cierre general:** build, pruebas de reinicio/multiproceso, integración EVM, smoke controlado, auditoría de seguridad y aprobación de despliegue.

## Próxima tarea concreta (iter114)

Priorizar un bloque verificable de **X.5 recuperación segura**: (1) inventariar `sending`, journal firmado, watcher, worker, `Ack`, `Fail`, `ReleaseUnsentClaim`, `DequeueBatch`, `DequeueOneForPayout`, reconciliación y startup gate; (2) diseñar un procedimiento **solo lectura** para clasificar casos y documentar resolución manual con evidencia RPC; (3) si se añade transición de recuperación, exigir prueba positiva de no-broadcast y protección transaccional/fencing, nunca reencolar por mera ausencia de journal; (4) pruebas SQLite y entre conexiones; (5) docs/runbook y ZIP parcial 114. Si falta evidencia para automatizar una resolución, implementar solo diagnóstico y declarar explícitamente el bloqueo.

## Archivos de referencia y aplicación

- Fuente completa: ZIP actualizado que aporte el usuario (último: `scavium-netgen-phaseX.impl26.iter112.zip`).
- Documentación de corte 113: los tres archivos `docs/scavium-faucet/impl26-iter113-*.md`.
- Auditoría detallada: `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md` (incluye cronología hasta iter112).
- Aplicar ZIP 113 en desarrollo sobre iter112, conservando rutas. No desplegar en producción por este corte documental.
- En siguiente chat, si se aporta ZIP completo con 113 aplicado, **no repetir** archivos ni iteraciones; empezar en 114.

## Regla sobre el prompt original

El texto literal del primer mensaje de este chat no está disponible. No inventarlo. `impl26-iter35-original-prompt-recovered.md` contiene la copia recuperada de `.agent/current-prompt.md` y está preservada íntegramente en el documento de historia adjunto. El maestro iter35 también se preserva íntegro. La instrucción de comandos Git del original es **histórica y está expresamente anulada** durante impl26.


Corte de trabajo interno 1531 (NO APLICADO): cancelacion en fronteras persistentes; PASS focalizadas y race de cuatro paquetes; acceptance 1396 pendiente. Base acumulativa diferencial desde 1471. Dependencias offline Go 1.23.2 en ZIP separado.
