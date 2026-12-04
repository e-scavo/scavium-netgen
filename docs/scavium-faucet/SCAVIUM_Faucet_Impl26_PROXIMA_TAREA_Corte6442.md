# SCAVIUM Faucet — Implementación 26 — PRÓXIMA TAREA Corte6442

**Última base aplicada CONFIRMADA: 6428. Último diferencial generado 6429–6442 (NO aplicado); próxima iteración de código 6443.** Continuar sobre el último estado acumulativo y entregar `6429–N` (no `6443-N`) hasta confirmación de una nueva base aplicada.

## Prioridad obligatoria: hitos funcionales primero

`SCAVIUM_Faucet_Impl26_POLITICA_CIERRE_HITOS.md` y PROMPT MAESTRO Corte6442 son normativos. No caer en rondas interminables de hardening marginal. Seguridad imprescindible (evitar pagos duplicados, fences, receipt inconsistente, XFF spoofing, aprobación de tokens) sigue obligatoria. Ejecutar múltiples ciclos reales con pruebas focalizadas; no detenerse en un bloque externo.

## Próximos trabajos autónomos ordenados

1. **PX5.4:** revisar el último inspector RPC dual y las operaciones de reconciliación/worker en busca del último contrato local verdaderamente necesario para recuperación operacional segura; integrar flujo sin borrado de fences ni rebroadcast ambiguo. Dejar runbook de intervención ante recibo fallido/no-canónico/dudoso. RPC EVM real queda externo.
2. **PX5.2/PX5.1:** integrar y ensayar el flujo completo Web→HTTPS nginx→CAPTCHA→backend→proof-IP en un simulador local con las configuraciones nuevas. No suponer que la CSP local equivale a navegador real. Flutter fuera de repo.
3. **PX5.3:** si falta un contrato local para promoción/expiración de claves, implementar su comprobación focal; las firmas de dos custodios ya funcionan localmente. Custodios/hardware y despliegue real siguen externos.
4. **PX1:** utilizar el rehearsal/verify-bundle existente para un ensayo con copia legada 069–101 en ambiente del usuario. Aquí falta la copia representativa, por lo que seguir con otros bloques sin impedir desarrollo. No reescribir migraciones 001–101.
5. **PX5.5/PX6.1/transversal:** integrar lo necesario para finality/reorg si desbloquea operación, pero mantener **diferidas** SQLite integral concluyente, `go test ./...`, race general y E2E prolongados. Contención residual y hardening marginal después de hitos.

## Criterios de cierre verificables

PX1: upgrade/rollback restaurados en copia real y sin pérdida de datos. PX5.1: nginx/TLS/firewall/roles/XFF/listeners externos PASS. PX5.2: CAPTCHA+wallet+Web/Android Flutter reales end-to-end sin bypass. PX5.3: custodios reales, doble evidencia y promoción/rechazo de clave vieja verificado. PX5.4: worker/EVM real recupera sin doble pago ni liberación ambigua de barreras. PX5.5: evidencia integral acordada. PX6.1: finality/reorg reales. Transversal: contención sostenida, linaje y hardening residual.

**Global histórico 82% / pendiente 18% (+0pp en Corte6442), PX5/X.5 sin denominador ponderado, cero hitos generales cerrados aún.** Preparar incremental acumulativo, audit append-only, manifiesto SHA256 y DIFF, 3 documentos de continuidad y reconstrucción bit-a-bit sobre snapshot 6428. **Decisión actual: NO APLICAR, continuar acumulando implementaciones.**
