# SCAVIUM Faucet — Implementación 26 — PROMPT MAESTRO Corte6478

**Última base APLICADA confirmada: 6428. Último diferencial generado: 6429–6478 (NO aplicado). Próximo código: 6479.** Crear incrementales acumulativos `6429–N` sobre 6428, salvo confirmación explícita de nueva aplicación.

## Directiva vigente obligatoria

Priorizar **CIERRE FUNCIONAL GENERAL e integración real** de PX1, PX5.1–PX5.5, PX6.1 y transversales. Posponer hardening marginal no bloqueante hasta después de los hitos, preservando pagos únicos, fences, ACK, chainID, trust XFF y controles de abuso. Seguir `SCAVIUM_Faucet_Impl26_POLITICA_CIERRE_HITOS.md`. Realizar múltiples ciclos reales de código/pruebas/corrección por entrega; no detenerse en el primer bloqueo externo.

## Estado al Corte6478

Código nuevo: `scripts/scavium-faucet-deployment-preflight.py` verifica opcionalmente identidad/génesis del RPC público wallet por HTTPS read-only; también acepta aserciones explícitas de fase de rotación y pin de claves públicas para detectar clave antigua aún configurada. `maintenance/sqlite-upgrade-rehearsal --inspect-only` inspecciona el origen histórico sin escritura, con prefijo de migraciones e inventario agregado. Pruebas focales nuevas y anteriores PASS, ver guía `phasex-impl26-px1-px51-px53-operational-gates-6478.md` y log `VALIDACIONES_Corte6478.log`.

Las pruebas integrales SQLite, `go test ./...`, race general y E2E prolongados siguen **diferidas por acuerdo**. No declarar probados wallet/browser, EVM/RPC externos, custodios reales, infraestructura ni SQLite legacy representativa. Flutter Web/Android no está en este repositorio. Migraciones SQL 001–101 y go.mod/go.sum intactos.

Ningún hito general cerrado al 100%. Global histórico **82% / 18%**, PX5/X.5 no ponderado; +0pp hasta recálculo auditado. Reportar por hito código pendiente, integración, validación externa y bloqueos. Preservar auditoría APPEND-ONLY, tres documentos vigentes, DIFF/manifiesto SHA256/CRC y reconstrucción independiente desde 6428. **Decisión: NO APLICAR todavía, continuar acumulando**, a menos que una dependencia o necesidad operativa justifique una nueva base confirmada por el usuario.
